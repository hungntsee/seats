package httpapi_test

import (
	"context"
	"crypto/sha256"
	"fmt"
	"net/http"
	"strconv"
	"testing"
	"time"

	"github.com/hungntsee/seats/api/internal/config"
)

// Test 5, the half that needs a database: five wrong codes give the seat back
// and the next person waiting gets it.
//
// The rules of the code itself (expiry, replay, resend window, constant-time
// compare) are unit tested in internal/otp, where no database is needed.
func TestFiveWrongCodesReleaseTheSeatAndPromote(t *testing.T) {
	app := newApp(t)
	eventID := app.createEvent("Five wrong codes", 1)

	guesserID, status := app.signUp(eventID, "Guesser", "guesser@example.com")
	if status != "held" {
		t.Fatalf("the guesser should hold the seat, got %s", status)
	}
	_, waiterStatus := app.signUpAndVerify(eventID, "Waiter", "waiter@example.com")
	if waiterStatus != "waitlisted" {
		t.Fatalf("the waiter should be waitlisted, got %s", waiterStatus)
	}
	app.mail.Reset()

	for attempt := 1; attempt <= 4; attempt++ {
		code, body := app.post("/api/v1/signups/"+guesserID+"/verify", `{"code":"000000"}`)
		if code != http.StatusBadRequest || problemCode(t, body) != "invalid_code" {
			t.Fatalf("attempt %d: want 400 invalid_code, got %d %v", attempt, code, body)
		}
		if got := app.statusOf(guesserID); got != "held" {
			t.Fatalf("attempt %d: the seat should still be held, got %s", attempt, got)
		}
	}

	code, body := app.post("/api/v1/signups/"+guesserID+"/verify", `{"code":"000000"}`)
	if code != http.StatusBadRequest || problemCode(t, body) != "too_many_attempts" {
		t.Fatalf("fifth attempt: want 400 too_many_attempts, got %d %v", code, body)
	}

	// The seat was released inside that same failed request, and handed on.
	if got := app.statusOf(guesserID); got != "expired" {
		t.Fatalf("after five wrong codes the hold should be gone, got %s", got)
	}
	if len(app.mail.To("waiter@example.com")) != 1 {
		t.Fatalf("the waiter should have been promoted and mailed, mailbox:\n%s", app.dumpMail())
	}

	// Even the right code is refused now: the seat is gone.
	code, body = app.post("/api/v1/signups/"+guesserID+"/verify", `{"code":"123456"}`)
	if code != http.StatusConflict || problemCode(t, body) != "hold_expired" {
		t.Fatalf("verifying after the release: want 409 hold_expired, got %d %v", code, body)
	}
}

// A new code must not buy more time, and must not reset the attempt count.
func TestResendDoesNotExtendTheHoldOrResetAttempts(t *testing.T) {
	app := newApp(t)
	eventID := app.createEvent("Resend rules", 1)
	signupID, _ := app.signUp(eventID, "Asker", "asker@example.com")
	firstCode := app.codeFor("asker@example.com")

	// Two wrong tries, then a new code.
	for i := 0; i < 2; i++ {
		app.post("/api/v1/signups/"+signupID+"/verify", `{"code":"000000"}`)
	}
	app.clock.Advance(90 * time.Second)
	if status, body := app.post("/api/v1/signups/"+signupID+"/resend", `{}`); status != http.StatusOK {
		t.Fatalf("resend: status %d, body %v", status, body)
	}
	newCode := app.codeFor("asker@example.com")
	if newCode == firstCode {
		t.Fatal("the resent code is the same as the first one")
	}

	// The old code stops working as soon as a new one is issued.
	if status, body := app.post("/api/v1/signups/"+signupID+"/verify", fmt.Sprintf(`{"code":%q}`, firstCode)); status == http.StatusOK {
		t.Fatalf("the replaced code still worked: %d %v", status, body)
	}

	// Three wrong tries so far: two before the resend, plus the replaced code
	// just now. A fourth is still allowed, and the fifth locks the place, which
	// shows the count carried across the resend rather than starting again.
	if status, body := app.post("/api/v1/signups/"+signupID+"/verify", `{"code":"000000"}`); problemCode(t, body) != "invalid_code" {
		t.Fatalf("the fourth wrong try should still be invalid_code: %d %v", status, body)
	}
	status, body := app.post("/api/v1/signups/"+signupID+"/verify", `{"code":"000000"}`)
	if problemCode(t, body) != "too_many_attempts" {
		t.Fatalf("attempts should carry over across a resend, so the fifth try locks it: got %d %v", status, body)
	}

	// Asking again straight away is refused with a Retry-After.
	app2 := newApp(t)
	eventID2 := app2.createEvent("Resend window", 1)
	signup2, _ := app2.signUp(eventID2, "Quick", "quick@example.com")
	status, body = app2.post("/api/v1/signups/"+signup2+"/resend", `{}`)
	if status != http.StatusTooManyRequests || problemCode(t, body) != "resend_too_soon" {
		t.Fatalf("resending within the minute: want 429 resend_too_soon, got %d %v", status, body)
	}
}

// The hold must not outlive its 10 minutes even if a code is still in hand.
func TestResendNeverPushesTheDeadlinePastTheHold(t *testing.T) {
	app := newApp(t)
	eventID := app.createEvent("Deadline is the hold", 1)
	signupID, _ := app.signUp(eventID, "Slow", "slow@example.com")

	app.clock.Advance(9 * time.Minute)
	if status, _ := app.post("/api/v1/signups/"+signupID+"/resend", `{}`); status != http.StatusOK {
		t.Fatal("resend at 9 minutes should work")
	}
	code := app.codeFor("slow@example.com")

	// The fresh code would be good for 10 more minutes on its own, but the hold
	// ends at 10, so two minutes later it is useless.
	app.clock.Advance(2 * time.Minute)
	status, body := app.post("/api/v1/signups/"+signupID+"/verify", fmt.Sprintf(`{"code":%q}`, code))
	if status != http.StatusConflict || problemCode(t, body) != "hold_expired" {
		t.Fatalf("want 409 hold_expired, got %d %v", status, body)
	}
}

// One address can be flooded only so far: the endpoints that send mail are
// rate limited per client address.
func TestRateLimitReturns429WithRetryAfter(t *testing.T) {
	app := newApp(t, func(c *config.Config) {
		c.RateLimit = 3
		c.RateWindow = 10 * time.Minute
	})
	eventID := app.createEvent("Rate limited", 50)

	for i := 0; i < 3; i++ {
		if status, body := app.post("/api/v1/events/"+eventID+"/signups",
			fmt.Sprintf(`{"name":"Person %d","email":"person%d@example.com"}`, i, i)); status != http.StatusCreated {
			t.Fatalf("signup %d should be allowed: %d %v", i, status, body)
		}
	}

	req, _ := http.NewRequest(http.MethodPost, app.server.URL+"/api/v1/events/"+eventID+"/signups", nil)
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.server.Client().Post(app.server.URL+"/api/v1/events/"+eventID+"/signups",
		"application/json", stringReader(`{"name":"One too many","email":"toomany@example.com"}`))
	if err != nil {
		t.Fatalf("fourth signup: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusTooManyRequests {
		t.Fatalf("fourth signup: want 429, got %d", resp.StatusCode)
	}
	retry := resp.Header.Get("Retry-After")
	if seconds, err := strconv.Atoi(retry); err != nil || seconds <= 0 {
		t.Fatalf("Retry-After should be a positive number of seconds, got %q", retry)
	}
	if ct := resp.Header.Get("Content-Type"); ct != "application/problem+json" {
		t.Fatalf("errors should be problem documents, got content-type %q", ct)
	}
}

// A retried POST must not take a second seat.
func TestIdempotencyKeyReplaysTheFirstResponse(t *testing.T) {
	app := newApp(t)
	eventID := app.createEvent("Double click", 5)

	key := [2]string{"Idempotency-Key", "double-click-" + strconv.FormatInt(time.Now().UnixNano(), 10)}
	status, first := app.post("/api/v1/events/"+eventID+"/signups",
		`{"name":"Clicker","email":"clicker@example.com"}`, key)
	if status != http.StatusCreated {
		t.Fatalf("first click: %d %v", status, first)
	}
	status, second := app.post("/api/v1/events/"+eventID+"/signups",
		`{"name":"Clicker","email":"clicker@example.com"}`, key)
	if status != http.StatusCreated {
		t.Fatalf("second click: %d %v", status, second)
	}
	if first["signupId"] != second["signupId"] {
		t.Fatalf("a retry made a second signup: %v then %v", first["signupId"], second["signupId"])
	}
	if counts := app.statusCounts(eventID); counts["held"] != 1 {
		t.Fatalf("want exactly one held seat, got %v", counts)
	}
	// One code mail, not two.
	if n := len(app.mail.To("clicker@example.com")); n != 1 {
		t.Fatalf("want one code mail, got %d", n)
	}

	// The same key with a different body is a mistake worth reporting.
	status, body := app.post("/api/v1/events/"+eventID+"/signups",
		`{"name":"Someone Else","email":"else@example.com"}`, key)
	if status != http.StatusConflict || problemCode(t, body) != "idempotency_key_reused" {
		t.Fatalf("reusing a key for another body: want 409 idempotency_key_reused, got %d %v", status, body)
	}
}

// Signing up closes when the event starts.
func TestSignupsCloseWhenTheEventStarts(t *testing.T) {
	app := newApp(t)
	eventID := app.createEvent("Starts soon", 10)

	app.clock.Advance(73 * time.Hour)
	status, body := app.post("/api/v1/events/"+eventID+"/signups",
		`{"name":"Latecomer","email":"late@example.com"}`)
	if status != http.StatusConflict || problemCode(t, body) != "event_started" {
		t.Fatalf("want 409 event_started, got %d %v", status, body)
	}

	_, view := app.get("/api/v1/events/" + eventID)
	if view["hasStarted"] != true {
		t.Fatalf("the event page should say the event has started: %v", view)
	}
}

// Bad input is reported field by field, as a problem document.
func TestValidationErrorsAreProblemDocuments(t *testing.T) {
	app := newApp(t)

	status, body := app.post("/api/v1/admin/events",
		`{"title":"","startsAt":"2020-01-01T00:00:00Z","capacity":0}`, adminHeader())
	if status != http.StatusBadRequest || problemCode(t, body) != "validation_failed" {
		t.Fatalf("want 400 validation_failed, got %d %v", status, body)
	}
	fields, ok := body["errors"].(map[string]any)
	if !ok {
		t.Fatalf("the problem document should list the bad fields: %v", body)
	}
	for _, field := range []string{"title", "capacity", "startsAt"} {
		if _, ok := fields[field]; !ok {
			t.Fatalf("%s should be reported as invalid: %v", field, fields)
		}
	}

	eventID := app.createEvent("Validation", 1)
	status, body = app.post("/api/v1/events/"+eventID+"/signups", `{"name":"No Email","email":"not-an-email"}`)
	if status != http.StatusBadRequest || problemCode(t, body) != "validation_failed" {
		t.Fatalf("a malformed address should be rejected: %d %v", status, body)
	}

	status, body = app.get("/api/v1/events/11111111-2222-4333-8444-555555555555")
	if status != http.StatusNotFound || problemCode(t, body) != "event_not_found" {
		t.Fatalf("want 404 event_not_found, got %d %v", status, body)
	}
}

// A client that hangs up mid-request is exactly who retries, so a claimed but
// unfinished Idempotency-Key must not lock that key out for good.
func TestStaleIdempotencyClaimIsRetaken(t *testing.T) {
	app := newApp(t)
	eventID := app.createEvent("Interrupted request", 5)

	key := "interrupted-" + strconv.FormatInt(time.Now().UnixNano(), 10)
	endpoint := "POST /api/v1/events/" + eventID + "/signups"
	body := `{"name":"Retrier","email":"retrier@example.com"}`
	sum := sha256.Sum256([]byte(body))

	// Stand in for a request that claimed the key and never came back.
	claimedAt := app.clock.Now()
	if _, err := app.pool.Exec(context.Background(), `
		INSERT INTO idempotency_keys (key, endpoint, request_hash, created_at)
		VALUES ($1, $2, $3, $4)`, key, endpoint, sum[:], claimedAt); err != nil {
		t.Fatalf("plant a claimed key: %v", err)
	}

	// Straight away, a second copy could still be running: refuse.
	status, problem := app.post("/api/v1/events/"+eventID+"/signups", body, [2]string{"Idempotency-Key", key})
	if status != http.StatusConflict || problemCode(t, problem) != "request_in_progress" {
		t.Fatalf("want 409 request_in_progress while the claim is fresh, got %d %v", status, problem)
	}

	// Once nothing could still be running behind it, the retry goes through.
	app.clock.Advance(2 * time.Minute)
	status, result := app.post("/api/v1/events/"+eventID+"/signups", body, [2]string{"Idempotency-Key", key})
	if status != http.StatusCreated {
		t.Fatalf("the retry should be served, got %d %v", status, result)
	}
	if counts := app.statusCounts(eventID); counts["held"] != 1 {
		t.Fatalf("want exactly one seat held, got %v", counts)
	}

	// And it is now a normal completed key: another retry replays it.
	status, again := app.post("/api/v1/events/"+eventID+"/signups", body, [2]string{"Idempotency-Key", key})
	if status != http.StatusCreated || again["signupId"] != result["signupId"] {
		t.Fatalf("the settled key should replay: %d %v vs %v", status, again, result)
	}
}
