package httpapi

import (
	"crypto/sha256"
	"crypto/subtle"
	"net/http"
	"strings"

	"github.com/hungntsee/seats/api/internal/seats"
)

// requireAdmin guards everything under /api/v1/admin.
//
// There are no organiser accounts in this assessment, so the organiser's side
// is behind one shared bearer token from the environment. The compare is
// constant-time over a hash of both sides: comparing the strings directly would
// leak the token's length and its first differing byte through timing, and
// hashing first keeps the compare over fixed-length input.
func (s *Server) requireAdmin(next http.HandlerFunc) http.HandlerFunc {
	want := sha256.Sum256([]byte(s.adminToken))
	return func(w http.ResponseWriter, r *http.Request) {
		if s.adminToken == "" {
			// A build with no token configured must not fall open.
			writeError(w, r, s.log, seats.ErrUnauthorized)
			return
		}
		header := r.Header.Get("Authorization")
		token := strings.TrimSpace(strings.TrimPrefix(header, "Bearer "))
		if !strings.HasPrefix(header, "Bearer ") || token == "" {
			writeError(w, r, s.log, seats.ErrUnauthorized)
			return
		}
		got := sha256.Sum256([]byte(token))
		if subtle.ConstantTimeCompare(got[:], want[:]) != 1 {
			writeError(w, r, s.log, seats.ErrUnauthorized)
			return
		}
		next(w, r)
	}
}

func (s *Server) adminListEvents(w http.ResponseWriter, r *http.Request) {
	events, err := s.svc.ListEvents(r.Context())
	if err != nil {
		writeError(w, r, s.log, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"events": events})
}

func (s *Server) adminGetEvent(w http.ResponseWriter, r *http.Request) {
	view, err := s.svc.GetEventAdmin(r.Context(), r.PathValue("eventId"))
	if err != nil {
		writeError(w, r, s.log, err)
		return
	}
	writeJSON(w, http.StatusOK, view)
}

func (s *Server) adminRemoveSignup(w http.ResponseWriter, r *http.Request) {
	result, err := s.svc.RemoveSignup(r.Context(), r.PathValue("signupId"))
	if err != nil {
		writeError(w, r, s.log, err)
		return
	}
	writeJSON(w, http.StatusOK, result)
}
