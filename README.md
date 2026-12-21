# Seats

An event signup app with limited seats. An organiser creates events and sees who
is coming; anyone with the link signs up with an email they have to verify. The
waitlist takes over when the event is full, and cancelling hands the seat to the
next person automatically.

Built as the Moviq Connect fullstack assessment. The detail that does not belong
in a README is in [docs/](docs): the [API](docs/api.md), the [security
model](docs/security.md), and [how the last seat is settled](docs/correctness.md).

## Two deliberate differences from the brief

**Signing up holds the seat for 10 minutes and emails a 6-digit code**, and the
spot only becomes real once the code is entered — without it, knowing an address
is enough to cancel somebody's seat. [Why that was worth
building](#what-the-brief-asked-for-and-the-two-i-added).

**The attendee list and the waitlist are on the organiser's page, not the public
event page.** The brief asks the event page to show both lists, and a page
anyone with the link can open should not name the people on it. So the public
page shows the seat counts and, for whoever is signed up, their own place in
line; the two lists — every name and address, who is holding a seat, who is
waiting and in what order — are in the organiser area at `/admin/events/{id}`,
which needs the organiser token: open <http://localhost:3000/admin>, paste the
token from [Run it](#run-it), and click the event.

## Run it

You need Docker, and nothing else.

```bash
docker compose up
```

That brings up three containers — PostgreSQL, the API and the web app. No
account, no API key, no `.env` to write first.

- **Attendees: <http://localhost:3000>.** Two seeded events — one with seats
  left, one already full with two people waiting, so the waitlist and the
  promotion are there to try immediately.
- **Organiser: <http://localhost:3000/admin>.** Paste the token
  `local-admin-token-not-for-production` (it is in `docker-compose.yml`) to
  create events and see each event's attendees, holds and waitlist.
- API health: <http://localhost:8080/api/v1/health>

There is no mail server under compose, so every email is written to the API's
log and `DEMO_SHOW_CODES=true` also returns the code with the response — the web
app shows it in a small "Demo code" pill with a Fill button. Both are for trying
the app locally; the flag is off by default, and
[docs/security.md](docs/security.md) says what it gives up. The values in
`docker-compose.yml` are local-only and deliberately committed, so a reviewer
needs nothing before `docker compose up`; `.env.example` documents every setting
the API reads. Start over from an empty database with `make fresh`, and run the
tests with `make test` — [what they cover, and
why](#tests-and-why-i-chose-them) is below.

### Try the interesting part in a minute

1. Open the full sample event: three seats, all taken, two people waiting.
2. **Join the Waitlist** with any name and address. That event is 18+, so it
   asks your age too.
3. Enter the code from the demo pill. You are on the waitlist, with your place
   in line.
4. Cancel a confirmed seat: follow "Already registered on another device?" at
   the bottom of the event page, enter `an@example.com`, then the code from the
   pill.
5. The first person waiting is confirmed instantly and emailed — if that is you,
   your ticket turns into a seat on its own. The organiser's **Remove** does the
   same, and you can watch both screens at once.

## How it works

The organiser creates the event — title, date, capacity, optionally a minimum
age — and shares the link. From there it is four steps:

1. **Sign up.** A free seat is held for you for 10 minutes; a full event puts you
   in the queue. Either way a 6-digit code is emailed.
2. **Enter the code.** A held seat becomes confirmed. A queue entry becomes
   confirmed if a seat has come free in the meantime, and otherwise joins the
   waitlist.
3. **Your ticket.** One link shows your seat, or your place in line, and becomes
   a confirmed seat on its own when one comes free.
4. **Cancel.** Enter your email on the event page, get a code, enter it. If that
   frees a seat, the first verified person waiting takes it and is emailed. The
   organiser's **Remove** has the same effect.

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

- **One organiser, one shared token.** Creating events, seeing who is coming and
  removing somebody sit behind `ADMIN_TOKEN`; attendees need no account. A real
  product would have organiser accounts; one token is the smallest thing that
  puts the two sides on opposite sides of a door.
- **Emails carry codes, never links**, so nobody is asked to click something
  that arrived by mail.
- **Signing up reserves your place.** Whoever clicks first gets the seat held
  for 10 minutes; if they never enter the code, the seat goes back.
- **Waitlist order is by the moment you clicked**, but you only count as
  waitlisted, and can only be promoted, once you have entered your code — so
  somebody who clicked earlier and verifies later can still slot in ahead of
  you, for at most 10 minutes.
- **Asking for a new code does not extend the hold**, and the wrong-try count
  carries over. Five wrong codes release the place.
- **Knowing an address is not enough to cancel.** Cancelling needs a code sent
  to that address, and asking for one always gives the same answer, so the
  endpoint cannot be used to ask whether somebody signed up.
- **One live signup per email per event**, case-insensitive. Cancel and you can
  sign up again, at the back of the line.
- **The event page names nobody.** The API sends no name and no address with an
  event, so there is nothing to read out of the response either.
- **An attendee sees only their own place**: a status, a position and an expiry,
  no name and no address, so a shared or guessed link leaks nothing.
- **An age is self-declared**, asked and stored only when the event has a limit.
- **Capacity is at least 1 and fixed after creation.** Events cannot start in
  the past, and signing up and cancelling close when the event starts.
- **Times are stored in UTC** and shown in the browser's timezone.

## What the brief asked for, and the two I added

All four required features are here: create an event with a name, date and
capacity; an event page with the seats left, the confirmed list and the
waitlist; signup with name and email, which either takes a seat or joins the
waitlist and tells you your position; and cancel, which hands the freed seat to
the first person waiting. The two lists are on the organiser's page rather than
the public one, for the reason at the top of this file.

**The first extra feature is email verification: a 6-digit code, and a 10-minute
hold while you enter it.** The brief invites one extra feature with a reason,
and says correctness and security are both mine to own. Nothing proves the
address belongs to whoever typed it, which breaks the app twice over. Cancel is
the destructive operation, so without verification, knowing an address is enough
to take somebody's seat away;
and promotion is automatic and silent, so an unverified waitlist spends seats on
typos and on people who never hear about it. The hold is what makes verification
safe to require: clicking reserves the seat, so a slow mail server cannot cost
you it. The cost is honest — two of the six statuses, the `otp_codes` table, the
five-try rule, the rate limits and the release-and-promote step all exist because
of it, and it is why the app needs somewhere to read the codes locally — which
is what `DEMO_SHOW_CODES` is for.

**The second is a per-event minimum age**, 16, 18 or 21, optional. A real event
booking has one, and it is the smallest feature that exercises conditional
validation end to end: the limit is public so the signup screen knows whether to
ask, the answer is private, and only the organiser sees it. It is
self-declared — the point is to ask the question and record the answer, not to
prove it.

## Key decisions and trade-offs

- **Go rather than .NET.** I am more experienced with .NET, and chose Go here
  because this API is small and its correctness rests on PostgreSQL transactions
  and row locking rather than on anything the framework provides: `net/http` and
  the `crypto` packages cover the routing and the OTP work without one. `pgx` is
  the only direct third-party dependency (`go.mod` carries five indirect ones),
  and with CGO disabled the API builds as a static binary that ships in a
  `scratch` image holding only that binary and a CA bundle — about 11 MB of
  files, around 4 MB to pull — with no shell in it. Mail here is plain-text
  SMTP, which `net/smtp` covers, though that package is feature-frozen and I
  would reach for a library if the email side grew. I am not claiming Go is
  faster than .NET for this: .NET could implement the same locking model, and
  Native AOT produces compact images too.
- **PostgreSQL only, no Redis or queue.** Seat holds need transactions and row
  locks, which is exactly what a relational database is for.
- **A flat structure.** One Go module with packages by feature. No Clean
  Architecture, no CQRS, no repository layer: the domain is small enough that an
  extra layer would cost a reviewer time and buy nothing.
- **A screen per step.** Sign up, enter the code and your ticket are three
  routes, not three states of one page, so a reload during code entry stays
  where it was and the back button means what it looks like it means. The web
  app keeps only the signup id in `localStorage`; everything shown comes from
  the API.
- **Hold the seat when somebody clicks**, rather than first-to-verify-wins:
  fairer to whoever got there first, and the seat count a visitor sees is the
  truth. The cost is expiry handling and throwaway addresses holding seats —
  limited by one live signup per address, a per-IP rate limit and the 10-minute
  expiry. A captcha would be the next step, and is not worth it here.
- **Lock the event row with `SELECT ... FOR UPDATE`**, rather than SERIALIZABLE
  with retries: easier to reason about, and other events are unaffected. A
  popular event serialises its own writes, which at this size costs nothing. The
  transaction is in [docs/correctness.md](docs/correctness.md).
- **Release expired holds at the start of every request to that event**, instead
  of a background job: seat counts are always correct and there is no scheduler
  to run, fail or test. The trade-off is that a promotion caused by an expired
  hold is emailed when the next request touches that event — immediate on a busy
  event, delayed on an idle demo. An outbox and a sweeper would fix it.
- **Reads take the write lock too.** `GET /events/{id}` runs the same release and
  promote step, which keeps the numbers honest at the price of making a page
  view a write.
- **Waitlist position is computed when read** (`row_number()`), not stored, so
  cancelling never has to renumber anybody.
- **Emails are sent after the transaction commits**, never inside it, so a slow
  mail server cannot roll back a seat and a rolled-back transaction never sends
  a code for a seat nobody holds. A failed send is logged, not retried.
- **`Idempotency-Key` on the POSTs**, because signing up is not naturally
  idempotent and a double click would otherwise take a second seat. The key is
  stored with a hash of the body and claimed before the handler runs.

## Tests and why I chose them

```bash
make test        # unit and integration; brings up PostgreSQL with compose
make test-unit   # the code rules only, no database needed
make e2e         # the browser journey, against a running docker compose up
```

Or point them at any PostgreSQL you like:

```bash
cd api && TEST_DATABASE_URL='postgres://...' go test ./... -count=1
```

Integration tests go through the real router against a **real PostgreSQL**, with
a clock the test moves and a mailbox it reads — not an in-memory database, since
everything worth testing depends on transactions, `FOR UPDATE` and a partial
unique index, and a fake would let the tests pass while the app oversold seats.

| Test | Why it is worth the time |
| --- | --- |
| 20 people race for 5 seats | Overselling is the failure nobody forgives, and single-threaded tests never find it. Exactly 5 held and 15 queued, then 5 confirmed and 15 waitlisted. |
| An expired hold releases its seat and promotes | The most delicate rule: no background job, and exactly one promotion email. |
| Cancelling promotes the first person waiting | The rule the brief states outright. Cancelling a waitlist place promotes nobody. |
| Somebody unverified is never promoted | What makes the email check worth anything: an earlier but unverified queue entry loses the seat to a later verified one. |
| Five wrong codes release the place | Brute force has to cost something, and the seat has to come back in that same failed request. |
| Cancelling needs the code | No login, so this is the whole authorisation story. |
| The event page never contains a name or an address | A leak on a public page would be the worst bug in the app. Also asserts the organiser's page does show them. |
| Every organiser route needs the token | No header, a wrong token and a non-bearer token are all 401; 200 only with the real one. |
| Removing a confirmed attendee promotes the first waitlister | The organiser's version of cancel, down to one email each way and a 409 on a second remove. |
| `TestExplainPromotionQuery` | Fails if the planner ever falls back to a sequential scan or a sort. The plan is in [docs/correctness.md](docs/correctness.md). |

The rest cover the edges a reviewer will poke at: resend extending neither the
hold nor the try count, unique emails, your own view following the queue, the
demo code staying off by default, the age limit, the rate limit,
`Idempotency-Key`, validation and a closed event. `internal/otp` has unit tests
for the pure rules — expiry, replay, the five-try lock, the resend window — and
needs no database. `go test ./... -race` is clean.

**One end-to-end test**, in `e2e/`, drives a real browser through the journey
that crosses both sides and cannot be tested from either alone: the organiser
creates a one-seat event, A takes the seat, B joins the waitlist, the organiser
removes A, and B's ticket becomes a confirmed seat on its own while a third
browser sees only counts.

`.github/workflows/ci.yml` runs gofmt, `go vet` and the integration tests against
a PostgreSQL service container, and typechecks and builds the web app, on every
push.

## What is not done, and what I would do next

- **One shared organiser token, not accounts.** Everyone who has `ADMIN_TOKEN`
  is the same person: no audit trail of who removed whom, and no per-organiser
  rotation. Real accounts with sessions, and events owned by the account that
  made them, would be the next thing I build. Capacity also cannot be changed
  after creation.
- **Promotion emails wait for the next request** when an expired hold caused
  them. An outbox table with a retrying sender and a small sweeper would make
  them prompt, and a failed send recoverable instead of logged.
- **Only the waitlist ticket refreshes itself**, by polling every 10 seconds
  while the tab is visible, so somebody else taking the last seat shows up on
  your next click. An event stream would replace the poll and cover the rest.
- **Smaller ones**: the rate limiter is per instance and in memory; finished
  `idempotency_keys` rows are never deleted; migrations and the app share one
  database role; attendee lists have no pagination and are returned whole, which
  is wrong at a few thousand; the end-to-end test covers one journey, and the
  other browser paths were checked by hand rather than by Playwright; and there
  is no captcha, so somebody with many real inboxes can still hold several
  seats.
- **Not deployed anywhere.** It runs with one command on your machine, which is
  what the brief asks for. Putting it on a host would mean a managed PostgreSQL,
  an `SMTP_HOST`, `DEMO_SHOW_CODES` left off, a real `ADMIN_TOKEN`,
  `TRUSTED_PROXY_HOPS` set to match the proxy in front, and
  `CORS_ALLOWED_ORIGINS` set to the web app's origin. The settings are all
  there; nothing in the code would change.

## Time spent

| Phase | Actual |
| --- | --- |
| Requirements, tech stack and implementation plan | 45 min |
| Implementation and product review | 2 h |
| **Total** | **about 2 h 45 min** |

## AI usage notes

I used Claude for the planning as well, not only the typing: I worked the design
out in a chat first — codes instead of links, the ten-minute hold, the six
statuses, one row lock per event — and then used Claude Code to write most of
the code and tests from it. The decisions are mine; most of the keystrokes are
not. I reviewed each phase before committing it and ran the whole stack myself.

These are the three places where I threw its code away, all three caught by
running the thing rather than reading it, and then five places where I kept the
code and overruled the product decision behind it.

### Where I threw the code away

#### 1. A failed verification rolled its own bookkeeping back
- What it produced: wrong-code handling that counted the attempt, and released
  the seat after five wrong codes, inside the request transaction, and then
  returned an error.
- Why that was wrong: returning the error rolled the transaction back, so the
  counter never moved. The five-try limit could never be reached — you could
  keep guessing for ever, and nothing in the response looked wrong.
- What I did instead: marked the domain errors that carry state as committing,
  and made the transaction wrapper commit, send the mail, and only then return
  them (`487c8b2`).

#### 2. Waitlist order fell back to a random UUID
- What it produced: waitlist position and promotion ordered by
  `submitted_at, id`.
- Why that was wrong: `id` is a random UUID. Two people who sign up inside the
  same clock tick — exactly the case the brief cares about — were ordered at
  random, so "first to click" was not actually guaranteed. The concurrency test
  caught it.
- What I did instead: added a `seq bigserial` to `signups`, ordered by
  `submitted_at, seq`, and changed the index to match (`dfa053d`).

#### 3. The web container proxied `/api` to itself
- What it produced: `API_ORIGIN` handed to the web container as a runtime
  environment variable.
- Why that was wrong: Next bakes rewrite destinations into the build, so the
  runtime value was ignored and every `/api` call looped back into the web
  container. It worked in dev and `docker compose up` would have failed on a
  clean machine — the one thing the brief actually asks to work.
- What I did instead: made `API_ORIGIN` a build argument in `web/Dockerfile` and
  in compose, and checked the baked destination in `.next/routes-manifest.json`
  rather than assuming (`a0a9f99`).

### Where I overruled the product decision

These are not bugs. The code worked; the thing it built was not the product I
wanted, and I only saw that by using it as an attendee would.

**1. There was no organiser.** It put the create-event form on the public home
page and gave every attendee step one screen, `/events/[id]`, that changed
shape. Nobody could see who had signed up, and the one screen hid where you
were in the process. I had it split the two roles: `/admin` behind a token for
creating events and seeing attendees, and one route per attendee step, so a
reload in the middle of entering a code stays where it was and the back button
means what it looks like it means.

**2. The public page showed other people.** The first event page listed the
attendees and the waitlist by name, because the brief asks for both lists. On a
page anyone with the link can open, that is a leak, not a feature. I moved both
lists to the organiser's page and left counts on the public one, and I had it
enforced in the API rather than by hiding things in the UI — the public
response carries no name and no address at all, and there is a test that fails
if one ever appears.

**3. Everyone was treated as a waitlist.** Both paths ended on the same screen
with a queue position, even when seats were free. Most people signing up for an
event with seats left should be told they are in, not given a number. The
open-seat path now reads reserve → code → "You're In" with a ticket; the queue
wording only appears when the event is actually full.

**4. Nobody could try it.** With Mailpit the demo needed a fourth container and
a second browser tab to read every code, and the first thing a reviewer sees is
a screen asking for a code they have to go and find. I dropped the mail
container and added `DEMO_SHOW_CODES`: the code appears in a small pill under
the boxes with a Fill button. It is off by default in the code and on only in
compose, because it also makes the cancel-request endpoint stop answering
identically — that trade is fine on a laptop and not anywhere else.

**5. One thing I added that the brief does not ask for.** A per-event minimum
age, because a real event booking has one and it exercises the validation path
properly: the limit is public, the answer is private, and only the organiser
sees it.

### What I did not take on trust
- I ran `docker compose up` from an empty volume and went through the whole
  journey by hand: sign up for the full sample event, read the code, get
  waitlisted, cancel a confirmed seat, and confirm the first person on the
  waitlist was promoted and got exactly one email.
- Two things only showed up there: the API image pinned `golang:1.24` while
  `go.mod` asks for 1.25, so the image did not build at all, and `make explain`
  pointed at a package the test is not in, so it had been silently testing
  nothing (both fixed in `627d5da`).
- I read the `EXPLAIN (ANALYZE, BUFFERS)` output myself instead of trusting that
  the index was used: index scan, 4 shared buffer hits, 0.027 ms over 10,000
  signups.
- Walking the rebuilt signup screen myself turned up one more: the form reused
  a single `Idempotency-Key` for the whole page, so correcting an age the API
  had just rejected and submitting again sent the same key with a different
  body and was refused. The key is now derived from the body (`76e3f09`).
- I checked the full commit history for secrets before pushing.

## Part 1 answers

In [PART1.md](PART1.md).
