package otp_test

import (
	"testing"
	"time"

	"github.com/hungntsee/seats/api/internal/otp"
)

const secret = "test-secret-at-least-16-chars"

func newService() *otp.Service {
	return otp.NewService([]byte(secret), 10*time.Minute, 5, time.Minute)
}

func TestGenerateIsSixDigits(t *testing.T) {
	s := newService()
	seen := map[string]bool{}
	for i := 0; i < 200; i++ {
		code, err := s.Generate()
		if err != nil {
			t.Fatalf("generate: %v", err)
		}
		if len(code) != 6 {
			t.Fatalf("code %q is not 6 characters", code)
		}
		for _, r := range code {
			if r < '0' || r > '9' {
				t.Fatalf("code %q is not all digits", code)
			}
		}
		seen[code] = true
	}
	// 200 draws from a million should not collapse onto a handful of values.
	if len(seen) < 150 {
		t.Fatalf("only %d distinct codes in 200 draws, generator looks broken", len(seen))
	}
}

func TestHashIsNotTheCodeAndIsKeyed(t *testing.T) {
	s := newService()
	h := s.Hash("123456")
	if string(h) == "123456" || len(h) != 32 {
		t.Fatalf("hash looks wrong: %x", h)
	}
	other := otp.NewService([]byte("a-completely-different-secret"), 10*time.Minute, 5, time.Minute)
	if string(other.Hash("123456")) == string(h) {
		t.Fatal("hash does not depend on the server secret")
	}
}

func TestWrongCodeFiveTimesLocksAndReleasesTheSeat(t *testing.T) {
	s := newService()
	now := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)
	code := otp.Code{Hash: s.Hash("123456"), ExpiresAt: now.Add(10 * time.Minute), SentAt: now}

	// Attempts 1 to 4 are wrong but survivable.
	for i := 0; i < 4; i++ {
		code.Attempts = i
		if got := s.Check(code, "000000", now); got != otp.Wrong {
			t.Fatalf("attempt %d: want Wrong, got %v", i+1, got)
		}
	}
	// The fifth wrong attempt locks the code, which releases the held seat.
	code.Attempts = 4
	if got := s.Check(code, "000000", now); got != otp.Locked {
		t.Fatalf("fifth wrong attempt: want Locked, got %v", got)
	}
	// Even the right code is refused once locked.
	code.Attempts = 5
	if got := s.Check(code, "123456", now); got != otp.Locked {
		t.Fatalf("right code after lock: want Locked, got %v", got)
	}
}

func TestCodeOlderThanTenMinutesIsRejected(t *testing.T) {
	s := newService()
	now := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)
	code := otp.Code{Hash: s.Hash("123456"), ExpiresAt: now.Add(10 * time.Minute), SentAt: now}

	if got := s.Check(code, "123456", now.Add(9*time.Minute+59*time.Second)); got != otp.Valid {
		t.Fatalf("just inside the window: want Valid, got %v", got)
	}
	if got := s.Check(code, "123456", now.Add(10*time.Minute)); got != otp.Expired {
		t.Fatalf("exactly at expiry: want Expired, got %v", got)
	}
	if got := s.Check(code, "123456", now.Add(11*time.Minute)); got != otp.Expired {
		t.Fatalf("past expiry: want Expired, got %v", got)
	}
}

func TestUsedCodeCannotBeUsedAgain(t *testing.T) {
	s := newService()
	now := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)
	used := now.Add(time.Minute)
	code := otp.Code{Hash: s.Hash("123456"), ExpiresAt: now.Add(10 * time.Minute), SentAt: now, ConsumedAt: &used}

	if got := s.Check(code, "123456", now.Add(2*time.Minute)); got != otp.Consumed {
		t.Fatalf("replayed code: want Consumed, got %v", got)
	}
}

func TestResendIsLimitedToOncePerMinute(t *testing.T) {
	s := newService()
	sent := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)

	if s.CanResend(sent, sent.Add(59*time.Second)) {
		t.Fatal("resend allowed before the minute is up")
	}
	if !s.CanResend(sent, sent.Add(time.Minute)) {
		t.Fatal("resend refused after a full minute")
	}
}
