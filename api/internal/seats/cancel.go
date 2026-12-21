package seats

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"

	emailpkg "github.com/hungntsee/seats/api/internal/email"
	"github.com/hungntsee/seats/api/internal/id"
	"github.com/hungntsee/seats/api/internal/otp"
)

// CancelRequestInput is the body of POST /api/v1/events/{id}/cancel/request.
type CancelRequestInput struct {
	Email string `json:"email"`
}

// CancelVerifyInput is the body of POST /api/v1/events/{id}/cancel/verify.
type CancelVerifyInput struct {
	Email string `json:"email"`
	Code  string `json:"code"`
}

// cancelAnswer is the one sentence this endpoint always returns.
const cancelAnswer = "If that email is registered for this event, we've sent it a cancellation code."

// RequestCancel mails a cancellation code to an address that has a place.
//
// The answer is the same whether or not the address has one. Without that, the
// endpoint would be a way to ask "did this person sign up?" for any email, and
// the event page deliberately shows names only.
func (s *Service) RequestCancel(ctx context.Context, eventID string, in CancelRequestInput) (*CancelRequestResult, error) {
	if !id.IsUUID(eventID) {
		return nil, ErrEventNotFound
	}
	addr := normalizeEmail(in.Email)
	if !validEmail(addr) {
		return nil, ErrValidation(map[string]string{"email": "Enter a valid email address."})
	}
	now := s.clock.Now()
	result := &CancelRequestResult{Message: cancelAnswer}

	err := s.withTx(ctx, func(ctx context.Context, tx pgx.Tx) ([]emailpkg.Message, error) {
		ev, err := lockEvent(ctx, tx, eventID)
		if err != nil {
			return nil, err
		}
		if !now.Before(ev.startsAt) {
			return nil, ErrEventStarted
		}
		messages, err := s.releaseAndPromote(ctx, tx, ev, now)
		if err != nil {
			return nil, err
		}

		row, found, err := activeSignupByEmail(ctx, tx, ev.id, addr)
		if err != nil {
			return nil, err
		}
		if !found {
			return messages, nil // same answer, no mail
		}

		// Per-signup limit, on top of the per-IP rate limit, so nobody can have
		// someone else's inbox filled with codes.
		if stored, _, err := s.latestCode(ctx, tx, row.id, otp.PurposeCancel); err == nil {
			if !s.otp.CanResend(stored.SentAt, now) {
				return messages, nil // same answer, no second mail
			}
		}

		code, err := s.issueCode(ctx, tx, row.id, otp.PurposeCancel, now, now.Add(s.otp.TTL()), 0)
		if err != nil {
			return nil, err
		}
		// In demo mode the code comes back in the response, which is also the
		// one case where this endpoint stops answering identically for an
		// address that has no place. The README says so.
		result.DemoCode = s.demoCode(code)
		return append(messages, cancelCodeMail(ev, row.name, row.email, code, s.otp.TTL())), nil
	})
	if err != nil {
		return nil, err
	}
	return result, nil
}

// ConfirmCancel gives up a place once the code from the mail is entered, and
// promotes the first verified person on the waitlist into the freed seat.
//
// Knowing an email is not enough: without the code the place is untouched.
func (s *Service) ConfirmCancel(ctx context.Context, eventID string, in CancelVerifyInput) (*CancelResult, error) {
	if !id.IsUUID(eventID) {
		return nil, ErrEventNotFound
	}
	addr := normalizeEmail(in.Email)
	if !validEmail(addr) {
		return nil, ErrValidation(map[string]string{"email": "Enter a valid email address."})
	}
	if !validCode(in.Code) {
		return nil, ErrCodeUsed
	}
	now := s.clock.Now()
	var result *CancelResult

	err := s.withTx(ctx, func(ctx context.Context, tx pgx.Tx) ([]emailpkg.Message, error) {
		ev, err := lockEvent(ctx, tx, eventID)
		if err != nil {
			return nil, err
		}
		if !now.Before(ev.startsAt) {
			return nil, ErrEventStarted
		}
		messages, err := s.releaseAndPromote(ctx, tx, ev, now)
		if err != nil {
			return nil, err
		}

		row, found, err := activeSignupByEmail(ctx, tx, ev.id, addr)
		if err != nil {
			return nil, err
		}
		if !found {
			// An unknown email gets the same answer as a wrong code.
			return messages, ErrCodeUsed.Committing()
		}

		stored, codeID, err := s.latestCode(ctx, tx, row.id, otp.PurposeCancel)
		if err != nil {
			return messages, err
		}
		switch s.otp.Check(stored, in.Code, now) {
		case otp.Valid:
			// keep going
		case otp.Wrong:
			if err := s.countAttempt(ctx, tx, codeID); err != nil {
				return nil, err
			}
			return messages, ErrInvalidCode(s.otp.AttemptsLeft(stored) - 1).Committing()
		case otp.Locked:
			// A locked cancel code does not touch the place: the worst someone
			// who guesses can do is force the owner to ask for a new code.
			if err := s.countAttempt(ctx, tx, codeID); err != nil {
				return nil, err
			}
			return messages, ErrTooManyTries.Committing()
		case otp.Expired:
			return messages, ErrCodeExpired.Committing()
		case otp.Consumed:
			return messages, ErrCodeUsed.Committing()
		}

		if err := s.consumeCode(ctx, tx, codeID, now); err != nil {
			return nil, err
		}
		if _, err := tx.Exec(ctx, `
			UPDATE signups SET status = 'cancelled', expires_at = NULL, updated_at = $2
			 WHERE id = $1::uuid`, row.id, now); err != nil {
			return nil, fmt.Errorf("cancel signup: %w", err)
		}

		// Giving up a confirmed seat frees one, so run the promotion again.
		// Giving up a waitlist place frees nothing and promotes nobody.
		promoted, err := s.releaseAndPromote(ctx, tx, ev, now)
		if err != nil {
			return nil, err
		}
		confirmed, held, err := seatsTaken(ctx, tx, ev.id)
		if err != nil {
			return nil, err
		}
		result = &CancelResult{
			Status:        StatusCancelled,
			SeatsLeft:     max(ev.capacity-confirmed-held, 0),
			FreedSeat:     row.status == StatusConfirmed || row.status == StatusHeld,
			PromotedCount: len(promoted),
			Message:       "Your spot has been cancelled.",
		}
		return append(messages, promoted...), nil
	})
	if err != nil {
		return nil, err
	}
	return result, nil
}
