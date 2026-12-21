package httpapi

import (
	"bytes"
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
				writeProblem(w, r, http.StatusConflict, "request_in_progress",
					"An identical request is still being processed. Try again in a moment.", nil, 0)
				return
			}
			w.Header().Set("Content-Type", "application/json")
			w.Header().Set("Idempotency-Replayed", "true")
			w.WriteHeader(status)
			_, _ = w.Write(stored)
			return
		}

		r.Body = io.NopCloser(bytes.NewReader(body))
		rec := &bodyRecorder{ResponseWriter: w, status: http.StatusOK}
		next(rec, r)

		// A 5xx is not recorded: the caller should be able to retry it.
		if rec.status >= 500 {
			if _, err := s.pool.Exec(ctx,
				`DELETE FROM idempotency_keys WHERE key = $1 AND endpoint = $2`, key, endpoint); err != nil {
				s.log.Error("releasing idempotency key failed", "error", err)
			}
			return
		}
		if _, err := s.pool.Exec(ctx, `
			UPDATE idempotency_keys
			   SET status_code = $3, response_body = $4, completed_at = $5
			 WHERE key = $1 AND endpoint = $2`, key, endpoint, rec.status, rec.body.Bytes(), s.clock.Now()); err != nil {
			s.log.Error("recording idempotent response failed", "error", err)
		}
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
