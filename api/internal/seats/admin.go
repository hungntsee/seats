package seats

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/hungntsee/seats/api/internal/email"
	"github.com/hungntsee/seats/api/internal/id"
)

// Everything in this file is behind the admin token. It is the only place that
// returns names, addresses and ages: the attendee list the brief asks for is
// the organiser's view of the event, not the public page's.

// AdminEventSummary is one row of the organiser's event list.
type AdminEventSummary struct {
	Event
	Confirmed  int  `json:"confirmed"`
	Held       int  `json:"held"`
	Waitlisted int  `json:"waitlisted"`
	HasStarted bool `json:"hasStarted"`
}

// Attendee is one person as the organiser sees them.
type Attendee struct {
	SignupID    string    `json:"signupId"`
	Position    int       `json:"position"`
	Name        string    `json:"name"`
	Email       string    `json:"email"`
	Age         *int      `json:"age,omitempty"`
	Status      string    `json:"status"`
	SubmittedAt time.Time `json:"submittedAt"`
}

// AdminEventView is the organiser's view of one event: the same counts the
// public page shows, plus who is actually in each list.
type AdminEventView struct {
	Event
	SeatsLeft   int        `json:"seatsLeft"`
	SeatsTaken  int        `json:"seatsTaken"`
	SeatsOnHold int        `json:"seatsOnHold"`
	HasStarted  bool       `json:"hasStarted"`
	Confirmed   []Attendee `json:"confirmed"`
	Held        []Attendee `json:"held"`
	Waitlist    []Attendee `json:"waitlist"`
}

// RemoveResult is what DELETE /api/v1/admin/signups/{id} returns.
type RemoveResult struct {
	SignupID      string `json:"signupId"`
	Status        string `json:"status"`
	SeatsLeft     int    `json:"seatsLeft"`
	PromotedCount int    `json:"promotedCount"`
	Message       string `json:"message"`
}

// ListEvents returns every event, newest first, with its live counts.
//
// It locks each event and runs the same release-and-promote the attendee pages
// run, so the organiser's list never shows a seat as taken by a hold that
// lapsed ten minutes ago. That is a lock per event on one screen; with an
// organiser's handful of events it costs nothing, and the alternative is a
// list that quietly disagrees with the event page it links to.
func (s *Service) ListEvents(ctx context.Context) ([]AdminEventSummary, error) {
	now := s.clock.Now()
	var out []AdminEventSummary

	err := s.withTx(ctx, func(ctx context.Context, tx pgx.Tx) ([]email.Message, error) {
		ids, err := eventIDsNewestFirst(ctx, tx)
		if err != nil {
			return nil, err
		}
		out = make([]AdminEventSummary, 0, len(ids))
		var messages []email.Message
		for _, eventID := range ids {
			ev, err := lockEvent(ctx, tx, eventID)
			if err != nil {
				return nil, err
			}
			promoted, err := s.releaseAndPromote(ctx, tx, ev, now)
			if err != nil {
				return nil, err
			}
			messages = append(messages, promoted...)

			counts, err := statusCounts(ctx, tx, ev.id)
			if err != nil {
				return nil, err
			}
			out = append(out, AdminEventSummary{
				Event:      ev.event(),
				Confirmed:  counts[StatusConfirmed],
				Held:       counts[StatusHeld],
				Waitlisted: counts[StatusWaitlisted],
				HasStarted: !now.Before(ev.startsAt),
			})
		}
		return messages, nil
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

// GetEventAdmin is the public event view plus the three lists of people.
func (s *Service) GetEventAdmin(ctx context.Context, eventID string) (*AdminEventView, error) {
	if !id.IsUUID(eventID) {
		return nil, ErrEventNotFound
	}
	now := s.clock.Now()
	var view *AdminEventView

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

		lists := map[string][]Attendee{}
		for _, status := range []string{StatusConfirmed, StatusHeld, StatusWaitlisted} {
			people, err := listAttendees(ctx, tx, ev.id, status)
			if err != nil {
				return nil, err
			}
			lists[status] = people
		}

		view = &AdminEventView{
			Event:       ev.event(),
			SeatsLeft:   max(ev.capacity-confirmed-held, 0),
			SeatsTaken:  confirmed,
			SeatsOnHold: held,
			HasStarted:  !now.Before(ev.startsAt),
			Confirmed:   lists[StatusConfirmed],
			Held:        lists[StatusHeld],
			Waitlist:    lists[StatusWaitlisted],
		}
		return messages, nil
	})
	if err != nil {
		return nil, err
	}
	return view, nil
}

// RemoveSignup is the organiser taking someone off the list.
//
// It is the cancel path without the code: the organiser does not have the
// attendee's mailbox, and asking them for a code the attendee received would
// be theatre. The seat is freed, the first verified person waiting is
// promoted, and both of them are emailed.
func (s *Service) RemoveSignup(ctx context.Context, signupID string) (*RemoveResult, error) {
	if !id.IsUUID(signupID) {
		return nil, ErrSignupNotFound
	}
	now := s.clock.Now()
	var result *RemoveResult

	err := s.withTx(ctx, func(ctx context.Context, tx pgx.Tx) ([]email.Message, error) {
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
		switch row.status {
		case StatusExpired, StatusCancelled:
			// Already gone; nothing to free and nobody to tell.
			return messages, ErrAlreadyRemoved
		}

		if _, err := tx.Exec(ctx, `
			UPDATE signups SET status = 'cancelled', expires_at = NULL, updated_at = $2
			 WHERE id = $1::uuid`, signupID, now); err != nil {
			return nil, fmt.Errorf("remove signup: %w", err)
		}
		messages = append(messages, removalMail(ev, row.name, row.email))

		// Removing a confirmed seat frees one, so the promotion runs again.
		// Removing someone from the waitlist frees nothing.
		promoted, err := s.releaseAndPromote(ctx, tx, ev, now)
		if err != nil {
			return nil, err
		}
		confirmed, held, err := seatsTaken(ctx, tx, ev.id)
		if err != nil {
			return nil, err
		}
		result = &RemoveResult{
			SignupID:      signupID,
			Status:        StatusCancelled,
			SeatsLeft:     max(ev.capacity-confirmed-held, 0),
			PromotedCount: len(promoted),
			Message:       removeMessage(len(promoted)),
		}
		return append(messages, promoted...), nil
	})
	if err != nil {
		return nil, err
	}
	return result, nil
}

func removeMessage(promoted int) string {
	if promoted == 0 {
		return "Removed. The seat is free again."
	}
	if promoted == 1 {
		return "Removed. The first person on the waitlist has the seat and has been emailed."
	}
	return fmt.Sprintf("Removed. %d people were promoted from the waitlist and emailed.", promoted)
}

// eventIDsNewestFirst orders by created_at, with the id as a tie-break so two
// events created in the same tick keep a stable order between requests.
func eventIDsNewestFirst(ctx context.Context, tx pgx.Tx) ([]string, error) {
	rows, err := tx.Query(ctx, `SELECT id::text FROM events ORDER BY created_at DESC, id DESC`)
	if err != nil {
		return nil, fmt.Errorf("list events: %w", err)
	}
	defer rows.Close()
	var ids []string
	for rows.Next() {
		var eventID string
		if err := rows.Scan(&eventID); err != nil {
			return nil, fmt.Errorf("scan event id: %w", err)
		}
		ids = append(ids, eventID)
	}
	return ids, rows.Err()
}

// statusCounts counts the signups of an event by status in one query.
func statusCounts(ctx context.Context, tx pgx.Tx, eventID string) (map[string]int, error) {
	rows, err := tx.Query(ctx,
		`SELECT status, count(*) FROM signups WHERE event_id = $1::uuid GROUP BY status`, eventID)
	if err != nil {
		return nil, fmt.Errorf("count statuses: %w", err)
	}
	defer rows.Close()
	out := map[string]int{}
	for rows.Next() {
		var status string
		var n int
		if err := rows.Scan(&status, &n); err != nil {
			return nil, fmt.Errorf("scan status count: %w", err)
		}
		out[status] = n
	}
	return out, rows.Err()
}

// listAttendees reads one list of people in signup order, numbered from 1 so
// the organiser can read a waitlist position straight off the screen.
func listAttendees(ctx context.Context, tx pgx.Tx, eventID, status string) ([]Attendee, error) {
	rows, err := tx.Query(ctx, `
		SELECT id::text, row_number() OVER (ORDER BY submitted_at, seq),
		       name, email, age, status, submitted_at
		  FROM signups
		 WHERE event_id = $1::uuid AND status = $2
		 ORDER BY submitted_at, seq`, eventID, status)
	if err != nil {
		return nil, fmt.Errorf("list %s: %w", status, err)
	}
	defer rows.Close()

	out := []Attendee{}
	for rows.Next() {
		var a Attendee
		if err := rows.Scan(&a.SignupID, &a.Position, &a.Name, &a.Email, &a.Age, &a.Status, &a.SubmittedAt); err != nil {
			return nil, fmt.Errorf("scan %s: %w", status, err)
		}
		out = append(out, a)
	}
	return out, rows.Err()
}
