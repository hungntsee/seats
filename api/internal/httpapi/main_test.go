package httpapi_test

// The integration tests run against a real PostgreSQL, started by
// `make test` (docker compose up -d db) or any database given in
// TEST_DATABASE_URL.
//
// They do not use an in-memory or sqlite stand-in on purpose. Every rule worth
// testing here (two people racing for the last seat, holds expiring, promotion
// order) depends on transactions, SELECT ... FOR UPDATE and a partial unique
// index. A fake database has none of those, so those tests would pass while the
// real thing oversells seats.

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/hungntsee/seats/api/internal/clock"
	"github.com/hungntsee/seats/api/internal/config"
	"github.com/hungntsee/seats/api/internal/email"
	"github.com/hungntsee/seats/api/internal/httpapi"
	"github.com/hungntsee/seats/api/internal/otp"
	"github.com/hungntsee/seats/api/internal/seats"
	"github.com/hungntsee/seats/api/internal/store"
)

// testAdminToken stands in for the organiser's token from the environment.
const testAdminToken = "integration-test-admin-token"

var (
	testPool   *pgxpool.Pool
	testDBURL  string
	quietLog   = slog.New(slog.NewTextHandler(io.Discard, nil))
	skipReason = "TEST_DATABASE_URL is not set. Run `make test`, or set it to a PostgreSQL the tests may write to."
)

func TestMain(m *testing.M) {
	testDBURL = os.Getenv("TEST_DATABASE_URL")
	if testDBURL == "" {
		fmt.Fprintln(os.Stderr, "integration tests skipped:", skipReason)
		os.Exit(m.Run())
	}

	ctx := context.Background()
	pool, err := store.Open(ctx, testDBURL)
	if err != nil {
		fmt.Fprintln(os.Stderr, "cannot open test database:", err)
		os.Exit(1)
	}
	if err := store.WaitReady(ctx, pool, 30*time.Second, quietLog); err != nil {
		fmt.Fprintln(os.Stderr, "test database not ready:", err)
		os.Exit(1)
	}
	if err := store.Migrate(ctx, pool, quietLog); err != nil {
		fmt.Fprintln(os.Stderr, "cannot migrate test database:", err)
		os.Exit(1)
	}
	testPool = pool

	code := m.Run()
	pool.Close()
	os.Exit(code)
}

// app is one API instance with a clock the test controls and a mailbox the
// test can read.
type app struct {
	t      *testing.T
	server *httptest.Server
	clock  *clock.Fake
	mail   *email.Recorder
	pool   *pgxpool.Pool
}

// newApp starts the real router over the real database. Each test gets its own
// instance, so the in-memory rate limiter in one test cannot affect another.
func newApp(t *testing.T, opts ...func(*config.Config)) *app {
	t.Helper()
	if testPool == nil {
		t.Skip(skipReason)
	}

	cfg := config.Config{
		OTPSecret:   []byte("integration-test-secret-key"),
		AdminToken:  testAdminToken,
		HoldTTL:     10 * time.Minute,
		OTPTTL:      10 * time.Minute,
		MaxAttempts: 5,
		ResendEvery: time.Minute,
		RateLimit:   0, // off unless a test asks for it
		RateWindow:  10 * time.Minute,
	}
	for _, o := range opts {
		o(&cfg)
	}

	fake := clock.NewFake(time.Date(2026, 6, 1, 9, 0, 0, 0, time.UTC))
	recorder := email.NewRecorder()
	otpService := otp.NewService(cfg.OTPSecret, cfg.OTPTTL, cfg.MaxAttempts, cfg.ResendEvery)
	service := seats.NewService(testPool, otpService, recorder, fake, cfg.HoldTTL, cfg.DemoShowCodes, quietLog)
	server := httptest.NewServer(httpapi.NewServer(service, testPool, fake, cfg, quietLog).Handler())
	t.Cleanup(server.Close)

	return &app{t: t, server: server, clock: fake, mail: recorder, pool: testPool}
}

// post sends a JSON body and returns the status and the decoded response.
func (a *app) post(path, body string, headers ...[2]string) (int, map[string]any) {
	a.t.Helper()
	req, err := http.NewRequest(http.MethodPost, a.server.URL+path, strings.NewReader(body))
	if err != nil {
		a.t.Fatalf("build request: %v", err)
	}
	req.Header.Set("Content-Type", "application/json")
	for _, h := range headers {
		req.Header.Set(h[0], h[1])
	}
	resp, err := a.server.Client().Do(req)
	if err != nil {
		a.t.Fatalf("POST %s: %v", path, err)
	}
	defer resp.Body.Close()
	return resp.StatusCode, decode(a.t, resp)
}

func (a *app) get(path string) (int, map[string]any) {
	a.t.Helper()
	resp, err := a.server.Client().Get(a.server.URL + path)
	if err != nil {
		a.t.Fatalf("GET %s: %v", path, err)
	}
	defer resp.Body.Close()
	return resp.StatusCode, decode(a.t, resp)
}

// createEvent makes an event with the given capacity and returns its id. Only
// the organiser can do this now, so it goes through the admin route.
func (a *app) createEvent(title string, capacity int) string {
	a.t.Helper()
	return a.createEventWith(fmt.Sprintf(`{"title":%q,"startsAt":%q,"capacity":%d}`,
		title, a.startsAt(), capacity))
}

// createEventWith takes the whole body, for the tests that need an age limit.
func (a *app) createEventWith(body string) string {
	a.t.Helper()
	status, out := a.post("/api/v1/admin/events", body, adminHeader())
	if status != http.StatusCreated {
		a.t.Fatalf("create event: status %d, body %v", status, out)
	}
	return out["id"].(string)
}

// startsAt is a start time comfortably in the test clock's future.
func (a *app) startsAt() string {
	return a.clock.Now().Add(72 * time.Hour).Format(time.RFC3339)
}

// adminHeader is the organiser's bearer token.
func adminHeader() [2]string {
	return [2]string{"Authorization", "Bearer " + testAdminToken}
}

// getWith is a GET that can carry headers, used for the admin routes.
func (a *app) getWith(path string, headers ...[2]string) (int, map[string]any) {
	a.t.Helper()
	req, err := http.NewRequest(http.MethodGet, a.server.URL+path, nil)
	if err != nil {
		a.t.Fatalf("build request: %v", err)
	}
	for _, h := range headers {
		req.Header.Set(h[0], h[1])
	}
	resp, err := a.server.Client().Do(req)
	if err != nil {
		a.t.Fatalf("GET %s: %v", path, err)
	}
	defer resp.Body.Close()
	return resp.StatusCode, decode(a.t, resp)
}

// del sends a DELETE, used for removing someone as the organiser.
func (a *app) del(path string, headers ...[2]string) (int, map[string]any) {
	a.t.Helper()
	req, err := http.NewRequest(http.MethodDelete, a.server.URL+path, nil)
	if err != nil {
		a.t.Fatalf("build request: %v", err)
	}
	for _, h := range headers {
		req.Header.Set(h[0], h[1])
	}
	resp, err := a.server.Client().Do(req)
	if err != nil {
		a.t.Fatalf("DELETE %s: %v", path, err)
	}
	defer resp.Body.Close()
	return resp.StatusCode, decode(a.t, resp)
}

// signUp clicks sign up and returns the signup id and its status.
func (a *app) signUp(eventID, name, addr string) (string, string) {
	a.t.Helper()
	status, body := a.post("/api/v1/events/"+eventID+"/signups",
		fmt.Sprintf(`{"name":%q,"email":%q}`, name, addr))
	if status != http.StatusCreated {
		a.t.Fatalf("signup %s: status %d, body %v", addr, status, body)
	}
	return body["signupId"].(string), body["status"].(string)
}

// signUpWith takes the whole body, for the events that ask for an age.
func (a *app) signUpWith(eventID, body string) (string, string) {
	a.t.Helper()
	status, out := a.post("/api/v1/events/"+eventID+"/signups", body)
	if status != http.StatusCreated {
		a.t.Fatalf("signup: status %d, body %v", status, out)
	}
	return out["signupId"].(string), out["status"].(string)
}

// codeFor reads the newest code out of the mail sent to an address, the way a
// person would read it out of their inbox.
func (a *app) codeFor(addr string) string {
	a.t.Helper()
	messages := a.mail.To(addr)
	if len(messages) == 0 {
		a.t.Fatalf("no mail was sent to %s", addr)
	}
	last := messages[len(messages)-1]
	code := extractCode(last.Body)
	if code == "" {
		a.t.Fatalf("no 6-digit code in the mail to %s:\n%s", addr, last.Body)
	}
	return code
}

// verify enters the code from the mailbox.
func (a *app) verify(signupID, addr string) (int, map[string]any) {
	a.t.Helper()
	return a.post("/api/v1/signups/"+signupID+"/verify", fmt.Sprintf(`{"code":%q}`, a.codeFor(addr)))
}

// signUpAndVerify is the whole two-step flow for one person.
func (a *app) signUpAndVerify(eventID, name, addr string) (string, string) {
	a.t.Helper()
	signupID, _ := a.signUp(eventID, name, addr)
	status, body := a.verify(signupID, addr)
	if status != http.StatusOK {
		a.t.Fatalf("verify %s: status %d, body %v", addr, status, body)
	}
	return signupID, body["status"].(string)
}

// statusOf reads a signup's status straight from the database, for the cases
// where no endpoint exposes it.
func (a *app) statusOf(signupID string) string {
	a.t.Helper()
	var status string
	if err := a.pool.QueryRow(context.Background(),
		`SELECT status FROM signups WHERE id = $1::uuid`, signupID).Scan(&status); err != nil {
		a.t.Fatalf("read status of %s: %v", signupID, err)
	}
	return status
}

func (a *app) statusCounts(eventID string) map[string]int {
	a.t.Helper()
	rows, err := a.pool.Query(context.Background(),
		`SELECT status, count(*) FROM signups WHERE event_id = $1::uuid GROUP BY status`, eventID)
	if err != nil {
		a.t.Fatalf("count statuses: %v", err)
	}
	defer rows.Close()
	out := map[string]int{}
	for rows.Next() {
		var status string
		var n int
		if err := rows.Scan(&status, &n); err != nil {
			a.t.Fatalf("scan status count: %v", err)
		}
		out[status] = n
	}
	return out
}
