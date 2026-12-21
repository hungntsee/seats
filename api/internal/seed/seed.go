// Package seed puts two ready-to-try events in an empty database.
//
// A reviewer opening the app should see both interesting cases immediately:
// an event that is already full, with people waiting, so cancelling shows the
// promotion straight away; and an event with free seats, so the hold-and-
// confirm flow can be walked without emptying the first one.
package seed

import (
	"context"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/hungntsee/seats/api/internal/id"
)

// The ids are fixed so the web app can link to the samples and so re-seeding
// is a no-op rather than a second copy.
const (
	// DemoEventID is full: three seats, three confirmed, two waiting.
	DemoEventID = "11111111-1111-4111-8111-111111111111"
	// OpenEventID has seats free.
	OpenEventID = "22222222-2222-4222-8222-222222222222"
)

type person struct {
	name   string
	email  string
	status string
	age    *int
}

// Run inserts the demo events, each one only if it is not already there.
func Run(ctx context.Context, pool *pgxpool.Pool, now time.Time, log *slog.Logger) error {
	eighteen := 18
	full := event{
		id:       DemoEventID,
		title:    "Moviq Connect: product demo night",
		startsAt: at(now.Add(14*24*time.Hour), 7, 0),
		capacity: 3,
		minAge:   &eighteen,
		people: []person{
			{"An Nguyen", "an@example.com", "confirmed", age(31)},
			{"Binh Tran", "binh@example.com", "confirmed", age(27)},
			{"Chi Le", "chi@example.com", "confirmed", age(24)},
			{"Mai Pham", "mai@example.com", "waitlisted", age(35)},
			{"Duc Vo", "duc@example.com", "waitlisted", age(22)},
		},
	}
	// Roomy on purpose: a capacity over twenty is the case the event page draws
	// as a progress bar rather than one box per seat.
	open := event{
		id:       OpenEventID,
		title:    "Go meetup: concurrency in practice",
		startsAt: at(now.Add(24*24*time.Hour), 11, 30),
		capacity: 40,
		people:   filler(24),
	}

	for _, ev := range []event{full, open} {
		inserted, err := insert(ctx, pool, ev, now)
		if err != nil {
			return err
		}
		if inserted {
			log.Info("demo event seeded", "eventId", ev.id, "capacity", ev.capacity, "signups", len(ev.people))
		}
	}
	return nil
}

type event struct {
	id       string
	title    string
	startsAt time.Time
	capacity int
	minAge   *int
	people   []person
}

func insert(ctx context.Context, pool *pgxpool.Pool, ev event, now time.Time) (bool, error) {
	var exists bool
	if err := pool.QueryRow(ctx,
		`SELECT exists(SELECT 1 FROM events WHERE id = $1::uuid)`, ev.id).Scan(&exists); err != nil {
		return false, fmt.Errorf("check demo event: %w", err)
	}
	if exists {
		return false, nil
	}

	tx, err := pool.Begin(ctx)
	if err != nil {
		return false, fmt.Errorf("begin seed: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	if _, err := tx.Exec(ctx, `
		INSERT INTO events (id, title, starts_at, capacity, min_age, created_at)
		VALUES ($1::uuid, $2, $3, $4, $5, $6)`,
		ev.id, ev.title, ev.startsAt, ev.capacity, ev.minAge, now); err != nil {
		return false, fmt.Errorf("insert demo event: %w", err)
	}

	for i, p := range ev.people {
		submitted := now.Add(-time.Duration(len(ev.people)-i) * time.Minute)
		stored := p.age
		if ev.minAge == nil {
			stored = nil // an event with no limit never asked
		}
		if _, err := tx.Exec(ctx, `
			INSERT INTO signups (id, event_id, name, email, age, status, submitted_at, verified_at, updated_at)
			VALUES ($1::uuid, $2::uuid, $3, $4, $5, $6, $7, $7, $7)`,
			id.MustNew(), ev.id, p.name, p.email, stored, p.status, submitted); err != nil {
			return false, fmt.Errorf("insert demo signup %s: %w", p.email, err)
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return false, fmt.Errorf("commit seed: %w", err)
	}
	return true, nil
}

func age(n int) *int { return &n }

// at puts a sample event at a readable hour on its day rather than at whatever
// minute the database happened to be created. The hours are UTC, chosen so
// that the samples read as an afternoon and an evening across the zones this
// is likely to be opened in: 07:00 and 11:30 UTC are 14:00 and 18:30 in
// Ho Chi Minh City, and 08:00 and 12:30 in central Europe.
func at(day time.Time, hour, minute int) time.Time {
	d := day.UTC()
	return time.Date(d.Year(), d.Month(), d.Day(), hour, minute, 0, 0, time.UTC)
}

// firstNames and lastNames build the filler attendees for the roomy event. They
// are obviously made up, and their addresses are all @example.com, which is the
// domain reserved for exactly this.
var (
	firstNames = []string{"An", "Binh", "Chi", "Dung", "Giang", "Ha", "Hieu", "Khanh", "Lan", "Minh", "Nam", "Oanh"}
	lastNames  = []string{"Nguyen", "Tran", "Le", "Pham", "Hoang", "Vu"}
)

func filler(n int) []person {
	people := make([]person, 0, n)
	for i := range n {
		first := firstNames[i%len(firstNames)]
		last := lastNames[(i/len(firstNames))%len(lastNames)]
		people = append(people, person{
			name:   first + " " + last,
			email:  fmt.Sprintf("%s.%s%d@example.com", strings.ToLower(first), strings.ToLower(last), i+1),
			status: "confirmed",
		})
	}
	return people
}
