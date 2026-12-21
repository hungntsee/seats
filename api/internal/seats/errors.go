package seats

import (
	"fmt"
	"net/http"
	"time"
)

// Error is a failure the caller is allowed to see. The HTTP layer turns it
// into a ProblemDetails response; anything else becomes a 500 with no detail.
type Error struct {
	Code       string        // machine-readable, e.g. "duplicate_signup"
	Status     int           // HTTP status
	Detail     string        // one sentence for the user
	RetryAfter time.Duration // set on 429
	Fields     map[string]string
	// Commit asks withTx to commit before returning this error. Some failures
	// change state on purpose: a wrong code has to count the attempt, and the
	// fifth wrong code has to release the seat. Rolling those back would make
	// the five-try limit unreachable.
	Commit bool
}

// Committing returns a copy of the error that keeps the work done so far.
func (e *Error) Committing() *Error {
	c := *e
	c.Commit = true
	return &c
}

func (e *Error) Error() string { return fmt.Sprintf("%s: %s", e.Code, e.Detail) }

func badRequest(code, detail string) *Error {
	return &Error{Code: code, Status: http.StatusBadRequest, Detail: detail}
}

func conflict(code, detail string) *Error {
	return &Error{Code: code, Status: http.StatusConflict, Detail: detail}
}

func notFound(code, detail string) *Error {
	return &Error{Code: code, Status: http.StatusNotFound, Detail: detail}
}

var (
	ErrEventNotFound  = notFound("event_not_found", "We couldn't find that event.")
	ErrSignupNotFound = notFound("signup_not_found", "We couldn't find that registration.")
	ErrEventStarted   = conflict("event_started", "This event has already started. Sign-ups and cancellations are closed.")
	ErrDuplicateEmail = conflict("duplicate_signup", "This email is already registered for this event. Cancel that spot first if you want to sign up again.")
	ErrAlreadyDone    = conflict("already_verified", "This spot is already confirmed.")
	ErrNotPending     = conflict("not_pending", "This spot is no longer waiting for a code. Sign up again to get a new one.")
	ErrHoldExpired    = conflict("hold_expired", "Your 10-minute hold ran out and the seat went back. Sign up again to get a new one.")
	ErrCodeExpired    = badRequest("code_expired", "That code has expired. Request a new one.")
	ErrCodeUsed       = badRequest("invalid_code", "That code isn't valid.")
	ErrTooManyTries   = badRequest("too_many_attempts", "Too many incorrect codes. Request a new one and try again.")
	ErrAlreadyRemoved = conflict("already_removed", "That spot has already been cancelled or has expired.")
	ErrUnauthorized   = &Error{Code: "unauthorized", Status: http.StatusUnauthorized, Detail: "This action needs a valid organiser token."}
)

// ErrInvalidCode carries how many tries are left, so the user knows when the
// place is about to be released.
func ErrInvalidCode(attemptsLeft int) *Error {
	return &Error{
		Code:   "invalid_code",
		Status: http.StatusBadRequest,
		Detail: fmt.Sprintf("That code isn't valid. %d tries left before the spot is released.", attemptsLeft),
	}
}

// ErrResendTooSoon is a 429 with Retry-After.
func ErrResendTooSoon(wait time.Duration) *Error {
	return &Error{
		Code:       "resend_too_soon",
		Status:     http.StatusTooManyRequests,
		Detail:     "We sent a code recently. Wait a moment before requesting another.",
		RetryAfter: wait,
	}
}

// ErrValidation reports which fields were wrong.
func ErrValidation(fields map[string]string) *Error {
	return &Error{
		Code:   "validation_failed",
		Status: http.StatusBadRequest,
		Detail: "Some details are missing or invalid.",
		Fields: fields,
	}
}
