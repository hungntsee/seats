package httpapi

import (
	"bytes"
	"context"
	"crypto/sha256"
	"errors"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
)

// withIdempotency makes a retried POST safe.
//
// Signing up is not naturally idempotent: a double click, or a mobile network
// that retries a request it never saw answered, would otherwise burn a second
// seat or a second code mail. A client that sends an Idempotency-Key gets the
// first response back instead.
//
// The key is stored with a hash of the request, so the same key cannot be
// reused for a different body, and a row is claimed before the handler runs, so
// two concurrent retries cannot both execute.
//
// The claim is released or completed in a defer, using a context detached from
// the request: the client hanging up is the very thing a retry follows, and if
// its cancellation took the bookkeeping write with it the key would stay
// claimed and every retry would be told the request is still running. A claim
// older than idempotencyStale is taken over for the same reason.
func (s *Server) withIdempotency(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		key := strings.TrimSpace(r.Header.Get("Idempotency-Key"))
		if key == "" {
			next(w, r)
			return
		}
		if len(key) > 200 {
			writeProblem(w, r, http.StatusBadRequest, "invalid_idempotency_key",
				"Idempotency-Key must be at most 200 characters.", nil, 0)
			return
		}

		body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 16*1024))
		if err != nil {
			writeProblem(w, r, http.StatusBadRequest, "invalid_body", "Could not read the request body.", nil, 0)
			return
		}
		_ = r.Body.Close()
		endpoint := r.Method + " " + r.URL.Path
		sum := sha256.Sum256(body)
		hash := sum[:]
		ctx := r.Context()
		now := s.clock.Now()

		// Claim the key. ON CONFLICT DO NOTHING means exactly one request wins.
		tag, err := s.pool.Exec(ctx, `
			INSERT INTO idempotency_keys (key, endpoint, request_hash, created_at)
			VALUES ($1, $2, $3, $4)
			ON CONFLICT (key, endpoint) DO NOTHING`, key, endpoint, hash, now)
		if err != nil {
			writeError(w, r, s.log, err)
			return
		}

		if tag.RowsAffected() == 0 {
			var storedHash []byte
			var status int
			var stored []byte
			var completed *time.Time
			err := s.pool.QueryRow(ctx, `
				SELECT request_hash, status_code, response_body, completed_at
				  FROM idempotency_keys WHERE key = $1 AND endpoint = $2`, key, endpoint).
				Scan(&storedHash, &status, &stored, &completed)
			if err != nil && !errors.Is(err, pgx.ErrNoRows) {
				writeError(w, r, s.log, err)
				return
			}
			if !bytes.Equal(storedHash, hash) {
				writeProblem(w, r, http.StatusConflict, "idempotency_key_reused",
					"This Idempotency-Key was already used with a different request body.", nil, 0)
				return
			}
			if completed == nil || status == 0 {
				// Claimed but never finished. If the claim is old enough that
				// no request could still be running behind it, take it over;
				// otherwise another copy of this request is in flight.
				retaken, err := s.retakeStaleClaim(ctx, key, endpoint, now)
				if err != nil {
					writeError(w, r, s.log, err)
					return
				}
				if !retaken {
					writeProblem(w, r, http.StatusConflict, "request_in_progress",
						"An identical request is still being processed. Try again in a moment.",
						nil, idempotencyStale)
					return
				}
			} else {
				w.Header().Set("Content-Type", "application/json")
				w.Header().Set("Idempotency-Replayed", "true")
				w.WriteHeader(status)
				_, _ = w.Write(stored)
				return
			}
		}

		r.Body = io.NopCloser(bytes.NewReader(body))
		rec := &bodyRecorder{ResponseWriter: w, status: http.StatusOK}

		// Detached from the request, and deferred, so the claim is settled even
		// if the client hangs up or the handler panics.
		defer func() {
			bg, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
			defer cancel()
			s.settleClaim(bg, key, endpoint, rec)
		}()

		next(rec, r)
	}
}

// idempotencyStale is how long a claimed but unfinished key is left alone. It
// is longer than any request this API should take and short enough that a
// client retrying after a timeout is not blocked.
const idempotencyStale = time.Minute

// retakeStaleClaim takes over a claim nothing is working on any more.
func (s *Server) retakeStaleClaim(ctx context.Context, key, endpoint string, now time.Time) (bool, error) {
	tag, err := s.pool.Exec(ctx, `
		UPDATE idempotency_keys SET created_at = $3
		 WHERE key = $1 AND endpoint = $2
		   AND completed_at IS NULL
		   AND created_at <= $4`, key, endpoint, now, now.Add(-idempotencyStale))
	if err != nil {
		return false, err
	}
	return tag.RowsAffected() == 1, nil
}

// settleClaim records the response, or releases the key when there is nothing
// worth replaying: a 5xx and a panic should both leave the caller free to
// retry rather than pin them to a failure.
func (s *Server) settleClaim(ctx context.Context, key, endpoint string, rec *bodyRecorder) {
	if !rec.wrote || rec.status >= 500 {
		if _, err := s.pool.Exec(ctx,
			`DELETE FROM idempotency_keys WHERE key = $1 AND endpoint = $2`, key, endpoint); err != nil {
			s.log.Error("releasing idempotency key failed", "key", key, "error", err)
		}
		return
	}
	if _, err := s.pool.Exec(ctx, `
		UPDATE idempotency_keys
		   SET status_code = $3, response_body = $4, completed_at = $5
		 WHERE key = $1 AND endpoint = $2`, key, endpoint, rec.status, rec.body.Bytes(), s.clock.Now()); err != nil {
		s.log.Error("recording idempotent response failed", "key", key, "error", err)
	}
}

// bodyRecorder keeps a copy of the response so it can be replayed.
type bodyRecorder struct {
	http.ResponseWriter
	status int
	body   bytes.Buffer
	wrote  bool
}

func (r *bodyRecorder) WriteHeader(status int) {
	if !r.wrote {
		r.status = status
		r.wrote = true
	}
	r.ResponseWriter.WriteHeader(status)
}

func (r *bodyRecorder) Write(b []byte) (int, error) {
	r.wrote = true
	r.body.Write(b)
	return r.ResponseWriter.Write(b)
}
