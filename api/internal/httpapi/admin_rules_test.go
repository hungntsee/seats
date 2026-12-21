package httpapi_test

import (
	"fmt"
	"net/http"
	"testing"

	"github.com/hungntsee/seats/api/internal/config"
)

// The organiser's side is the only place that returns names and addresses, so
// the first thing worth testing is that it cannot be read without the token.
func TestAdminRoutesNeedTheToken(t *testing.T) {
	app := newApp(t)
	eventID := app.createEvent("Token guard", 2)

	cases := []struct {
		name   string
		call   func() (int, map[string]any)
		header string
	}{
		{"no header", func() (int, map[string]any) {
			return app.getWith("/api/v1/admin/events")
		}, ""},
		{"wrong token", func() (int, map[string]any) {
			return app.getWith("/api/v1/admin/events", [2]string{"Authorization", "Bearer not-the-right-token"})
		}, ""},
		{"not a bearer", func() (int, map[string]any) {
			return app.getWith("/api/v1/admin/events", [2]string{"Authorization", testAdminToken})
		}, ""},
		{"event detail without the token", func() (int, map[string]any) {
			return app.getWith("/api/v1/admin/events/" + eventID)
		}, ""},
		{"remove without the token", func() (int, map[string]any) {
			return app.del("/api/v1/admin/signups/" + eventID)
		}, ""},
		{"create without the token", func() (int, map[string]any) {
			return app.post("/api/v1/admin/events",
				fmt.Sprintf(`{"title":"Sneaky","startsAt":%q,"capacity":1}`, app.startsAt()))
		}, ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			status, body := c.call()
			if status != http.StatusUnauthorized || problemCode(t, body) != "unauthorized" {
				t.Fatalf("want 401 unauthorized, got %d %v", status, body)
			}
		})
	}

	// And with the token it answers.
	status, body := app.getWith("/api/v1/admin/events", adminHeader())
	if status != http.StatusOK {
		t.Fatalf("with the token the list should answer: %d %v", status, body)
	}
	if _, ok := body["events"].([]any); !ok {
		t.Fatalf("the list should carry events: %v", body)
	}
}

// Removing a confirmed attendee is the organiser doing what a cancellation
// does: the seat goes to the first person waiting, who is emailed once.
func TestRemovingAConfirmedAttendeePromotesTheFirstWaitlister(t *testing.T) {
	app := newApp(t)
	eventID := app.createEvent("Organiser removes someone", 1)

	aID, aStatus := app.signUpAndVerify(eventID, "A", "a@example.com")
	if aStatus != "confirmed" {
		t.Fatalf("A should hold the only seat, got %s", aStatus)
	}
	bID, bStatus := app.signUpAndVerify(eventID, "B", "b@example.com")
	if bStatus != "waitlisted" {
		t.Fatalf("B should be waiting, got %s", bStatus)
	}
	cID, cStatus := app.signUpAndVerify(eventID, "C", "c@example.com")
	if cStatus != "waitlisted" {
		t.Fatalf("C should be waiting, got %s", cStatus)
	}

	app.mail.Reset()
	status, body := app.del("/api/v1/admin/signups/"+aID, adminHeader())
	if status != http.StatusOK {
		t.Fatalf("remove A: status %d, body %v", status, body)
	}
	if body["promotedCount"] != float64(1) {
		t.Fatalf("removing the only confirmed seat should promote exactly one person: %v", body)
	}

	if got := app.statusOf(aID); got != "cancelled" {
		t.Fatalf("A should be cancelled, got %s", got)
	}
	if got := app.statusOf(bID); got != "confirmed" {
		t.Fatalf("B was first in line and should have the seat, got %s", got)
	}
	if got := app.statusOf(cID); got != "waitlisted" {
		t.Fatalf("C should still be waiting, got %s", got)
	}

	// Exactly one promotion mail, to B and nobody else. A is told too, which is
	// a different mail with a different subject.
	promotions := 0
	for _, m := range app.mail.Messages() {
		if m.To == "b@example.com" {
			promotions++
		}
		if m.To == "c@example.com" {
			t.Fatalf("C is still waiting and must not be told they have a seat: %v", m.Subject)
		}
	}
	if promotions != 1 {
		t.Fatalf("B should get exactly one mail, got %d:\n%s", promotions, app.dumpMail())
	}
	if len(app.mail.To("a@example.com")) != 1 {
		t.Fatalf("the person removed should be told once:\n%s", app.dumpMail())
	}

	// Removing someone twice is a conflict, not a second free seat.
	status, body = app.del("/api/v1/admin/signups/"+aID, adminHeader())
	if status != http.StatusConflict || problemCode(t, body) != "already_removed" {
		t.Fatalf("want 409 already_removed, got %d %v", status, body)
	}
}

// The ticket screen polls GET /signups/{id}. When someone ahead gives up, the
// number it shows has to come down by one.
func TestSignupViewFollowsTheQueue(t *testing.T) {
	app := newApp(t)
	eventID := app.createEvent("Queue moves", 1)

	app.signUpAndVerify(eventID, "Holder", "holder@example.com")
	firstID, _ := app.signUpAndVerify(eventID, "First", "first@example.com")
	secondID, _ := app.signUpAndVerify(eventID, "Second", "second@example.com")

	status, body := app.get("/api/v1/signups/" + secondID)
	if status != http.StatusOK {
		t.Fatalf("read own place: status %d, body %v", status, body)
	}
	if body["status"] != "waitlisted" || body["waitlistPosition"] != float64(2) {
		t.Fatalf("Second should be number 2 in the queue: %v", body)
	}
	// Reading your own place must not hand you anybody's details, your own
	// included: the id is all the holder has, and all it buys is a position.
	for _, field := range []string{"name", "email", "attendees", "confirmed", "waitlist"} {
		if _, found := body[field]; found {
			t.Fatalf("%s must not appear in a signup view: %v", field, body)
		}
	}

	// The person in front cancels with their code.
	app.post("/api/v1/events/"+eventID+"/cancel/request", `{"email":"first@example.com"}`)
	code := app.codeFor("first@example.com")
	cancelStatus, cancelBody := app.post("/api/v1/events/"+eventID+"/cancel/verify",
		fmt.Sprintf(`{"email":"first@example.com","code":%q}`, code))
	if cancelStatus != http.StatusOK {
		t.Fatalf("First cancels: status %d, body %v", cancelStatus, cancelBody)
	}
	if got := app.statusOf(firstID); got != "cancelled" {
		t.Fatalf("First should be cancelled, got %s", got)
	}

	_, body = app.get("/api/v1/signups/" + secondID)
	if body["waitlistPosition"] != float64(1) {
		t.Fatalf("with the person ahead gone, Second should be number 1: %v", body)
	}
}

// Demo mode is the one thing that could leak a code into a response, so the
// field is tested in both directions.
func TestDemoCodeOnlyAppearsWhenAskedFor(t *testing.T) {
	t.Run("off by default", func(t *testing.T) {
		app := newApp(t)
		eventID := app.createEvent("No demo codes", 1)
		_, body := app.post("/api/v1/events/"+eventID+"/signups",
			`{"name":"Quiet","email":"quiet@example.com"}`)
		if _, found := body["demoCode"]; found {
			t.Fatalf("a normal deployment must never return the code: %v", body)
		}
		// The code still exists; it is only in the mail.
		if app.codeFor("quiet@example.com") == "" {
			t.Fatal("the code should still be emailed")
		}
	})

	t.Run("on when configured", func(t *testing.T) {
		app := newApp(t, func(c *config.Config) { c.DemoShowCodes = true })
		eventID := app.createEvent("Demo codes", 1)
		signupID, body := app.post("/api/v1/events/"+eventID+"/signups",
			`{"name":"Loud","email":"loud@example.com"}`)
		_ = signupID
		shown, _ := body["demoCode"].(string)
		if shown == "" {
			t.Fatalf("demo mode should return the code: %v", body)
		}
		if mailed := app.codeFor("loud@example.com"); mailed != shown {
			t.Fatalf("the code on screen (%s) and the code in the mail (%s) must be the same", shown, mailed)
		}
		// And it is a code that works.
		id := body["signupId"].(string)
		status, out := app.post("/api/v1/signups/"+id+"/verify", fmt.Sprintf(`{"code":%q}`, shown))
		if status != http.StatusOK || out["status"] != "confirmed" {
			t.Fatalf("the demo code should confirm the seat: %d %v", status, out)
		}
	})
}

// An event with an age limit asks for an age and turns away anyone under it.
func TestAgeLimit(t *testing.T) {
	app := newApp(t)
	limited := app.createEventWith(fmt.Sprintf(
		`{"title":"Eighteen and over","startsAt":%q,"capacity":5,"minAge":18}`, app.startsAt()))

	// The limit is public: the page has to know whether to ask.
	_, view := app.get("/api/v1/events/" + limited)
	if view["minAge"] != float64(18) {
		t.Fatalf("the event page should carry the age limit: %v", view)
	}

	t.Run("no age given", func(t *testing.T) {
		status, body := app.post("/api/v1/events/"+limited+"/signups",
			`{"name":"Nameless Age","email":"noage@example.com"}`)
		if status != http.StatusBadRequest || problemCode(t, body) != "validation_failed" {
			t.Fatalf("want 400 validation_failed, got %d %v", status, body)
		}
		fields, _ := body["errors"].(map[string]any)
		if _, ok := fields["age"]; !ok {
			t.Fatalf("age should be the field reported: %v", body)
		}
	})

	t.Run("under age", func(t *testing.T) {
		status, body := app.post("/api/v1/events/"+limited+"/signups",
			`{"name":"Too Young","email":"young@example.com","age":17}`)
		if status != http.StatusBadRequest || problemCode(t, body) != "validation_failed" {
			t.Fatalf("want 400 validation_failed, got %d %v", status, body)
		}
		fields, _ := body["errors"].(map[string]any)
		if got, _ := fields["age"].(string); got != "This event is for ages 18 and over." {
			t.Fatalf("the message should name the limit, got %q", got)
		}
		if len(app.mail.To("young@example.com")) != 0 {
			t.Fatal("a rejected signup must not send a code")
		}
	})

	t.Run("of age", func(t *testing.T) {
		signupID, status := app.signUpWith(limited,
			`{"name":"Old Enough","email":"ok@example.com","age":21}`)
		if status != "held" {
			t.Fatalf("an of-age signup should hold a seat, got %s", status)
		}

		// The age is the organiser's to see, and nobody else's: it is on the
		// admin view and not on the page anyone with the link can open.
		_, view := app.getWith("/api/v1/admin/events/"+limited, adminHeader())
		held, _ := view["held"].([]any)
		if len(held) != 1 {
			t.Fatalf("the organiser should see the held seat: %v", view["held"])
		}
		person, _ := held[0].(map[string]any)
		if person["signupId"] != signupID {
			t.Fatalf("the held row should be the signup just made: %v", person)
		}
		if person["age"] != float64(21) {
			t.Fatalf("the organiser should see the age that was entered: %v", person["age"])
		}

		_, public := app.get("/api/v1/events/" + limited)
		if _, found := public["held"]; found {
			t.Fatalf("the public view must not list held places by person: %v", public)
		}
	})

	t.Run("no limit ignores an age", func(t *testing.T) {
		open := app.createEvent("Anyone welcome", 5)
		_, view := app.get("/api/v1/events/" + open)
		if view["minAge"] != nil {
			t.Fatalf("an event with no limit should report none: %v", view["minAge"])
		}
		_, status := app.signUpWith(open, `{"name":"Any Age","email":"any@example.com","age":9}`)
		if status != "held" {
			t.Fatalf("an event with no limit should take the signup, got %s", status)
		}
		// Nothing is stored, so nothing can leak later.
		_, admin := app.getWith("/api/v1/admin/events/"+open, adminHeader())
		held, _ := admin["held"].([]any)
		person, _ := held[0].(map[string]any)
		if _, found := person["age"]; found {
			t.Fatalf("an event that never asked should store no age: %v", person)
		}
	})
}
