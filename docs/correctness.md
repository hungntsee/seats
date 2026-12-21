# Correctness: the last seat, and the query behind it

Every change to an event's seats runs in one transaction that starts by locking
that event's row:

```sql
SELECT capacity, starts_at, min_age FROM events WHERE id = $1 FOR UPDATE;

-- 1. anything past its 10 minutes goes back
UPDATE signups SET status = 'expired', expires_at = NULL
 WHERE event_id = $1 AND status IN ('held','queued') AND expires_at <= $2;

-- 2. fill free seats from the verified waitlist, earliest first,
--    while confirmed + held < capacity
UPDATE signups SET status = 'confirmed'
 WHERE id = (SELECT id FROM signups
              WHERE event_id = $1 AND status = 'waitlisted'
              ORDER BY submitted_at, seq LIMIT 1)
RETURNING name, email;   -- emailed after COMMIT

-- 3. then hold a seat or join the queue, counting confirmed + held
```

Two people clicking for the last seat are serialised by PostgreSQL: the second
transaction waits for the first to commit, sees the seat is taken, and joins the
queue. On top of that, `ux_active_email` is a partial unique index, so even two
requests from the same address in the same millisecond cannot both get a place;
the loser gets a 409.

Counting `confirmed + held` rather than `confirmed` is the detail that stops an
event overselling, and `TestTwentyPeopleRaceForFiveSeats` is there to keep it
that way.

## Query plan

The query that matters is the one that picks the next person to promote: it
runs on every cancellation, every expiry and every page view. On a scratch
database with 10,000 signups on one event:

```
Limit (actual time=0.015..0.015 rows=1 loops=1)
  Buffers: shared hit=4
  ->  Index Scan using ix_signups_event_status_submitted on signups
        (actual time=0.014..0.014 rows=1 loops=1)
        Index Cond: ((event_id = '...'::uuid) AND (status = 'waitlisted'::text))
        Buffers: shared hit=4
Planning Time: 0.220 ms
Execution Time: 0.027 ms
```

An index scan reading four pages, no sort: `(event_id, status, submitted_at,
seq)` gives the planner the filter and the order together, so the next person
is read straight off the index rather than found by sorting ten thousand rows.

That plan is a test, not a paste. `make explain` runs
`TestExplainPromotionQuery`, which runs `EXPLAIN ANALYZE` on the same SQL the
code runs and fails if the planner ever falls back to a sequential scan or a
sort.

