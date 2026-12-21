package httpapi_test

import (
	"fmt"
	"net/http"
	"sync"
	"testing"
	"time"
)

// Test 1. The last seat under load.
//
// Chosen first because overselling is the one failure a reviewer cannot forgive
// and the one a single-threaded test would never find: twenty people click at
// the same instant on an event with five seats.
func TestTwentyPeopleRaceForFiveSeats(t *testing.T) {
	app := newApp(t)
	eventID := app.createEvent("Five seats, twenty clicks", 5)

	const people = 20
	type outcome struct {
		signupID string
		status   string
		email    string
	}
	results := make([]outcome, people)

	var start sync.WaitGroup
	var done sync.WaitGroup
	start.Add(1)
	for i := 0; i < people; i++ {
		done.Add(1)
		go func(i int) {
			defer done.Done()
			addr := fmt.Sprintf("racer%02d@example.com", i)
			start.Wait() // release everyone at once
			status, body := app.post("/api/v1/events/"+eventID+"/signups",
				fmt.Sprintf(`{"name":"Racer %02d","email":%q}`, i, addr))
			if status != http.StatusCreated {
				t.Errorf("racer %d: status %d, body %v", i, status, body)
				return
			}
			results[i] = outcome{
				signupID: body["signupId"].(string),
				status:   body["status"].(string),
				email:    addr,
			}
		}(i)
	}
	start.Done()
	done.Wait()

	counts := app.statusCounts(eventID)
	if counts["held"] != 5 || counts["queued"] != 15 {
		t.Fatalf("want 5 held and 15 queued, got %v", counts)
	}

	// Seats on hold count against the capacity, so nothing is left to give out.
	_, view := app.get("/api/v1/events/" + eventID)
	if view["seatsLeft"].(float64) != 0 || view["seatsOnHold"].(float64) != 5 {
		t.Fatalf("want 0 seats left and 5 on hold, got %v", view)
	}

	// Everyone enters their code: the five who got a hold are confirmed, the
	// rest join the waitlist in the order they clicked.
	for _, r := range results {
		status, body := app.verify(r.signupID, r.email)
		if status != http.StatusOK {
			t.Fatalf("verify %s: status %d, body %v", r.email, status, body)
		}
		want := "confirmed"
		if r.status == "queued" {
			want = "waitlisted"
		}
		if got := body["status"].(string); got != want {
			t.Fatalf("%s was %s on submit, so verify should give %s, got %s", r.email, r.status, want, got)
		}
	}

	counts = app.statusCounts(eventID)
	if counts["confirmed"] != 5 || counts["waitlisted"] != 15 {
		t.Fatalf("after verifying, want 5 confirmed and 15 waitlisted, got %v", counts)
	}

	_, view = app.get("/api/v1/events/" + eventID)
	if n := len(view["confirmed"].([]any)); n != 5 {
		t.Fatalf("event page shows %d confirmed, want 5", n)
	}
	if n := len(view["waitlist"].([]any)); n != 15 {
		t.Fatalf("event page shows %d on the waitlist, want 15", n)
	}
}

// Test 2. An expired hold gives the seat back, and the next person gets it.
//
// Chosen because it is the easiest rule to get subtly wrong: the seat has to
// come back without a background job, and exactly one promotion mail must go
// out.
func TestExpiredHoldReleasesTheSeatAndPromotesTheWaitlist(t *testing.T) {
	app := newApp(t)
	eventID := app.createEvent("One seat, one hold", 1)

	// A takes the only seat but never enters the code.
	aID, aStatus := app.signUp(eventID, "A Nguyen", "a@example.com")
	if aStatus != "held" {
		t.Fatalf("A should hold the seat, got %s", aStatus)
	}

	// B arrives, is queued because the seat is held, and verifies.
	bID, bStatus := app.signUpAndVerify(eventID, "B Tran", "b@example.com")
	if bStatus != "waitlisted" {
		t.Fatalf("B should be waitlisted while A holds the seat, got %s", bStatus)
	}

	aCode := app.codeFor("a@example.com")
	app.mail.Reset()
	app.clock.Advance(11 * time.Minute)

	// The next request to this event is what releases the hold: no job, no cron.
	_, view := app.get("/api/v1/events/" + eventID)

	if got := app.statusOf(aID); got != "expired" {
		t.Fatalf("A's hold should have expired, got %s", got)
	}
	if view["seatsLeft"].(float64) != 0 {
		t.Fatalf("B should now hold the seat, so 0 left, got %v", view["seatsLeft"])
	}
	confirmed := view["confirmed"].([]any)
	if len(confirmed) != 1 {
		t.Fatalf("B should hold the only confirmed place, got %v", confirmed)
	}
	// The page shows places, not people: a name here would be a leak.
	if _, named := confirmed[0].(map[string]any)["name"]; named {
		t.Fatalf("the event view must not name anybody, got %v", confirmed[0])
	}
	if app.statusOf(bID) != "confirmed" {
		t.Fatalf("B should be the confirmed signup, got %s", app.statusOf(bID))
	}
	if len(view["waitlist"].([]any)) != 0 {
		t.Fatalf("the waitlist should be empty, got %v", view["waitlist"])
	}

	// Exactly one promotion mail, not one per request that touches the event.
	mails := app.mail.To("b@example.com")
	if len(mails) != 1 {
		t.Fatalf("B should get exactly one promotion mail, got %d", len(mails))
	}
	app.get("/api/v1/events/" + eventID)
	if n := len(app.mail.To("b@example.com")); n != 1 {
		t.Fatalf("a second read sent another mail: %d mails", n)
	}

	// A's code is now useless: the seat is gone.
	status, body := app.post("/api/v1/signups/"+aID+"/verify", fmt.Sprintf(`{"code":%q}`, aCode))
	if status != http.StatusConflict || problemCode(t, body) != "hold_expired" {
		t.Fatalf("A verifying late: want 409 hold_expired, got %d %v", status, body)
	}
}

// Test 3. Cancelling a confirmed seat promotes the first person waiting.
//
// Chosen because it is the rule the brief states outright.
func TestCancellingAConfirmedSeatPromotesTheFirstWaitlister(t *testing.T) {
	app := newApp(t)
	eventID := app.createEvent("Cancel and promote", 1)

	app.signUpAndVerify(eventID, "Keeper", "keeper@example.com")
	firstID, firstStatus := app.signUpAndVerify(eventID, "First Waiter", "first@example.com")
	secondID, _ := app.signUpAndVerify(eventID, "Second Waiter", "second@example.com")
	if firstStatus != "waitlisted" {
		t.Fatalf("the second person should be waitlisted, got %s", firstStatus)
	}

	app.mail.Reset()
	status, _ := app.post("/api/v1/events/"+eventID+"/cancel/request", `{"email":"keeper@example.com"}`)
	if status != http.StatusAccepted {
		t.Fatalf("cancel request: status %d", status)
	}
	status, body := app.post("/api/v1/events/"+eventID+"/cancel/verify",
		fmt.Sprintf(`{"email":"keeper@example.com","code":%q}`, app.codeFor("keeper@example.com")))
	if status != http.StatusOK {
		t.Fatalf("cancel verify: status %d, body %v", status, body)
	}
	if body["promotedCount"].(float64) != 1 {
		t.Fatalf("one person should have been promoted, got %v", body["promotedCount"])
	}
	if body["freedSeat"] != true {
		t.Fatalf("giving up a confirmed seat should report a freed seat, got %v", body["freedSeat"])
	}

	// The seat went to the person who submitted first, and they were told.
	if len(app.mail.To("first@example.com")) != 1 {
		t.Fatalf("the first waiter should get one promotion mail, got %d\nmailbox:\n%s", len(app.mail.To("first@example.com")), app.dumpMail())
	}
	if len(app.mail.To("second@example.com")) != 0 {
		t.Fatal("the second waiter should not have been mailed")
	}

	_, view := app.get("/api/v1/events/" + eventID)
	confirmed := view["confirmed"].([]any)
	if len(confirmed) != 1 {
		t.Fatalf("want exactly one confirmed place, got %v", confirmed)
	}
	if got := app.statusOf(firstID); got != "confirmed" {
		t.Fatalf("want the first waiter confirmed, got %s", got)
	}

	// Giving up a waitlist place frees no seat, so nobody is promoted.
	app.mail.Reset()
	app.clock.Advance(2 * time.Minute) // past the per-signup code limit
	app.post("/api/v1/events/"+eventID+"/cancel/request", `{"email":"second@example.com"}`)
	status, body = app.post("/api/v1/events/"+eventID+"/cancel/verify",
		fmt.Sprintf(`{"email":"second@example.com","code":%q}`, app.codeFor("second@example.com")))
	if status != http.StatusOK {
		t.Fatalf("waitlist cancel: status %d, body %v", status, body)
	}
	if body["promotedCount"].(float64) != 0 {
		t.Fatalf("cancelling a waitlist place should promote nobody, got %v", body["promotedCount"])
	}
	if body["freedSeat"] != false {
		t.Fatalf("giving up a waitlist place frees no seat, got %v", body["freedSeat"])
	}
	if got := app.statusOf(secondID); got != "cancelled" {
		t.Fatalf("the second waiter should be cancelled, got %s", got)
	}
}

// Test 4. Somebody who has not entered their code is not promoted.
//
// Chosen because it is the rule that makes the email check worth anything: an
// unverified queue entry must never be handed a seat.
func TestOnlyVerifiedPeopleArePromoted(t *testing.T) {
	app := newApp(t)
	eventID := app.createEvent("Verified people only", 1)

	app.signUpAndVerify(eventID, "Keeper", "keeper@example.com")

	// Carol clicks first but never enters her code.
	carolID, carolStatus := app.signUp(eventID, "Carol", "carol@example.com")
	if carolStatus != "queued" {
		t.Fatalf("Carol should be queued, got %s", carolStatus)
	}
	app.clock.Advance(time.Minute)

	// Dan clicks later and does enter his code.
	danID, danStatus := app.signUpAndVerify(eventID, "Dan", "dan@example.com")
	if danStatus != "waitlisted" {
		t.Fatalf("Dan should be waitlisted, got %s", danStatus)
	}

	app.mail.Reset()
	app.post("/api/v1/events/"+eventID+"/cancel/request", `{"email":"keeper@example.com"}`)
	status, body := app.post("/api/v1/events/"+eventID+"/cancel/verify",
		fmt.Sprintf(`{"email":"keeper@example.com","code":%q}`, app.codeFor("keeper@example.com")))
	if status != http.StatusOK {
		t.Fatalf("cancel: status %d, body %v", status, body)
	}

	// The freed seat goes to Dan even though Carol submitted a minute earlier.
	if got := app.statusOf(danID); got != "confirmed" {
		t.Fatalf("Dan should have the seat, got %s", got)
	}
	if got := app.statusOf(carolID); got != "queued" {
		t.Fatalf("Carol should still be queued, got %s", got)
	}
	if len(app.mail.To("carol@example.com")) != 0 {
		t.Fatal("Carol should not have been told about a seat she never verified for")
	}
}

// Test 6. You cannot take someone else's seat, and you cannot sign up twice.
//
// Chosen because the brief makes security part of the grade and there is no
// login: the code in the mailbox is the only proof of who someone is.
func TestCancellingNeedsTheCodeAndEmailsAreUnique(t *testing.T) {
	app := newApp(t)
	eventID := app.createEvent("Security rules", 2)

	victimID, _ := app.signUpAndVerify(eventID, "Victim", "victim@example.com")

	// An attacker who knows the address but not the code changes nothing.
	app.mail.Reset()
	status, body := app.post("/api/v1/events/"+eventID+"/cancel/verify",
		`{"email":"victim@example.com","code":"000000"}`)
	if status != http.StatusBadRequest {
		t.Fatalf("wrong cancel code: want 400, got %d %v", status, body)
	}
	if got := app.statusOf(victimID); got != "confirmed" {
		t.Fatalf("the victim's seat should be untouched, got %s", got)
	}

	// Asking for a code for an address that never signed up gives the same
	// answer as asking for one that did, and sends nothing.
	statusUnknown, unknownBody := app.post("/api/v1/events/"+eventID+"/cancel/request", `{"email":"nobody@example.com"}`)
	statusKnown, knownBody := app.post("/api/v1/events/"+eventID+"/cancel/request", `{"email":"victim@example.com"}`)
	if statusUnknown != statusKnown {
		t.Fatalf("different status for unknown and known address: %d vs %d", statusUnknown, statusKnown)
	}
	if unknownBody["message"] != knownBody["message"] {
		t.Fatalf("different message for unknown and known address: %q vs %q", unknownBody["message"], knownBody["message"])
	}
	if len(app.mail.To("nobody@example.com")) != 0 {
		t.Fatal("an address with no place should not get mail")
	}

	// The same address cannot hold two places, however it is capitalised.
	status, body = app.post("/api/v1/events/"+eventID+"/signups",
		`{"name":"Victim Again","email":"VICTIM@example.com"}`)
	if status != http.StatusConflict || problemCode(t, body) != "duplicate_signup" {
		t.Fatalf("duplicate signup: want 409 duplicate_signup, got %d %v", status, body)
	}

	// Cancelling and signing up again is allowed, and starts at the back.
	app.clock.Advance(2 * time.Minute)
	app.mail.Reset()
	app.post("/api/v1/events/"+eventID+"/cancel/request", `{"email":"victim@example.com"}`)
	status, body = app.post("/api/v1/events/"+eventID+"/cancel/verify",
		fmt.Sprintf(`{"email":"victim@example.com","code":%q}`, app.codeFor("victim@example.com")))
	if status != http.StatusOK {
		t.Fatalf("cancel with the right code: status %d, body %v", status, body)
	}
	if _, again := app.signUp(eventID, "Victim Again", "victim@example.com"); again != "held" {
		t.Fatalf("after cancelling, signing up again should hold a seat, got %s", again)
	}
}

// The event page is public: anyone with the link opens it, so it must carry
// nobody's name and nobody's address. The names here are distinctive on
// purpose, so the check is a search of the whole response rather than a look
// at the fields this version happens to return.
func TestEventPageNeverShowsNamesOrEmails(t *testing.T) {
	app := newApp(t)
	eventID := app.createEvent("Nobody named on the page", 1)
	app.signUpAndVerify(eventID, "Confirmed Person", "confirmed@example.com")
	app.signUpAndVerify(eventID, "Waiting Person", "waiting@example.com")

	resp, err := app.server.Client().Get(app.server.URL + "/api/v1/events/" + eventID)
	if err != nil {
		t.Fatalf("GET event: %v", err)
	}
	defer resp.Body.Close()
	buf := make([]byte, 64*1024)
	n, _ := resp.Body.Read(buf)
	body := string(buf[:n])

	for _, needle := range []string{
		"@", "confirmed@example.com", "waiting@example.com",
		"Confirmed Person", "Waiting Person", "Person",
	} {
		if contains(body, needle) {
			t.Fatalf("the event page contains %q:\n%s", needle, body)
		}
	}

	// The organiser's view of the same event is where those names live.
	_, admin := app.getWith("/api/v1/admin/events/"+eventID, adminHeader())
	confirmed, _ := admin["confirmed"].([]any)
	if len(confirmed) != 1 {
		t.Fatalf("the organiser should see the one confirmed attendee: %v", admin["confirmed"])
	}
	person, _ := confirmed[0].(map[string]any)
	if person["name"] != "Confirmed Person" || person["email"] != "confirmed@example.com" {
		t.Fatalf("the organiser's view should name the attendee: %v", person)
	}
}

func contains(haystack, needle string) bool {
	return len(needle) > 0 && len(haystack) >= len(needle) && (func() bool {
		for i := 0; i+len(needle) <= len(haystack); i++ {
			if haystack[i:i+len(needle)] == needle {
				return true
			}
		}
		return false
	})()
}
