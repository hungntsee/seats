// Package seats holds every rule about who gets a seat.
//
// The whole correctness story is in one place: every change to an event's
// seats runs in a transaction that starts by locking that event's row, so two
// people clicking for the last seat are serialised by PostgreSQL rather than
// by hope.
package seats

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/hungntsee/seats/api/internal/clock"
	"github.com/hungntsee/seats/api/internal/email"
	"github.com/hungntsee/seats/api/internal/otp"
)

// Status values a signup can hold. See 0001_init.sql for what each one means.
const (
	StatusHeld       = "held"
	StatusQueued     = "queued"
	StatusConfirmed  = "confirmed"
	StatusWaitlisted = "waitlisted"
	StatusExpired    = "expired"
	StatusCancelled  = "cancelled"
)

// Service is the only thing that writes to events and signups.
type Service struct {
	pool    *pgxpool.Pool
	otp     *otp.Service
	mail    email.Sender
	clock   clock.Clock
	holdTTL time.Duration
	// demoCodes puts the code in the response as well as the mail. Off unless
	// the local demo turns it on; see config.DemoShowCodes.
	demoCodes bool
	log       *slog.Logger
}

func NewService(pool *pgxpool.Pool, o *otp.Service, sender email.Sender, c clock.Clock, holdTTL time.Duration, demoCodes bool, log *slog.Logger) *Service {
	return &Service{pool: pool, otp: o, mail: sender, clock: c, holdTTL: holdTTL, demoCodes: demoCodes, log: log}
}

// demoCode returns the code when the demo switch is on, and the empty string
// otherwise. Every endpoint that issues a code goes through this, so the field
// cannot appear by accident in a normal deployment.
func (s *Service) demoCode(code string) string {
	if s.demoCodes {
		return code
	}
	return ""
}

// Event is an event as stored.
type Event struct {
	ID       string    `json:"id"`
	Title    string    `json:"title"`
	StartsAt time.Time `json:"startsAt"`
	Capacity int       `json:"capacity"`
	// MinAge is the lowest age allowed, or nil for no limit. The attendee page
	// needs it to decide whether to ask for an age at all, so it is public;
	// the ages people enter are not.
	MinAge    *int      `json:"minAge"`
	CreatedAt time.Time `json:"createdAt"`
}

// Place is one seat or one spot in the queue, as the event page shows it.
//
// It carries a position and nothing else. Who holds a place is between that
// person and the organiser: a page anyone with the link can open should not
// name them, and what is not sent cannot leak, so the name never leaves the
// database.
type Place struct {
	Position int `json:"position"`
}

// EventView is what GET /events/{id} returns.
type EventView struct {
	Event
	SeatsLeft   int     `json:"seatsLeft"`
	SeatsTaken  int     `json:"seatsTaken"`
	SeatsOnHold int     `json:"seatsOnHold"`
	HasStarted  bool    `json:"hasStarted"`
	Confirmed   []Place `json:"confirmed"`
	Waitlist    []Place `json:"waitlist"`
}

// SubmitResult is what POST /events/{id}/signups returns.
type SubmitResult struct {
	SignupID  string `json:"signupId"`
	Status    string `json:"status"`
	SeatsLeft int    `json:"seatsLeft"`
	// DemoCode is set only when DEMO_SHOW_CODES is on.
	DemoCode string `json:"demoCode,omitempty"`
	// ExpiresAt is when an unverified place lapses: the held seat goes back, or
	// the queue entry is dropped.
	ExpiresAt        *time.Time `json:"expiresAt,omitempty"`
	WaitlistPosition *int       `json:"waitlistPosition,omitempty"`
	Message          string     `json:"message"`
}

// VerifyResult is what POST /signups/{id}/verify returns.
type VerifyResult struct {
	SignupID         string `json:"signupId"`
	Status           string `json:"status"`
	SeatsLeft        int    `json:"seatsLeft"`
	WaitlistPosition *int   `json:"waitlistPosition,omitempty"`
	Message          string `json:"message"`
}

// ResendResult is what POST /signups/{id}/resend returns.
type ResendResult struct {
	Message  string `json:"message"`
	DemoCode string `json:"demoCode,omitempty"`
}

// CancelRequestResult is what POST /events/{id}/cancel/request returns.
type CancelRequestResult struct {
	Message  string `json:"message"`
	DemoCode string `json:"demoCode,omitempty"`
}

// CancelResult is what POST /events/{id}/cancel/verify returns.
//
// FreedSeat says whether the cancelled place was a seat. Giving up a waitlist
// place frees nothing, and the screen at the end should not claim it did.
type CancelResult struct {
	Status        string `json:"status"`
	SeatsLeft     int    `json:"seatsLeft"`
	FreedSeat     bool   `json:"freedSeat"`
	PromotedCount int    `json:"promotedCount"`
	Message       string `json:"message"`
}

type eventRow struct {
	id        string
	title     string
	startsAt  time.Time
	capacity  int
	minAge    *int
	createdAt time.Time
}

// event turns the locked row into the shape the API returns.
func (e eventRow) event() Event {
	return Event{ID: e.id, Title: e.title, StartsAt: e.startsAt, Capacity: e.capacity, MinAge: e.minAge, CreatedAt: e.createdAt}
}

type signupRow struct {
	id        string
	eventID   string
	name      string
	email     string
	status    string
	expiresAt *time.Time
}

// SignupView is what GET /api/v1/signups/{id} returns: enough for the ticket
// screen to show where you stand, and nothing about anybody else. It carries
// no name and no address, so holding the id tells you only what you already
// typed.
type SignupView struct {
	SignupID         string     `json:"signupId"`
	EventID          string     `json:"eventId"`
	Status           string     `json:"status"`
	WaitlistPosition *int       `json:"waitlistPosition,omitempty"`
	ExpiresAt        *time.Time `json:"expiresAt,omitempty"`
}

// withTx runs fn in one transaction and sends the mails fn produced only after
// the commit succeeds. A mail server that is down can then never undo a seat,
// and a rolled-back transaction never sends a code for a seat nobody holds.
func (s *Service) withTx(ctx context.Context, fn func(ctx context.Context, tx pgx.Tx) ([]email.Message, error)) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin: %w", err)
	}
	committed := false
	defer func() {
		if !committed {
			_ = tx.Rollback(ctx)
		}
	}()

	messages, err := fn(ctx, tx)
	if err != nil {
		var domainErr *Error
		if !errors.As(err, &domainErr) || !domainErr.Commit {
			return err
		}
		// This failure changed state deliberately; keep it.
		if cerr := tx.Commit(ctx); cerr != nil {
			return fmt.Errorf("commit after %s: %w", domainErr.Code, cerr)
		}
		committed = true
		s.send(ctx, messages)
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit: %w", err)
	}
	committed = true
	s.send(ctx, messages)
	return nil
}

// send delivers mail after the commit. A failure is logged, never returned:
// the seat is already granted and the user can ask for another code.
func (s *Service) send(ctx context.Context, messages []email.Message) {
	for _, m := range messages {
		if err := s.mail.Send(ctx, m); err != nil {
			s.log.Error("sending mail failed", "to", m.To, "error", err)
		}
	}
}

// lockEvent takes the row lock that serialises every seat change for one
// event. Other events are untouched, so load on one popular event does not
// block the rest.
func lockEvent(ctx context.Context, tx pgx.Tx, eventID string) (eventRow, error) {
	var ev eventRow
	err := tx.QueryRow(ctx,
		`SELECT id::text, title, starts_at, capacity, min_age, created_at FROM events WHERE id = $1::uuid FOR UPDATE`,
		eventID).Scan(&ev.id, &ev.title, &ev.startsAt, &ev.capacity, &ev.minAge, &ev.createdAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return ev, ErrEventNotFound
	}
	if err != nil {
		return ev, fmt.Errorf("lock event: %w", err)
	}
	return ev, nil
}

// seatsTaken counts the seats that are not available: confirmed seats plus
// seats held by someone who has not entered their code yet. Forgetting the
// held rows here is what would let an event oversell.
func seatsTaken(ctx context.Context, tx pgx.Tx, eventID string) (int, int, error) {
	var confirmed, held int
	err := tx.QueryRow(ctx, `
		SELECT count(*) FILTER (WHERE status = 'confirmed'),
		       count(*) FILTER (WHERE status = 'held')
		FROM signups WHERE event_id = $1::uuid`, eventID).Scan(&confirmed, &held)
	if err != nil {
		return 0, 0, fmt.Errorf("count seats: %w", err)
	}
	return confirmed, held, nil
}

// releaseAndPromote is run at the start of every read and every write for an
// event, which is why seat counts are always current without a background job.
//
//  1. holds and queue entries past their 10 minutes become expired;
//  2. any seat that is now free goes to the earliest verified person on the
//     waitlist, repeatedly, until the seats or the waitlist run out.
//
// It returns the promotion mails for the caller to send after the commit.
func (s *Service) releaseAndPromote(ctx context.Context, tx pgx.Tx, ev eventRow, now time.Time) ([]email.Message, error) {
	if _, err := tx.Exec(ctx, `
		UPDATE signups
		   SET status = 'expired', expires_at = NULL, updated_at = $2
		 WHERE event_id = $1::uuid
		   AND status IN ('held', 'queued')
		   AND expires_at <= $2`, ev.id, now); err != nil {
		return nil, fmt.Errorf("release expired holds: %w", err)
	}

	confirmed, held, err := seatsTaken(ctx, tx, ev.id)
	if err != nil {
		return nil, err
	}

	var messages []email.Message
	for taken := confirmed + held; taken < ev.capacity; taken++ {
		var name, addr string
		// The promotion query: pick the earliest verified person waiting, by
		// submit time. Served by ix_signups_event_status_submitted.
		err := tx.QueryRow(ctx, `
			UPDATE signups
			   SET status = 'confirmed', updated_at = $2
			 WHERE id = (SELECT id FROM signups
			              WHERE event_id = $1::uuid AND status = 'waitlisted'
			              ORDER BY submitted_at, seq
			              LIMIT 1)
			RETURNING name, email`, ev.id, now).Scan(&name, &addr)
		if errors.Is(err, pgx.ErrNoRows) {
			break // nobody verified is waiting
		}
		if err != nil {
			return nil, fmt.Errorf("promote from waitlist: %w", err)
		}
		messages = append(messages, promotionMail(ev, name, addr))
	}
	return messages, nil
}

// waitlistPosition is computed when read rather than stored, so cancellations
// never have to renumber anyone.
func waitlistPosition(ctx context.Context, tx pgx.Tx, signupID string) (*int, error) {
	var pos int
	err := tx.QueryRow(ctx, `
		SELECT position FROM (
			SELECT id, row_number() OVER (ORDER BY submitted_at, seq) AS position
			  FROM signups
			 WHERE event_id = (SELECT event_id FROM signups WHERE id = $1::uuid)
			   AND status = 'waitlisted'
		) ranked WHERE id = $1::uuid`, signupID).Scan(&pos)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("waitlist position: %w", err)
	}
	return &pos, nil
}

// isUniqueViolation reports a clash with ux_active_email: the same email
// already holds a live place for this event.
func isUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505"
}

func normalizeEmail(v string) string { return strings.ToLower(strings.TrimSpace(v)) }
