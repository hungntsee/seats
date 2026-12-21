package seats

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/hungntsee/seats/api/internal/email"
	"github.com/hungntsee/seats/api/internal/id"
)

// CreateEventInput is the body of POST /api/v1/events.
type CreateEventInput struct {
	Title    string    `json:"title"`
	StartsAt time.Time `json:"startsAt"`
	Capacity int       `json:"capacity"`
}

// CreateEvent stores a new event. There are no accounts, so anyone with the
// URL can create one; that is an assumption, written down in the README.
func (s *Service) CreateEvent(ctx context.Context, in CreateEventInput) (*Event, error) {
	now := s.clock.Now()
	fields := map[string]string{}

	title := strings.TrimSpace(in.Title)
	if title == "" || len([]rune(title)) > 200 {
		fields["title"] = "Give the event a title of 1 to 200 characters."
	}
	if in.Capacity < 1 || in.Capacity > 100_000 {
		fields["capacity"] = "Capacity must be between 1 and 100000."
	}
	if in.StartsAt.IsZero() {
		fields["startsAt"] = "Give a start time."
	} else if !in.StartsAt.After(now) {
		fields["startsAt"] = "The start time must be in the future."
	}
	if len(fields) > 0 {
		return nil, ErrValidation(fields)
	}

	newID, err := id.New()
	if err != nil {
		return nil, err
	}
	ev := Event{ID: newID, Title: title, StartsAt: in.StartsAt.UTC(), Capacity: in.Capacity, CreatedAt: now}
	_, err = s.pool.Exec(ctx,
		`INSERT INTO events (id, title, starts_at, capacity, created_at) VALUES ($1::uuid, $2, $3, $4, $5)`,
		ev.ID, ev.Title, ev.StartsAt, ev.Capacity, ev.CreatedAt)
	if err != nil {
		return nil, fmt.Errorf("insert event: %w", err)
	}
	return &ev, nil
}

// GetEvent reads one event with its seat counts and both lists.
//
// It is a read that also writes: it releases expired holds first, so the seat
// count a visitor sees is never stale. The cost is that a GET takes the event
// row lock; the benefit is that no background job is needed and the numbers are
// always honest.
func (s *Service) GetEvent(ctx context.Context, eventID string) (*EventView, error) {
	if !id.IsUUID(eventID) {
		return nil, ErrEventNotFound
	}
	now := s.clock.Now()
	var view *EventView

	err := s.withTx(ctx, func(ctx context.Context, tx pgx.Tx) ([]email.Message, error) {
		ev, err := lockEvent(ctx, tx, eventID)
		if err != nil {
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

		confirmedList, err := listPlaces(ctx, tx, ev.id, StatusConfirmed)
		if err != nil {
			return nil, err
		}
		waitlist, err := listPlaces(ctx, tx, ev.id, StatusWaitlisted)
		if err != nil {
			return nil, err
		}

		view = &EventView{
			Event:       Event{ID: ev.id, Title: ev.title, StartsAt: ev.startsAt, Capacity: ev.capacity, CreatedAt: ev.createdAt},
			SeatsLeft:   max(ev.capacity-confirmed-held, 0),
			SeatsTaken:  confirmed,
			SeatsOnHold: held,
			HasStarted:  !now.Before(ev.startsAt),
			Confirmed:   confirmedList,
			Waitlist:    waitlist,
		}
		return messages, nil
	})
	if err != nil {
		return nil, err
	}
	return view, nil
}

// listPlaces counts the signups in a status and numbers them in the order
// they signed up. It selects no name and no address: the event page shows how
// many places are taken and how long the queue is, never who is in it.
func listPlaces(ctx context.Context, tx pgx.Tx, eventID, status string) ([]Place, error) {
	rows, err := tx.Query(ctx, `
		SELECT row_number() OVER (ORDER BY submitted_at, seq) FROM signups
		 WHERE event_id = $1::uuid AND status = $2
		 ORDER BY submitted_at, seq`, eventID, status)
	if err != nil {
		return nil, fmt.Errorf("list %s: %w", status, err)
	}
	defer rows.Close()

	out := []Place{}
	for rows.Next() {
		var p Place
		if err := rows.Scan(&p.Position); err != nil {
			return nil, fmt.Errorf("scan %s: %w", status, err)
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

// loadSignup reads one signup row by id.
func loadSignup(ctx context.Context, tx pgx.Tx, signupID string) (signupRow, error) {
	var r signupRow
	err := tx.QueryRow(ctx, `
		SELECT id::text, event_id::text, name, email, status, expires_at
		  FROM signups WHERE id = $1::uuid`, signupID).
		Scan(&r.id, &r.eventID, &r.name, &r.email, &r.status, &r.expiresAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return r, ErrSignupNotFound
	}
	if err != nil {
		return r, fmt.Errorf("load signup: %w", err)
	}
	return r, nil
}

// activeSignupByEmail finds the one live signup for an email, if any.
func activeSignupByEmail(ctx context.Context, tx pgx.Tx, eventID, addr string) (signupRow, bool, error) {
	var r signupRow
	err := tx.QueryRow(ctx, `
		SELECT id::text, event_id::text, name, email, status, expires_at
		  FROM signups
		 WHERE event_id = $1::uuid AND lower(email) = $2
		   AND status IN ('held', 'queued', 'confirmed', 'waitlisted')`, eventID, addr).
		Scan(&r.id, &r.eventID, &r.name, &r.email, &r.status, &r.expiresAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return r, false, nil
	}
	if err != nil {
		return r, false, fmt.Errorf("find signup by email: %w", err)
	}
	return r, true, nil
}
