package seats

import (
	"context"
	"errors"
	"fmt"
	"net/mail"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	emailpkg "github.com/hungntsee/seats/api/internal/email"
	"github.com/hungntsee/seats/api/internal/id"
	"github.com/hungntsee/seats/api/internal/otp"
)

// SubmitInput is the body of POST /api/v1/events/{id}/signups.
type SubmitInput struct {
	Name  string `json:"name"`
	Email string `json:"email"`
	// Age is asked for only when the event has an age limit, so it is a
	// pointer: "not sent" and "sent as 0" must not look the same.
	Age *int `json:"age"`
}

// Submit reserves a place for whoever clicked first.
//
// In one transaction: lock the event, release anything expired (which may
// promote someone), count the seats in use including the ones on hold, then
// either hold a seat for 10 minutes or add the person to the queue. The code
// mail goes out after the commit.
func (s *Service) Submit(ctx context.Context, eventID string, in SubmitInput) (*SubmitResult, error) {
	if !id.IsUUID(eventID) {
		return nil, ErrEventNotFound
	}
	name := strings.TrimSpace(in.Name)
	addr := normalizeEmail(in.Email)
	fields := map[string]string{}
	if name == "" || len([]rune(name)) > 100 {
		fields["name"] = "Enter your name, up to 100 characters."
	}
	if !validEmail(addr) {
		fields["email"] = "Enter a valid email address."
	}
	if len(fields) > 0 {
		return nil, ErrValidation(fields)
	}

	now := s.clock.Now()
	var result *SubmitResult

	err := s.withTx(ctx, func(ctx context.Context, tx pgx.Tx) ([]emailpkg.Message, error) {
		ev, err := lockEvent(ctx, tx, eventID)
		if err != nil {
			return nil, err
		}
		if !now.Before(ev.startsAt) {
			return nil, ErrEventStarted
		}
		// The age limit belongs to the event, so it can only be checked once
		// the event row is in hand.
		if err := checkAge(ev.minAge, in.Age); err != nil {
			return nil, err
		}
		messages, err := s.releaseAndPromote(ctx, tx, ev, now)
		if err != nil {
			return nil, err
		}

		confirmed, held, err := seatsTaken(ctx, tx, ev.id)
		if err != nil {
			return nil, err
		}

		status := StatusQueued
		if confirmed+held < ev.capacity {
			status = StatusHeld
		}
		expiresAt := now.Add(s.holdTTL)

		signupID, err := id.New()
		if err != nil {
			return nil, err
		}
		_, err = tx.Exec(ctx, `
			INSERT INTO signups (id, event_id, name, email, age, status, submitted_at, expires_at, updated_at)
			VALUES ($1::uuid, $2::uuid, $3, $4, $5, $6, $7, $8, $7)`,
			signupID, ev.id, name, addr, storedAge(ev.minAge, in.Age), status, now, expiresAt)
		if isUniqueViolation(err) {
			// ux_active_email: the same email already has a live place. Two
			// simultaneous requests cannot both get past this.
			return nil, ErrDuplicateEmail
		}
		if err != nil {
			return nil, fmt.Errorf("insert signup: %w", err)
		}

		code, err := s.issueCode(ctx, tx, signupID, otp.PurposeSignup, now, expiresAt, 0)
		if err != nil {
			return nil, err
		}

		seatsLeft := max(ev.capacity-confirmed-held-boolToInt(status == StatusHeld), 0)
		result = &SubmitResult{
			SignupID:  signupID,
			Status:    status,
			SeatsLeft: seatsLeft,
			DemoCode:  s.demoCode(code),
			Message:   submitMessage(status, s.holdTTL),
		}
		if status == StatusHeld {
			hold := expiresAt
			result.ExpiresAt = &hold
		} else {
			// Where this person would land if they enter their code now. People
			// who submitted earlier but have not verified yet can still slot in
			// ahead of them, for at most 10 minutes.
			var ahead int
			if err := tx.QueryRow(ctx, `
				SELECT count(*) FROM signups
				 WHERE event_id = $1::uuid AND status = 'waitlisted'`, ev.id).Scan(&ahead); err != nil {
				return nil, fmt.Errorf("count waitlist: %w", err)
			}
			pos := ahead + 1
			result.WaitlistPosition = &pos
			hold := expiresAt
			result.ExpiresAt = &hold
		}

		messages = append(messages, codeMail(ev, name, addr, code, s.otp.TTL(), status == StatusHeld))
		return messages, nil
	})
	if err != nil {
		return nil, err
	}
	return result, nil
}

// Verify turns a held seat into a confirmed one, or a queue entry into a
// confirmed seat if one is free and a waitlist place otherwise.
func (s *Service) Verify(ctx context.Context, signupID, code string) (*VerifyResult, error) {
	if !id.IsUUID(signupID) {
		return nil, ErrSignupNotFound
	}
	if !validCode(code) {
		return nil, ErrInvalidCode(s.otp.MaxAttempts())
	}

	now := s.clock.Now()
	var result *VerifyResult

	err := s.withTx(ctx, func(ctx context.Context, tx pgx.Tx) ([]emailpkg.Message, error) {
		pre, err := loadSignup(ctx, tx, signupID)
		if err != nil {
			return nil, err
		}
		ev, err := lockEvent(ctx, tx, pre.eventID)
		if err != nil {
			return nil, err
		}
		if !now.Before(ev.startsAt) {
			return nil, ErrEventStarted
		}
		// This may expire the very signup being verified, which is the point:
		// someone who waits 11 minutes must not get the seat.
		messages, err := s.releaseAndPromote(ctx, tx, ev, now)
		if err != nil {
			return nil, err
		}
		row, err := loadSignup(ctx, tx, signupID)
		if err != nil {
			return nil, err
		}

		switch row.status {
		case StatusConfirmed, StatusWaitlisted:
			return nil, ErrAlreadyDone
		case StatusExpired:
			return nil, ErrHoldExpired
		case StatusCancelled:
			return nil, ErrNotPending
		}

		stored, codeID, err := s.latestCode(ctx, tx, signupID, otp.PurposeSignup)
		if err != nil {
			return nil, err
		}
		switch s.otp.Check(stored, code, now) {
		case otp.Valid:
			// keep going
		case otp.Wrong:
			if err := s.countAttempt(ctx, tx, codeID); err != nil {
				return nil, err
			}
			// Committing: the attempt must be counted even though the request
			// failed, otherwise five wrong tries would never add up.
			return messages, ErrInvalidCode(s.otp.AttemptsLeft(stored) - 1).Committing()
		case otp.Locked:
			// Too many wrong codes: give the seat back right away rather than
			// make everyone else wait out the remaining hold.
			if err := s.countAttempt(ctx, tx, codeID); err != nil {
				return nil, err
			}
			if _, err := tx.Exec(ctx, `
				UPDATE signups SET status = 'expired', expires_at = NULL, updated_at = $2
				 WHERE id = $1::uuid`, signupID, now); err != nil {
				return nil, fmt.Errorf("release after too many attempts: %w", err)
			}
			promoted, err := s.releaseAndPromote(ctx, tx, ev, now)
			if err != nil {
				return nil, err
			}
			return append(messages, promoted...), ErrTooManyTries.Committing()
		case otp.Expired:
			return nil, ErrCodeExpired
		case otp.Consumed:
			return nil, ErrCodeUsed
		}

		if err := s.consumeCode(ctx, tx, codeID, now); err != nil {
			return nil, err
		}

		confirmed, held, err := seatsTaken(ctx, tx, ev.id)
		if err != nil {
			return nil, err
		}
		newStatus := StatusConfirmed
		if row.status == StatusQueued {
			// A seat may have come free since they queued; otherwise they join
			// the waitlist and can be promoted from now on.
			if confirmed+held >= ev.capacity {
				newStatus = StatusWaitlisted
			}
		}
		if _, err := tx.Exec(ctx, `
			UPDATE signups
			   SET status = $2, verified_at = $3, expires_at = NULL, updated_at = $3
			 WHERE id = $1::uuid`, signupID, newStatus, now); err != nil {
			return nil, fmt.Errorf("verify signup: %w", err)
		}

		confirmed, held, err = seatsTaken(ctx, tx, ev.id)
		if err != nil {
			return nil, err
		}
		result = &VerifyResult{
			SignupID:  signupID,
			Status:    newStatus,
			SeatsLeft: max(ev.capacity-confirmed-held, 0),
			Message:   verifyMessage(newStatus),
		}
		if newStatus == StatusWaitlisted {
			pos, err := waitlistPosition(ctx, tx, signupID)
			if err != nil {
				return nil, err
			}
			result.WaitlistPosition = pos
		}
		return messages, nil
	})
	if err != nil {
		return nil, err
	}
	return result, nil
}

// Resend sends a new code for a signup that is still waiting for one.
//
// It never extends the hold: the new code expires with the hold, not 10 minutes
// from now, and the wrong-attempt count carries over, so asking for codes is
// not a way around the five-try limit.
func (s *Service) Resend(ctx context.Context, signupID string) (*ResendResult, error) {
	if !id.IsUUID(signupID) {
		return nil, ErrSignupNotFound
	}
	now := s.clock.Now()
	var result *ResendResult

	err := s.withTx(ctx, func(ctx context.Context, tx pgx.Tx) ([]emailpkg.Message, error) {
		pre, err := loadSignup(ctx, tx, signupID)
		if err != nil {
			return nil, err
		}
		ev, err := lockEvent(ctx, tx, pre.eventID)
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
		row, err := loadSignup(ctx, tx, signupID)
		if err != nil {
			return nil, err
		}
		if row.status != StatusHeld && row.status != StatusQueued {
			if row.status == StatusExpired {
				return nil, ErrHoldExpired
			}
			return nil, ErrNotPending
		}

		stored, _, err := s.latestCode(ctx, tx, signupID, otp.PurposeSignup)
		if err != nil {
			return nil, err
		}
		if !s.otp.CanResend(stored.SentAt, now) {
			wait := stored.SentAt.Add(s.otp.ResendEvery()).Sub(now)
			return nil, ErrResendTooSoon(wait)
		}
		if stored.Attempts >= s.otp.MaxAttempts() {
			return nil, ErrTooManyTries
		}

		expiry := now.Add(s.otp.TTL())
		if row.expiresAt != nil && row.expiresAt.Before(expiry) {
			expiry = *row.expiresAt // the hold, not the code, sets the deadline
		}
		code, err := s.issueCode(ctx, tx, signupID, otp.PurposeSignup, now, expiry, stored.Attempts)
		if err != nil {
			return nil, err
		}
		result = &ResendResult{
			Message:  "A new code is on its way. It doesn't extend your hold.",
			DemoCode: s.demoCode(code),
		}
		messages = append(messages, codeMail(ev, row.name, row.email, code, expiry.Sub(now), row.status == StatusHeld))
		return messages, nil
	})
	if err != nil {
		return nil, err
	}
	return result, nil
}

// checkAge enforces the event's age limit, if it has one. An event with no
// limit never asks for an age and ignores one that is sent anyway.
func checkAge(minAge, age *int) error {
	if minAge == nil {
		return nil
	}
	limit := *minAge
	if age == nil {
		return ErrValidation(map[string]string{
			"age": fmt.Sprintf("Enter your age. This event is for ages %d and over.", limit),
		})
	}
	if *age < 1 || *age > 120 {
		return ErrValidation(map[string]string{
			"age": "Enter your age as a number between 1 and 120.",
		})
	}
	if *age < limit {
		return ErrValidation(map[string]string{
			"age": fmt.Sprintf("This event is for ages %d and over.", limit),
		})
	}
	return nil
}

// storedAge keeps the age only for events that asked for it, so an event with
// no limit never holds a number nobody needed.
func storedAge(minAge, age *int) *int {
	if minAge == nil {
		return nil
	}
	return age
}

// issueCode stores a new code and invalidates the earlier ones for the same
// signup and purpose, so only the newest code works.
func (s *Service) issueCode(ctx context.Context, tx pgx.Tx, signupID string, purpose otp.Purpose, now, expiresAt time.Time, carryAttempts int) (string, error) {
	if _, err := tx.Exec(ctx, `
		UPDATE otp_codes SET consumed_at = $3
		 WHERE signup_id = $1::uuid AND purpose = $2 AND consumed_at IS NULL`,
		signupID, string(purpose), now); err != nil {
		return "", fmt.Errorf("invalidate earlier codes: %w", err)
	}
	code, err := s.otp.Generate()
	if err != nil {
		return "", err
	}
	codeID, err := id.New()
	if err != nil {
		return "", err
	}
	if _, err := tx.Exec(ctx, `
		INSERT INTO otp_codes (id, signup_id, purpose, code_hash, expires_at, attempts, sent_at)
		VALUES ($1::uuid, $2::uuid, $3, $4, $5, $6, $7)`,
		codeID, signupID, string(purpose), s.otp.Hash(code), expiresAt, carryAttempts, now); err != nil {
		return "", fmt.Errorf("insert code: %w", err)
	}
	return code, nil
}

// latestCode reads the newest code for a signup and purpose. A signup with no
// code at all is treated as a wrong code rather than a 500.
func (s *Service) latestCode(ctx context.Context, tx pgx.Tx, signupID string, purpose otp.Purpose) (otp.Code, string, error) {
	var c otp.Code
	var codeID string
	err := tx.QueryRow(ctx, `
		SELECT id::text, code_hash, expires_at, attempts, sent_at, consumed_at
		  FROM otp_codes
		 WHERE signup_id = $1::uuid AND purpose = $2
		 -- The live code first: two codes issued inside the same clock tick
		 -- would otherwise be ordered by a random uuid, and the newest code
		 -- could lose to the one it just replaced.
		 ORDER BY (consumed_at IS NULL) DESC, sent_at DESC, id DESC
		 LIMIT 1`, signupID, string(purpose)).
		Scan(&codeID, &c.Hash, &c.ExpiresAt, &c.Attempts, &c.SentAt, &c.ConsumedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return c, "", ErrCodeUsed
	}
	if err != nil {
		return c, "", fmt.Errorf("load code: %w", err)
	}
	return c, codeID, nil
}

func (s *Service) countAttempt(ctx context.Context, tx pgx.Tx, codeID string) error {
	if _, err := tx.Exec(ctx, `UPDATE otp_codes SET attempts = attempts + 1 WHERE id = $1::uuid`, codeID); err != nil {
		return fmt.Errorf("count attempt: %w", err)
	}
	return nil
}

func (s *Service) consumeCode(ctx context.Context, tx pgx.Tx, codeID string, now time.Time) error {
	if _, err := tx.Exec(ctx, `UPDATE otp_codes SET consumed_at = $2 WHERE id = $1::uuid`, codeID, now); err != nil {
		return fmt.Errorf("consume code: %w", err)
	}
	return nil
}

func validEmail(addr string) bool {
	if addr == "" || len(addr) > 254 || strings.ContainsAny(addr, " \r\n") {
		return false
	}
	parsed, err := mail.ParseAddress(addr)
	return err == nil && parsed.Address == addr && strings.Count(addr, "@") == 1
}

func validCode(code string) bool {
	if len(code) != 6 {
		return false
	}
	for _, r := range code {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

func submitMessage(status string, holdTTL time.Duration) string {
	if status == StatusHeld {
		return fmt.Sprintf("We're holding a seat for you for %d minutes. Enter the code we emailed you to confirm it.", int(holdTTL.Minutes()))
	}
	return "This event is full. Enter the code we emailed you to take your place on the waitlist."
}

func verifyMessage(status string) string {
	if status == StatusConfirmed {
		return "You're confirmed. See you there."
	}
	return "You're on the waitlist. We'll email you as soon as a seat opens up."
}

// GetSignup is what the ticket screen polls: where this one place stands.
//
// Like the event page it releases expired holds first, so a waitlist number
// drops as soon as the person ahead lapses, without a background job. It takes
// an id that only the person who signed up was given, and still answers with
// no name and no address.
func (s *Service) GetSignup(ctx context.Context, signupID string) (*SignupView, error) {
	if !id.IsUUID(signupID) {
		return nil, ErrSignupNotFound
	}
	now := s.clock.Now()
	var view *SignupView

	err := s.withTx(ctx, func(ctx context.Context, tx pgx.Tx) ([]emailpkg.Message, error) {
		pre, err := loadSignup(ctx, tx, signupID)
		if err != nil {
			return nil, err
		}
		ev, err := lockEvent(ctx, tx, pre.eventID)
		if err != nil {
			return nil, err
		}
		messages, err := s.releaseAndPromote(ctx, tx, ev, now)
		if err != nil {
			return nil, err
		}
		row, err := loadSignup(ctx, tx, signupID)
		if err != nil {
			return nil, err
		}

		view = &SignupView{
			SignupID:  row.id,
			EventID:   row.eventID,
			Status:    row.status,
			ExpiresAt: row.expiresAt,
		}
		if row.status == StatusWaitlisted {
			pos, err := waitlistPosition(ctx, tx, signupID)
			if err != nil {
				return nil, err
			}
			view.WaitlistPosition = pos
		}
		return messages, nil
	})
	if err != nil {
		return nil, err
	}
	return view, nil
}

func boolToInt(b bool) int {
	if b {
		return 1
	}
	return 0
}
