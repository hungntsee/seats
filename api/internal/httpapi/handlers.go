package httpapi

import (
	"net/http"

	"github.com/hungntsee/seats/api/internal/seats"
)

func (s *Server) createEvent(w http.ResponseWriter, r *http.Request) {
	var in seats.CreateEventInput
	if !decodeJSON(w, r, &in) {
		return
	}
	event, err := s.svc.CreateEvent(r.Context(), in)
	if err != nil {
		writeError(w, r, s.log, err)
		return
	}
	w.Header().Set("Location", "/api/v1/events/"+event.ID)
	writeJSON(w, http.StatusCreated, event)
}

func (s *Server) getEvent(w http.ResponseWriter, r *http.Request) {
	view, err := s.svc.GetEvent(r.Context(), r.PathValue("eventId"))
	if err != nil {
		writeError(w, r, s.log, err)
		return
	}
	writeJSON(w, http.StatusOK, view)
}

func (s *Server) submit(w http.ResponseWriter, r *http.Request) {
	var in seats.SubmitInput
	if !decodeJSON(w, r, &in) {
		return
	}
	result, err := s.svc.Submit(r.Context(), r.PathValue("eventId"), in)
	if err != nil {
		writeError(w, r, s.log, err)
		return
	}
	writeJSON(w, http.StatusCreated, result)
}

type codeInput struct {
	Code string `json:"code"`
}

func (s *Server) verify(w http.ResponseWriter, r *http.Request) {
	var in codeInput
	if !decodeJSON(w, r, &in) {
		return
	}
	result, err := s.svc.Verify(r.Context(), r.PathValue("signupId"), in.Code)
	if err != nil {
		writeError(w, r, s.log, err)
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func (s *Server) resend(w http.ResponseWriter, r *http.Request) {
	if err := s.svc.Resend(r.Context(), r.PathValue("signupId")); err != nil {
		writeError(w, r, s.log, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{
		"message": "A new code is on its way. It does not extend the hold.",
	})
}

func (s *Server) cancelRequest(w http.ResponseWriter, r *http.Request) {
	var in seats.CancelRequestInput
	if !decodeJSON(w, r, &in) {
		return
	}
	message, err := s.svc.RequestCancel(r.Context(), r.PathValue("eventId"), in)
	if err != nil {
		writeError(w, r, s.log, err)
		return
	}
	// Always the same answer, so this cannot be used to ask whether an address
	// signed up.
	writeJSON(w, http.StatusAccepted, map[string]string{"message": message})
}

func (s *Server) cancelVerify(w http.ResponseWriter, r *http.Request) {
	var in seats.CancelVerifyInput
	if !decodeJSON(w, r, &in) {
		return
	}
	result, err := s.svc.ConfirmCancel(r.Context(), r.PathValue("eventId"), in)
	if err != nil {
		writeError(w, r, s.log, err)
		return
	}
	writeJSON(w, http.StatusOK, result)
}
