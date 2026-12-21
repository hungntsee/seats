package httpapi

import (
	"context"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/hungntsee/seats/api/internal/clock"
)

// clientIP works out who is calling.
//
// Behind a hosting proxy the socket address is the proxy, so the real address
// comes from X-Forwarded-For. Only the hops the operator says are trusted are
// taken: the rest of that header is written by the client and would otherwise
// be a free pass around the rate limit.
func clientIP(r *http.Request, trustedHops int) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		host = r.RemoteAddr
	}
	if trustedHops <= 0 {
		return host
	}
	forwarded := r.Header.Get("X-Forwarded-For")
	if forwarded == "" {
		return host
	}
	parts := strings.Split(forwarded, ",")
	for i := range parts {
		parts[i] = strings.TrimSpace(parts[i])
	}
	// The rightmost entry is the one the nearest trusted proxy added.
	idx := len(parts) - trustedHops
	if idx < 0 {
		idx = 0
	}
	if idx >= len(parts) || parts[idx] == "" {
		return host
	}
	return parts[idx]
}

// rateLimiter is a fixed-window counter per client and bucket.
//
// It lives in memory: this API runs as a single instance, and the database
// already enforces the rules that matter (one live signup per email, seat
// counts under a row lock). A limiter per instance is a speed bump against
// brute force and mail flooding, not the correctness boundary.
type rateLimiter struct {
	mu      sync.Mutex
	hits    map[string]*window
	limit   int
	window  time.Duration
	clock   clock.Clock
	lastGC  time.Time
	gcEvery time.Duration
}

type window struct {
	count int
	start time.Time
}

func newRateLimiter(limit int, per time.Duration, c clock.Clock) *rateLimiter {
	return &rateLimiter{
		hits:    map[string]*window{},
		limit:   limit,
		window:  per,
		clock:   c,
		lastGC:  c.Now(),
		gcEvery: per,
	}
}

// allow reports whether this call is within the limit, and how long to wait.
func (rl *rateLimiter) allow(key string) (bool, time.Duration) {
	if rl.limit <= 0 {
		return true, 0
	}
	now := rl.clock.Now()

	rl.mu.Lock()
	defer rl.mu.Unlock()

	if now.Sub(rl.lastGC) > rl.gcEvery {
		for k, w := range rl.hits {
			if now.Sub(w.start) > rl.window {
				delete(rl.hits, k)
			}
		}
		rl.lastGC = now
	}

	w, ok := rl.hits[key]
	if !ok || now.Sub(w.start) >= rl.window {
		rl.hits[key] = &window{count: 1, start: now}
		return true, 0
	}
	if w.count >= rl.limit {
		return false, w.start.Add(rl.window).Sub(now)
	}
	w.count++
	return true, 0
}

// limitMail guards the endpoints that send an email.
func (s *Server) limitMail(bucket string, next http.HandlerFunc) http.HandlerFunc {
	return s.limitWith(s.mailLimiter, bucket, next)
}

// limitCode guards the endpoints that check a code.
func (s *Server) limitCode(bucket string, next http.HandlerFunc) http.HandlerFunc {
	return s.limitWith(s.codeLimiter, bucket, next)
}

func (s *Server) limitWith(limiter *rateLimiter, bucket string, next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		key := bucket + "|" + clientIP(r, s.proxyHops)
		if ok, retry := limiter.allow(key); !ok {
			writeProblem(w, r, http.StatusTooManyRequests, "rate_limited",
				"Too many requests from your network. Try again shortly.", nil, retry)
			return
		}
		next(w, r)
	}
}

type ctxKey string

const requestIDKey ctxKey = "requestID"

// withRequestLog gives every request an id and one log line, which is what
// makes a report like "it failed at 14:02" findable in the logs.
func (s *Server) withRequestLog(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := s.clock.Now()
		rid := r.Header.Get("X-Request-Id")
		if rid == "" || len(rid) > 64 {
			rid = randomRequestID()
		}
		w.Header().Set("X-Request-Id", rid)
		rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}

		next.ServeHTTP(rec, r.WithContext(context.WithValue(r.Context(), requestIDKey, rid)))

		s.log.Info("request",
			"id", rid,
			"method", r.Method,
			"path", r.URL.Path,
			"status", rec.status,
			"ms", s.clock.Now().Sub(start).Milliseconds(),
			"ip", clientIP(r, s.proxyHops))
	})
}

type statusRecorder struct {
	http.ResponseWriter
	status int
	wrote  bool
}

func (r *statusRecorder) WriteHeader(status int) {
	if !r.wrote {
		r.status = status
		r.wrote = true
	}
	r.ResponseWriter.WriteHeader(status)
}

func (r *statusRecorder) Write(b []byte) (int, error) {
	r.wrote = true
	return r.ResponseWriter.Write(b)
}

// withCORS allows the deployed web app's origin only. With no origin
// configured (local docker compose, where Next.js proxies /api itself) no CORS
// headers are sent at all.
func (s *Server) withCORS(next http.Handler) http.Handler {
	allowed := map[string]bool{}
	for _, o := range s.allowOrigins {
		allowed[strings.TrimRight(o, "/")] = true
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := strings.TrimRight(r.Header.Get("Origin"), "/")
		if origin != "" && allowed[origin] {
			w.Header().Set("Access-Control-Allow-Origin", origin)
			w.Header().Set("Vary", "Origin")
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, DELETE, OPTIONS")
			w.Header().Set("Access-Control-Allow-Headers", "Authorization, Content-Type, Idempotency-Key, X-Request-Id")
			w.Header().Set("Access-Control-Max-Age", "600")
		}
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// withSecurityHeaders sets the few headers that make sense for a JSON API.
func withSecurityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("Cache-Control", "no-store")
		next.ServeHTTP(w, r)
	})
}

// withRecover turns a panic into a 500 instead of a dropped connection.
func (s *Server) withRecover(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if rec := recover(); rec != nil {
				s.log.Error("panic", "path", r.URL.Path, "recovered", rec)
				writeProblem(w, r, http.StatusInternalServerError, "internal_error",
					"Something went wrong on our side. Please try again.", nil, 0)
			}
		}()
		next.ServeHTTP(w, r)
	})
}
