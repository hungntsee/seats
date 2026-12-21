# API

All routes are under `/api/v1`.

| Method | Path | What it does |
| --- | --- | --- |
| `GET` | `/health` | liveness, including the database |
| `GET` | `/events/{id}` | event, seat counts, queue length — no names |
| `POST` | `/events/{id}/signups` | sign up: hold a seat or join the queue |
| `GET` | `/signups/{id}` | your own status, place in line and expiry |
| `POST` | `/signups/{id}/verify` | enter the code |
| `POST` | `/signups/{id}/resend` | send a new code |
| `POST` | `/events/{id}/cancel/request` | email a cancellation code |
| `POST` | `/events/{id}/cancel/verify` | cancel with the code |

And the organiser's, all of them requiring `Authorization: Bearer $ADMIN_TOKEN`:

| Method | Path | What it does |
| --- | --- | --- |
| `GET` | `/admin/events` | every event with its counts |
| `POST` | `/admin/events` | create an event |
| `GET` | `/admin/events/{id}` | the event with attendees, holds and waitlist |
| `DELETE` | `/admin/signups/{id}` | remove somebody, promoting the next in line |

Creating an event is an organiser action, so there is no public
`POST /events`.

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

Statuses in use: 400 (validation, bad code), 401 (missing or wrong organiser
token), 404, 409 (duplicate, event started, hold expired, already removed), 429
(rate limited, with `Retry-After`), 503 (database unreachable). `POST`s accept an `Idempotency-Key`; a replay comes back with
`Idempotency-Replayed: true`.

Quick tour with curl:

```bash
TOKEN=local-admin-token-not-for-production

EVENT=$(curl -s localhost:8080/api/v1/admin/events -H "authorization: Bearer $TOKEN" \
  -H 'content-type: application/json' \
  -d '{"title":"Demo","startsAt":"2027-03-01T10:00:00Z","capacity":1}' | jq -r .id)

# under compose DEMO_SHOW_CODES is on, so the code comes back with the signup
curl -s localhost:8080/api/v1/events/$EVENT/signups -H 'content-type: application/json' \
  -H "Idempotency-Key: $(uuidgen)" -d '{"name":"Hung","email":"hung@example.com"}'

curl -s localhost:8080/api/v1/signups/<signupId>/verify -H 'content-type: application/json' \
  -d '{"code":"123456"}'

# who is coming
curl -s localhost:8080/api/v1/admin/events/$EVENT -H "authorization: Bearer $TOKEN" | jq
```

Without `DEMO_SHOW_CODES` the code is only in the email, which lands in the
API's log when no `SMTP_HOST` is set: `docker compose logs api | grep -A4 'mail
not sent'`.

