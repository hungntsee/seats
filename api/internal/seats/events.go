package seats

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/hungntsee/seats/api/internal/email"
	"github.com/hungntsee/seats/api/internal/id"
)

// CreateEventInput is the body of POST /api/v1/admin/events.
type CreateEventInput struct {
	Title    string    `json:"title"`
	StartsAt time.Time `json:"startsAt"`
	Capacity int       `json:"capacity"`
	// MinAge is optional: nil or absent means the event has no age limit.
	MinAge *int `json:"minAge"`
}

// allowedMinAges are the limits the organiser can pick. A free-text number
// would let one event ask for an age and the next one ask for a birth year;
// three fixed choices keep the attendee wording honest.
var allowedMinAges = []int{16, 18, 21}

// CreateEvent stores a new event. Only the organiser can call this: the route
// lives under /api/v1/admin and needs the admin token.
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
	if in.MinAge != nil && !slices.Contains(allowedMinAges, *in.MinAge) {
		fields["minAge"] = "An age limit must be 16, 18 or 21, or left out for no limit."
	}
	if len(fields) > 0 {
		return nil, ErrValidation(fields)
	}

	newID, err := id.New()
	if err != nil {
		return nil, err
	}
	ev := Event{ID: newID, Title: title, StartsAt: in.StartsAt.UTC(), Capacity: in.Capacity, MinAge: in.MinAge, CreatedAt: now}
	_, err = s.pool.Exec(ctx,
		`INSERT INTO events (id, title, starts_at, capacity, min_age, created_at) VALUES ($1::uuid, $2, $3, $4, $5, $6)`,
		ev.ID, ev.Title, ev.StartsAt, ev.Capacity, ev.MinAge, ev.CreatedAt)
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
			Event:       ev.event(),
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
