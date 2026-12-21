package httpapi

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/hungntsee/seats/api/internal/clock"
	"github.com/hungntsee/seats/api/internal/config"
	"github.com/hungntsee/seats/api/internal/seats"
)

// Server wires the HTTP routes to the seat service.
type Server struct {
	svc   *seats.Service
	pool  *pgxpool.Pool
	clock clock.Clock
	log   *slog.Logger
	// Two limiters: sending mail is the expensive, abusable action, so it is
	// held to a few per window. Checking a code is cheap and a person may
	// reasonably mistype, and brute force is already capped at five tries per
	// signup, so that one is looser.
	mailLimiter  *rateLimiter
	codeLimiter  *rateLimiter
	proxyHops    int
	allowOrigins []string
	adminToken   string
}

func NewServer(svc *seats.Service, pool *pgxpool.Pool, c clock.Clock, cfg config.Config, log *slog.Logger) *Server {
	return &Server{
		svc:          svc,
		pool:         pool,
		clock:        c,
		log:          log,
		mailLimiter:  newRateLimiter(cfg.RateLimit, cfg.RateWindow, c),
		codeLimiter:  newRateLimiter(codeLimit(cfg), cfg.RateWindow, c),
		proxyHops:    cfg.ProxyHops,
		allowOrigins: cfg.AllowOrigins,
		adminToken:   cfg.AdminToken,
	}
}

// Handler builds the router. Everything lives under /api/v1 so a later version
// can be added beside it instead of breaking this one.
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /api/v1/health", s.health)

	// The organiser's side. Creating an event lives here and nowhere else:
	// anyone with the link could create one before, which is not a product.
	mux.HandleFunc("GET /api/v1/admin/events", s.requireAdmin(s.adminListEvents))
	mux.HandleFunc("POST /api/v1/admin/events", s.requireAdmin(s.withIdempotency(s.createEvent)))
	mux.HandleFunc("GET /api/v1/admin/events/{eventId}", s.requireAdmin(s.adminGetEvent))
	mux.HandleFunc("DELETE /api/v1/admin/signups/{signupId}", s.requireAdmin(s.adminRemoveSignup))

	// The attendee's side. The event view carries counts only; a place carries
	// where that one place stands.
	mux.HandleFunc("GET /api/v1/events/{eventId}", s.getEvent)
	mux.HandleFunc("GET /api/v1/signups/{signupId}", s.getSignup)

	// The endpoints that send mail or check codes are rate limited per client
	// address, and are the ones worth retrying safely with an Idempotency-Key.
	mux.HandleFunc("POST /api/v1/events/{eventId}/signups", s.limitMail("signup", s.withIdempotency(s.submit)))
	mux.HandleFunc("POST /api/v1/signups/{signupId}/verify", s.limitCode("verify", s.withIdempotency(s.verify)))
	mux.HandleFunc("POST /api/v1/signups/{signupId}/resend", s.limitMail("resend", s.withIdempotency(s.resend)))
	mux.HandleFunc("POST /api/v1/events/{eventId}/cancel/request", s.limitMail("cancel", s.withIdempotency(s.cancelRequest)))
	mux.HandleFunc("POST /api/v1/events/{eventId}/cancel/verify", s.limitCode("cancel-verify", s.withIdempotency(s.cancelVerify)))

	mux.HandleFunc("/", s.notFound)

	var h http.Handler = mux
	h = withSecurityHeaders(h)
	h = s.withCORS(h)
	h = s.withRequestLog(h)
	h = s.withRecover(h)
	return h
}

// codeLimit defaults the code bucket to four times the mail bucket when it is
// not configured, and keeps 0 (unlimited, used by tests) as 0.
func codeLimit(cfg config.Config) int {
	if cfg.RateCode > 0 {
		return cfg.RateCode
	}
	if cfg.RateLimit <= 0 {
		return 0
	}
	return cfg.RateLimit * 4
}

func (s *Server) notFound(w http.ResponseWriter, r *http.Request) {
	writeProblem(w, r, http.StatusNotFound, "route_not_found", "No endpoint matches this path.", nil, 0)
}

// health is what the hosting platform polls and what tells a reviewer the API
// is awake. It checks the database too, since an API that cannot reach the
// database is not healthy.
func (s *Server) health(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()
	if err := s.pool.Ping(ctx); err != nil {
		s.log.Error("health check failed", "error", err)
		writeProblem(w, r, http.StatusServiceUnavailable, "database_unavailable",
			"The database is not reachable right now.", nil, 0)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"status": "ok",
		"time":   s.clock.Now(),
	})
}
