# Seats

An event signup app with limited seats: organisers create an event, attendees
sign up with an email they have to verify, the waitlist takes over when the
event is full, and cancelling hands the seat to the next person automatically.

Built as the Moviq Connect fullstack assessment.

## Run it

You need Docker, and nothing else.

```bash
docker compose up
```

That brings up four containers: PostgreSQL, the API, the web app, and Mailpit,
which catches every email the app sends so you can read the codes. No account,
no API key, no `.env` to write first.

- Web: <http://localhost:3000>. The home page links to a seeded event that is
  already full with two people waiting, so the waitlist and the promotion are
  there to try immediately.
- API health: <http://localhost:8080/api/v1/health>
- **The emails, with the codes: <http://localhost:8025>** (Mailpit). Nothing
  leaves your machine; every code the app sends lands here.

The values in `docker-compose.yml` are local-only and deliberately in the file,
so a reviewer needs nothing before `docker compose up`. `.env.example`
documents every setting the API reads, for running it outside compose.

To start over from an empty database: `docker compose down -v && docker compose up`,
or `make fresh`.

### Try the interesting part in a minute

1. Open the sample event: three seats, all taken, two people waiting.
2. Sign up with any address. The event is full, so you join the queue.
3. Read your code at <http://localhost:8025> and enter it: you are now on the
   waitlist, and you can see your place.
4. Cancel one of the confirmed seats: enter `an@example.com`, read the
   cancellation code in Mailpit, enter it.
5. The first person on the waitlist is confirmed instantly and gets an email.

## Run the tests

```bash
make test        # unit and integration; brings up PostgreSQL with compose
make test-unit   # the code rules only, no database needed
```

Or point them at any PostgreSQL you like:

```bash
cd api && TEST_DATABASE_URL='postgres://...' go test ./... -count=1
```

## How it works

1. **Sign up.** If a seat is free it is held for you for 10 minutes; if the
   event is full you join the queue. Either way a 6-digit code is emailed.
2. **Enter the code.** A held seat becomes confirmed. A queue entry becomes
   confirmed if a seat has come free in the meantime, and otherwise joins the
   waitlist.
3. **Cancel.** Enter your email on the event page, get a new code, enter it.
   If that frees a seat, the first verified person on the waitlist takes it and
   is emailed.

A signup is in exactly one of six states:

| Status | When | Holds a seat? | Can be promoted? |
| --- | --- | --- | --- |
| `held` | signed up while a seat was free, code not entered yet | yes, for 10 minutes | not needed |
| `queued` | signed up while full, code not entered yet | no | no |
| `confirmed` | entered the code, or was promoted | yes | — |
| `waitlisted` | entered the code while still full | no | yes, by signup time |
| `expired` | 10 minutes passed, or five wrong codes | no | no |
| `cancelled` | gave the place up with a code | no | no |

## Assumptions

The brief leaves some things open. These are the calls I made.

- **No accounts.** Anyone can create an event, and anyone with the link can see
  it and sign up.
- **An email is verified with a 6-digit code.** Emails contain codes only,
  never links, so nobody is asked to click something that arrived by mail.
- **Signing up reserves your place.** Whoever clicks first gets the seat held
  for 10 minutes. If they never enter the code, the seat goes back.
- **Waitlist order is by the moment you clicked**, but you only count as
  waitlisted, and can only be promoted, once you have entered your code. So
  somebody who clicked earlier but verifies later can still slot in ahead of
  you, for at most 10 minutes.
- **Asking for a new code does not extend the hold**, and the wrong-try count
  carries over. Five wrong codes release the place.
- **Knowing an address is not enough to cancel.** Cancelling needs a code sent
  to that address.
- **Asking for a cancellation code always gives the same answer**, so the
  endpoint cannot be used to ask whether somebody signed up.
- **One live signup per email per event**, case-insensitive. Cancel and you can
  sign up again, at the back of the line.
- **The event page names nobody.** Anyone with the link can open it, so it
  shows how many places are taken and how long the queue is, not who is in it.
  The API sends no name and no address with the event, so there is nothing to
  read out of the response either.
- **Capacity is at least 1 and fixed after creation.** Events cannot start in
  the past, and signing up and cancelling close when the event starts.
- **Times are stored in UTC** and shown in the browser's timezone.

## The four required features, and the one I added

The brief asks for four things, and all four are here: create an event with a
name, date and capacity; an event page with the seats left, the confirmed list
and the waitlist; signup with name and email, which either takes a seat or
joins the waitlist and tells you your position; and cancel, which hands the
freed seat to the first person on the waitlist automatically.

**The extra feature is email verification: a 6-digit code, and a 10-minute hold
while you enter it.** The brief invites one extra feature with a reason, and
says correctness and security are both mine to own. Signup takes an email
address and nothing proves it belongs to whoever typed it, which breaks the app
in two ways:

- **Cancel is the destructive operation.** Without verification, knowing an
  address is enough to take someone's seat away. Requiring a code sent to that
  address is the difference between a cancel button and a griefing tool.
- **An unverified waitlist is mostly dead addresses.** Promotion is automatic
  and silent; if the promoted address is a typo or someone else's, the seat is
  spent on a person who never hears about it and never shows up.

The 10-minute hold is what makes verification safe to require. Without it,
whoever verifies fastest wins rather than whoever clicked first, so a slow mail
server would cost you the seat. With it, clicking reserves the seat, and the
hold is released automatically if the code never arrives or is never entered.

The cost is honest: two of the six statuses (`held`, `queued`) exist only
because of it, along with the `otp_codes` table, the five-wrong-tries rule, the
rate limits, and the release-and-promote step that runs before every read and
write. That machinery is the bulk of the seat logic, and it is the reason the
app needs a mail container to be tried locally.

## Key decisions and trade-offs

**Go rather than .NET for the API.** The job description prefers Go, and the
shape of this problem (one row lock, one partial unique index, a handful of
endpoints) is the same in either. The standard library covers the HTTP routing,
the SMTP client and the crypto, so the dependency list is one line: `pgx`. The
API image is built on `scratch`: a static binary and a CA bundle, 15 MB, with
no package manager or shell in it.

**PostgreSQL only, no Redis or queue.** Seat holds need transactions and row
locks, which is exactly what a relational database is for. There is no
document-shaped data here and nothing that needs a second datastore.

**A flat structure.** One Go module with packages by feature, one web app with
two pages. No Clean Architecture, no CQRS, no repository layer: the domain is
small enough that an extra layer would cost a reviewer time and buy nothing.

**Hold the seat when somebody clicks, rather than first-to-verify-wins.** It is
fairer to whoever got there first, and it means the seat count a visitor sees
is the truth. The cost is expiry handling, and the risk that throwaway
addresses hold seats; that is limited by one live signup per address, a per-IP
rate limit and the 10-minute expiry. Somebody with many real inboxes could
still hold several seats. A captcha would be the next step, and it is not worth
it here.

**Lock the event row with `SELECT ... FOR UPDATE`, rather than SERIALIZABLE
with retries.** Easier to reason about and to read: changes to one event happen
one at a time, and other events are not affected. The cost is that a popular
event serialises its own writes, which for an event with tens or hundreds of
seats is nothing.

**Release expired holds at the start of every request to that event, instead of
a background job.** Seat counts are therefore always correct, and there is no
scheduler to run, fail or test. The trade-off: a promotion caused by an expired
hold is emailed when the next request touches that event. On a busy event that
is immediate; on an idle demo the email waits for the next visitor. An outbox
and a sweeper would fix it, and that is in "What I'd do next".

**Reads take the write lock too.** `GET /events/{id}` runs the same release and
promote step, which is what keeps the numbers honest. It makes a page view a
write. For this size of app that is the right trade; at a different scale the
release would move to a sweeper and the read would be plain.

**Waitlist position is computed when read** (`row_number()`), not stored, so
cancelling never has to renumber anybody.

**Emails are sent after the transaction commits**, never inside it. A slow or
broken mail server cannot roll back a seat, and a rolled-back transaction never
sends a code for a seat nobody holds. A failed send is logged, not retried.

**Idempotency-Key on the POSTs.** Signing up is not naturally idempotent, and a
double click or a mobile network retry would otherwise take a second seat. The
key is stored with a hash of the request body, and the row is claimed before
the handler runs, so two concurrent retries cannot both go through.

## Correctness: the last seat

Every change to an event's seats runs in one transaction that starts by locking
that event's row:

```sql
SELECT capacity, starts_at FROM events WHERE id = $1 FOR UPDATE;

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

## API

All routes are under `/api/v1`.

| Method | Path | What it does |
| --- | --- | --- |
| `GET` | `/health` | liveness, including the database |
| `POST` | `/events` | create an event |
| `GET` | `/events/{id}` | event, seat counts, both lists by name |
| `POST` | `/events/{id}/signups` | sign up: hold a seat or join the queue |
| `POST` | `/signups/{id}/verify` | enter the code |
| `POST` | `/signups/{id}/resend` | send a new code |
| `POST` | `/events/{id}/cancel/request` | email a cancellation code |
| `POST` | `/events/{id}/cancel/verify` | cancel with the code |

Every error is an [RFC 9457](https://www.rfc-editor.org/rfc/rfc9457) problem
document, `application/problem+json`, with a stable `code` for the client to
branch on:

```json
{
  "type": "/problems/duplicate_signup",
  "title": "Duplicate signup",
  "status": 409,
  "detail": "That email already has a place for this event. Cancel it first if you want to sign up again.",
  "instance": "/api/v1/events/.../signups",
  "code": "duplicate_signup"
}
```

Statuses in use: 400 (validation, bad code), 404, 409 (duplicate, event
started, hold expired), 429 (rate limited, with `Retry-After`), 503 (database
unreachable). `POST`s accept an `Idempotency-Key`; a replay comes back with
`Idempotency-Replayed: true`.

Quick tour with curl:

```bash
EVENT=$(curl -s localhost:8080/api/v1/events -H 'content-type: application/json' \
  -d '{"title":"Demo","startsAt":"2027-03-01T10:00:00Z","capacity":1}' | jq -r .id)

curl -s localhost:8080/api/v1/events/$EVENT/signups -H 'content-type: application/json' \
  -H "Idempotency-Key: $(uuidgen)" -d '{"name":"Hung","email":"hung@example.com"}'

# read the code at http://localhost:8025, then
curl -s localhost:8080/api/v1/signups/<signupId>/verify -H 'content-type: application/json' \
  -d '{"code":"123456"}'
```

## Security

There is no login, so the code in the mailbox is the only proof of who somebody
is. What follows from that:

- Codes are 6 digits from `crypto/rand`, stored as **HMAC-SHA256 under a server
  secret**, compared with `subtle.ConstantTimeCompare`. A leaked database alone
  does not let anybody verify or forge a code.
- **Five wrong tries release the place.** The count survives a resend, so asking
  for new codes is not a way around it.
- **A new code never extends the hold:** it expires with the hold, not ten
  minutes from when it was asked for.
- **Cancelling needs the code.** Knowing an address changes nothing, and the
  request endpoint answers identically for an address that signed up and one
  that did not, so it cannot be used to enumerate attendees.
- **The API returns no name and no address with an event.** The event view is
  counts and positions. A page anyone with the link can open should not name
  the people on it, and what is never sent cannot leak from the browser.
- **Per-IP rate limits** on the endpoints that send mail (5 per 10 minutes) and
  the ones that check codes (20), both with `Retry-After`. The client address is
  read from `X-Forwarded-For` only for as many proxy hops as the operator says
  are trustworthy (`TRUSTED_PROXY_HOPS`, 0 under compose), so nobody can fake
  their address with a header.
- **Secrets only ever come from the environment.** The repository holds
  `.env.example` and nothing else. The only credentials in the repo are the
  throwaway ones compose uses on your own machine.
- Bodies are capped at 16 KB, unknown JSON fields are rejected, mail headers are
  stripped of CR and LF so a crafted name cannot inject one, and the container
  runs as a non-root user.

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

## Tests and why I chose them

Integration tests go through the real router against a **real PostgreSQL**, with
a clock the test moves and a mailbox it reads. Not an in-memory database:
everything worth testing here depends on transactions, `FOR UPDATE` and a
partial unique index, so a fake would let those tests pass while the app
oversold seats.

| Test | Why it is worth the time |
| --- | --- |
| 20 people race for 5 seats | Overselling is the failure nobody forgives, and single-threaded tests never find it. Exactly 5 held and 15 queued, then 5 confirmed and 15 waitlisted. |
| An expired hold releases its seat and promotes | The most delicate rule: no background job, and **exactly one** promotion email, not one per request that touches the event. |
| Cancelling promotes the first person waiting | The rule the brief states outright. Cancelling a waitlist place promotes nobody. |
| Somebody unverified is never promoted | What makes the email check worth anything: an earlier but unverified queue entry loses the seat to a later verified one. |
| Five wrong codes release the place | Brute force has to cost something, and the seat has to come back in that same failed request. |
| Resend extends nothing and resets nothing | Both are easy mistakes that would quietly undo the 10-minute rule and the five-try limit. |
| Cancelling needs the code; emails are unique | No login, so this is the whole authorisation story. Also checks the uniform answer and the 409. |
| The event page never contains an address | A public page; a leak here would be the worst bug in the app. |
| Rate limit, Idempotency-Key, validation, closed event | The edges a reviewer will poke at. |
| `internal/otp` unit tests | Expiry, replay, the five-try lock and the resend window are pure rules; they do not need a database and run in milliseconds. |

`go test ./... -race` is clean.

## What is not done, and what I would do next

- **No organiser login.** Anybody with the link can create events and read the
  page. With more time: an organiser account, an attendee list only they can
  see, and the ability to change the capacity.
- **Promotion emails wait for the next request** when they are caused by an
  expired hold. An outbox table with a retrying sender and a small sweeper
  would make them prompt and make a failed send recoverable instead of logged.
- **The rate limiter is per instance**, in memory. With more than one instance
  it would need to be shared, or moved to the gateway.
- **No cleanup of `idempotency_keys`.** A claim that is never settled is taken
  over after a minute, but finished rows are kept for ever; they need a
  periodic delete.
- **The event page does not refresh itself.** It reloads after your own
  actions, so somebody else taking the last seat shows up on your next click
  rather than immediately. Polling or an event stream would fix it.
- **One database role.** Migrations and the app should not share credentials;
  the app only needs data rights.
- **Pagination.** Attendee lists are returned whole, which is fine for a few
  hundred and wrong for a few thousand.
- **No end-to-end browser test.** The flows were checked by hand in the browser
  and through the API; a Playwright run over sign up, verify and cancel would
  be next.
- **No captcha.** Somebody with many real inboxes can still hold several seats.
- **Not deployed anywhere.** It runs with one command on your machine, which is
  what the brief asks for. Putting it on a host would mean a managed
  PostgreSQL, a real SMTP provider in place of Mailpit, `TRUSTED_PROXY_HOPS`
  set to match the proxy in front, and `CORS_ALLOWED_ORIGINS` set to the web
  app's origin. The settings are all there; nothing in the code would change.

## Time spent

| Phase | Actual |
| --- | --- |
| Requirements analysis, tech stack and implementation plan | 45 min |
| Implementation and product review | 120 min |
| **Total** | **2 h 45 min** |

## AI usage notes

I used Claude for the planning as well, not only the typing: I worked the design
out in a chat first — codes instead of links, the ten-minute hold, the six
statuses, one row lock per event — and then used Claude Code to write most of
the code and tests from it. The decisions are mine; most of the keystrokes are
not. I reviewed each phase before committing it and ran the whole stack myself.

These are the three places where I threw its output away. All three were caught
by running the thing, not by reading it.

### 1. A failed verification rolled its own bookkeeping back
- What it produced: wrong-code handling that counted the attempt, and released
  the seat after five wrong codes, inside the request transaction, and then
  returned an error.
- Why that was wrong: returning the error rolled the transaction back, so the
  counter never moved. The five-try limit could never be reached — you could
  keep guessing for ever, and nothing in the response looked wrong.
- What I did instead: marked the domain errors that carry state as committing,
  and made the transaction wrapper commit, send the mail, and only then return
  them (`487c8b2`).

### 2. Waitlist order fell back to a random UUID
- What it produced: waitlist position and promotion ordered by
  `submitted_at, id`.
- Why that was wrong: `id` is a random UUID. Two people who sign up inside the
  same clock tick — exactly the case the brief cares about — were ordered at
  random, so "first to click" was not actually guaranteed. The concurrency test
  caught it.
- What I did instead: added a `seq bigserial` to `signups`, ordered by
  `submitted_at, seq`, and changed the index to match (`dfa053d`).

### 3. The web container proxied `/api` to itself
- What it produced: `API_ORIGIN` handed to the web container as a runtime
  environment variable.
- Why that was wrong: Next bakes rewrite destinations into the build, so the
  runtime value was ignored and every `/api` call looped back into the web
  container. It worked in dev and `docker compose up` would have failed on a
  clean machine — the one thing the brief actually asks to work.
- What I did instead: made `API_ORIGIN` a build argument in `web/Dockerfile` and
  in compose, and checked the baked destination in `.next/routes-manifest.json`
  rather than assuming (`a0a9f99`).

### What I did not take on trust
- I ran `docker compose up` from an empty volume and went through the whole
  journey by hand: sign up for the full sample event, read the code in Mailpit,
  get waitlisted, cancel a confirmed seat, and confirm the first person on the
  waitlist was promoted and got exactly one email.
- Two things only showed up there: the API image pinned `golang:1.24` while
  `go.mod` asks for 1.25, so the image did not build at all, and `make explain`
  pointed at a package the test is not in, so it had been silently testing
  nothing (both fixed in `627d5da`).
- I read the `EXPLAIN (ANALYZE, BUFFERS)` output myself instead of trusting that
  the index was used: index scan, 4 shared buffer hits, 0.027 ms over 10,000
  signups.
- I checked the full commit history for secrets before pushing.

## Part 1 answers

In [PART1.md](PART1.md).
