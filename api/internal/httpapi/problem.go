// Package httpapi exposes the service over HTTP.
package httpapi

import (
	"encoding/json"
	"errors"
	"log/slog"
	"math"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/hungntsee/seats/api/internal/seats"
)

// Problem is an RFC 9457 problem details document. Every error from this API
// has this shape, so the web app has one place to read a message from.
type Problem struct {
	Type     string            `json:"type"`
	Title    string            `json:"title"`
	Status   int               `json:"status"`
	Detail   string            `json:"detail,omitempty"`
	Instance string            `json:"instance,omitempty"`
	Code     string            `json:"code,omitempty"`
	Errors   map[string]string `json:"errors,omitempty"`
}

const problemContentType = "application/problem+json"

// writeProblem renders a problem document.
func writeProblem(w http.ResponseWriter, r *http.Request, status int, code, detail string, fields map[string]string, retryAfter time.Duration) {
	if retryAfter > 0 {
		seconds := int(math.Ceil(retryAfter.Seconds()))
		if seconds < 1 {
			seconds = 1
		}
		w.Header().Set("Retry-After", strconv.Itoa(seconds))
	}
	p := Problem{
		Type:     "/problems/" + code,
		Title:    titleFor(code, status),
		Status:   status,
		Detail:   detail,
		Instance: r.URL.Path,
		Code:     code,
		Errors:   fields,
	}
	w.Header().Set("Content-Type", problemContentType)
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(p)
}

// writeError maps a service error to a response. Anything that is not a known
// domain error is a bug: it is logged in full and reported as a bare 500, so
// internals never reach the client.
func writeError(w http.ResponseWriter, r *http.Request, log *slog.Logger, err error) {
	var domainErr *seats.Error
	if errors.As(err, &domainErr) {
		writeProblem(w, r, domainErr.Status, domainErr.Code, domainErr.Detail, domainErr.Fields, domainErr.RetryAfter)
		return
	}
	log.Error("unhandled error", "method", r.Method, "path", r.URL.Path, "error", err)
	writeProblem(w, r, http.StatusInternalServerError, "internal_error",
		"Something went wrong on our side. Please try again.", nil, 0)
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}

func titleFor(code string, status int) string {
	if code == "" {
		return http.StatusText(status)
	}
	return strings.ToUpper(code[:1]) + strings.ReplaceAll(code[1:], "_", " ")
}

// decodeJSON reads a small JSON body and rejects anything unexpected, so a
// typo in a field name is reported instead of silently ignored.
func decodeJSON(w http.ResponseWriter, r *http.Request, dst any) bool {
	r.Body = http.MaxBytesReader(w, r.Body, 16*1024)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		writeProblem(w, r, http.StatusBadRequest, "invalid_body",
			"The request body is not valid JSON for this endpoint.", nil, 0)
		return false
	}
	return true
}
