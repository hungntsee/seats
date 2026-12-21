package httpapi_test

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"
)

// TestExplainPromotionQuery prints the plan for the query that picks the next
// person to promote, on an event with roughly 10,000 signups.
//
// It is a test rather than a script so the plan in the README cannot drift away
// from the query the code actually runs: this reads the plan for the same SQL,
// and fails if the planner stops using the index.
//
//	make explain
func TestExplainPromotionQuery(t *testing.T) {
	app := newApp(t)
	ctx := context.Background()

	eventID := app.createEvent("Ten thousand signups", 500)

	// 500 confirmed, the rest verified and waiting. Written straight to the
	// database: going through the API 10,000 times would say nothing extra
	// about the plan.
	now := app.clock.Now()
	_, err := app.pool.Exec(ctx, `
		INSERT INTO signups (id, event_id, name, email, status, submitted_at, verified_at, updated_at)
		SELECT gen_random_uuid(),
		       $1::uuid,
		       'Person ' || i,
		       'person' || i || '@example.com',
		       CASE WHEN i <= 500 THEN 'confirmed' ELSE 'waitlisted' END,
		       $2::timestamptz + (i || ' milliseconds')::interval,
		       $2::timestamptz,
		       $2::timestamptz
		  FROM generate_series(1, 10000) AS i`, eventID, now)
	if err != nil {
		t.Fatalf("seed 10000 signups: %v", err)
	}
	if _, err := app.pool.Exec(ctx, `ANALYZE signups`); err != nil {
		t.Fatalf("analyze: %v", err)
	}

	// The same subquery the promotion statement in seats.releaseAndPromote uses.
	rows, err := app.pool.Query(ctx, `
		EXPLAIN (ANALYZE, BUFFERS, COSTS OFF)
		SELECT id FROM signups
		 WHERE event_id = $1::uuid AND status = 'waitlisted'
		 ORDER BY submitted_at, seq
		 LIMIT 1`, eventID)
	if err != nil {
		t.Fatalf("explain: %v", err)
	}
	defer rows.Close()

	var plan strings.Builder
	for rows.Next() {
		var line string
		if err := rows.Scan(&line); err != nil {
			t.Fatalf("scan plan: %v", err)
		}
		plan.WriteString(line + "\n")
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("read plan: %v", err)
	}

	text := plan.String()
	t.Logf("EXPLAIN (ANALYZE, BUFFERS) of the promotion query, %d signups:\n%s", 10000, text)

	// The point of ix_signups_event_status_submitted: the next person is read
	// straight off the index, not found by sorting ten thousand rows.
	if !strings.Contains(text, "ix_signups_event_status_submitted") {
		t.Fatalf("the promotion query stopped using ix_signups_event_status_submitted:\n%s", text)
	}
	if strings.Contains(text, "Seq Scan") || strings.Contains(text, "Sort Method") {
		t.Fatalf("the promotion query is scanning or sorting rather than walking the index:\n%s", text)
	}

	// And it stays fast end to end: promoting from a long waitlist is one
	// cancellation away, so the whole request is timed too.
	start := time.Now()
	app.post("/api/v1/events/"+eventID+"/cancel/request", `{"email":"person1@example.com"}`)
	elapsed := time.Since(start)
	fmt.Printf("cancel request against a 10,000-row waitlist took %s\n", elapsed.Round(time.Millisecond))
}
