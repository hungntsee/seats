# Seats — a guide for reviewers

<figure class="w40">
<img src="assets/user-guide/01-home.png" alt="The Seats home page listing the two seeded events">
<figcaption>The home page lists both seeded events, and links to the organiser area.</figcaption>
</figure>

**Context.** Seats is a signup app for events with a limited number of seats.
An organiser creates an event and shares its link. Anyone with the link can
sign up with an email address they have to verify.

**The problem it solves.** Two things have to hold at once. An event must never
hand out more seats than its capacity, even when several people click at the
same moment. And when somebody leaves, the next person waiting should get the
seat without anybody doing it by hand.

**What people do with it**

- An organiser creates an event, shares the link, and sees who is coming.
- An attendee takes a seat, or joins the waitlist when the event is full.
- An attendee cancels their spot, or the organiser removes somebody.
- The first verified person on the waitlist gets the freed seat, automatically.

**About this guide.** One page per flow. Every screenshot comes from the app
running locally on its demo data — nothing here is a mockup, and no real
person's details appear.

---

## 1. Run it

You need Docker, and nothing else. From the root of the repository:

```
docker compose up
```

That starts three containers: PostgreSQL, the API and the web app. There is no
account to make, no API key, and no `.env` file to write first.

| What | Where |
| --- | --- |
| Attendees | <http://localhost:3000> |
| Organiser | <http://localhost:3000/admin> |
| API health | <http://localhost:8080/api/v1/health> |

**Demo data.** Two events are seeded on first start:

- **Go meetup: concurrency in practice** — 40 seats, 24 taken. Use this one to
  take a seat.
- **Moviq Connect: product demo night** — 3 seats, all taken, 2 people waiting,
  18 and over. Use this one for the waitlist.

**Organiser token.** `local-admin-token-not-for-production`. It is set in
`docker-compose.yml` and it exists for this local demo only; a real deployment
sets its own `ADMIN_TOKEN`.

**Where the codes come from.** Signing up emails a 6-digit code, and there is no
mail server under compose. So compose sets `DEMO_SHOW_CODES=true`: the API
returns the code it just sent, and the screen shows it in a small "Demo code"
pill with a **Fill** button. Every mail is also written to the API log
(`docker compose logs api`). The flag is off by default and is for local use
only.

**Start again from an empty database:** `docker compose down -v && docker compose up`,
or `make fresh`.

---

## 2. Take a seat

Use the event that still has seats. A seat is held for you for 10 minutes while
you enter the code; if the code is never entered, the seat goes back.

<div class="row four">
<figure>
<img src="assets/user-guide/02-signup-form.png" alt="The signup form with a name and email filled in">
<figcaption><b>1.</b> Open the event, press <b>Reserve Your Seat</b>, and fill in
a name and an email address.</figcaption>
</figure>
<figure>
<img src="assets/user-guide/03-enter-code.png" alt="The code screen with the demo code pill underneath">
<figcaption><b>2.</b> The seat is held and a code is sent. Press <b>Fill</b> on
the demo pill, or type the six digits.</figcaption>
</figure>
<figure>
<img src="assets/user-guide/04-ticket-confirmed.png" alt="The ticket screen reading You're In with a confirmed status">
<figcaption><b>3.</b> The seat is confirmed. This page is the ticket; it also
offers <b>Cancel My Seat</b>.</figcaption>
</figure>
</div>

---

## 3. Join the waitlist

Use the full event. It is 18 and over, so the form asks for an age as well —
events without an age limit do not ask.

<div class="row two">
<figure>
<img src="assets/user-guide/05-event-full.png" alt="The event page of a full event, marked Full with two people waiting">
<figcaption><b>1.</b> A full event is marked <b>Full</b> and the button reads
<b>Join the Waitlist</b>. The page shows how many seats are taken and how many
people are waiting — never who they are.</figcaption>
</figure>
<figure>
<img src="assets/user-guide/06-ticket-waitlist.png" alt="A waitlist ticket showing place 3 in line">
<figcaption><b>2.</b> After the code, the ticket shows your place in line. The
page refreshes itself, so a seat that opens up appears here without a
reload.</figcaption>
</figure>
</div>

---

## 4. The organiser area

The organiser area is the only place names and email addresses are shown. The
public event page never contains them.

<div class="row four">
<figure>
<img src="assets/user-guide/07-admin-signin.png" alt="The organiser sign-in screen with the token pasted in">
<figcaption><b>1.</b> Open <code>/admin</code> and paste the organiser
token.</figcaption>
</figure>
<figure>
<img src="assets/user-guide/08-admin-events.png" alt="The organiser event list with seat counts">
<figcaption><b>2.</b> Every event, with seats taken and people waiting.</figcaption>
</figure>
<figure>
<img src="assets/user-guide/09-admin-new-event.png" alt="The new event form with a title, date, time and capacity">
<figcaption><b>3.</b> <b>New event</b> takes a title, a date and time, a
capacity and an optional age limit.</figcaption>
</figure>
<figure>
<img src="assets/user-guide/10-admin-event-detail.png" alt="An event's organiser page with the share link, the counts, the attendee list and the waitlist">
<figcaption><b>4.</b> The event page: <b>Copy</b> gives the link to share, then
the counts, the attendees and the waitlist in order.</figcaption>
</figure>
</div>

---

## 5. Cancel, remove, and the automatic promotion

Cancelling needs a code sent to the address that signed up — knowing somebody's
address is not enough to take their seat away.

<div class="row two tight">
<figure>
<img src="assets/user-guide/14-cancel-code-filled.png" alt="The cancellation screen with the code filled in and nothing cancelled yet">
<figcaption><b>1.</b> Enter the address, get a code, fill it in. Filling the
code changes nothing on its own: the spot is cancelled only when you press
<b>Cancel My Spot</b>.</figcaption>
</figure>
<figure>
<img src="assets/user-guide/15-cancel-done.png" alt="The screen confirming the spot was cancelled">
<figcaption><b>2.</b> The spot is gone, and the screen says what happened to the
seat.</figcaption>
</figure>
</div>

An organiser can do the same from their side with **Remove**. Either way the
first verified person waiting takes the freed seat straight away, and is
emailed about it.

<div class="row tight">
<figure>
<img src="assets/user-guide/11-ticket-next-in-line.png" alt="A waitlist ticket reading you are next in line">
<figcaption><b>3.</b> Here somebody is next in line for a one-seat event.</figcaption>
</figure>
<figure>
<img src="assets/user-guide/12-admin-after-remove.png" alt="The organiser page after removing an attendee, showing that the first person waiting has the seat">
<figcaption><b>4.</b> The organiser removes the confirmed attendee.</figcaption>
</figure>
<figure>
<img src="assets/user-guide/13-ticket-promoted.png" alt="The same ticket, now reading You're In with a confirmed seat">
<figcaption><b>5.</b> The waiting ticket becomes a confirmed seat on its own —
no reload, nothing clicked on that page.</figcaption>
</figure>
</div>
