// Package seed puts one ready-to-try event in an empty database.
//
// A reviewer opening the app should see the interesting case immediately: an
// event that is already full, with people on the waitlist, so cancelling shows
// the promotion straight away.
package seed

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/hungntsee/seats/api/internal/id"
)

// DemoEventID is fixed so the web app can link to the sample event and so
// re-seeding is a no-op.
const DemoEventID = "11111111-1111-4111-8111-111111111111"

type person struct {
	name   string
	email  string
	status string
}

// Run inserts the demo event unless it is already there.
func Run(ctx context.Context, pool *pgxpool.Pool, now time.Time, log *slog.Logger) error {
	var exists bool
	if err := pool.QueryRow(ctx,
		`SELECT exists(SELECT 1 FROM events WHERE id = $1::uuid)`, DemoEventID).Scan(&exists); err != nil {
		return fmt.Errorf("check demo event: %w", err)
	}
	if exists {
		return nil
	}

	tx, err := pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin seed: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	startsAt := now.Add(14 * 24 * time.Hour).Truncate(time.Hour)
	if _, err := tx.Exec(ctx, `
		INSERT INTO events (id, title, starts_at, capacity, created_at)
		VALUES ($1::uuid, $2, $3, $4, $5)`,
		DemoEventID, "Moviq Connect: product demo night", startsAt, 3, now); err != nil {
		return fmt.Errorf("insert demo event: %w", err)
	}

	// Three confirmed seats fill the event, and two verified people wait. Cancel
	// one seat and Mai is promoted immediately.
	people := []person{
		{"An Nguyen", "an@example.com", "confirmed"},
		{"Binh Tran", "binh@example.com", "confirmed"},
		{"Chi Le", "chi@example.com", "confirmed"},
		{"Mai Pham", "mai@example.com", "waitlisted"},
		{"Duc Vo", "duc@example.com", "waitlisted"},
	}
	for i, p := range people {
		submitted := now.Add(-time.Duration(len(people)-i) * time.Minute)
		if _, err := tx.Exec(ctx, `
			INSERT INTO signups (id, event_id, name, email, status, submitted_at, verified_at, updated_at)
			VALUES ($1::uuid, $2::uuid, $3, $4, $5, $6, $6, $6)`,
			id.MustNew(), DemoEventID, p.name, p.email, p.status, submitted); err != nil {
			return fmt.Errorf("insert demo signup %s: %w", p.email, err)
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit seed: %w", err)
	}
	log.Info("demo event seeded", "eventId", DemoEventID, "capacity", 3, "waitlist", 2)
	return nil
}
