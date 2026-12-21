// Package otp creates and checks the 6-digit codes sent by mail.
//
// Codes are never stored in the clear: the database keeps an HMAC-SHA256 of the
// code under a server secret, and comparison is constant time.
package otp

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"fmt"
	"math/big"
	"time"
)

// bigMillion bounds Generate to six digits (000000-999999).
var bigMillion = big.NewInt(1_000_000)

// Purpose separates a signup code from a cancel code: one cannot be used for
// the other.
type Purpose string

const (
	PurposeSignup Purpose = "signup"
	PurposeCancel Purpose = "cancel"
)

// Result is the outcome of checking a submitted code.
type Result int

const (
	// Valid means the code matched and may be consumed.
	Valid Result = iota
	// Wrong means the code did not match; the attempt has been counted.
	Wrong
	// Expired means the code is older than the time to live.
	Expired
	// Consumed means this code was already used.
	Consumed
	// Locked means too many wrong attempts; the caller must release the seat.
	Locked
)

// Code is the stored state of one code, as read from otp_codes.
type Code struct {
	Hash       []byte
	ExpiresAt  time.Time
	Attempts   int
	SentAt     time.Time
	ConsumedAt *time.Time
}

// Service holds the signing key and the limits.
type Service struct {
	secret      []byte
	ttl         time.Duration
	maxAttempts int
	resendEvery time.Duration
}

func NewService(secret []byte, ttl time.Duration, maxAttempts int, resendEvery time.Duration) *Service {
	return &Service{secret: secret, ttl: ttl, maxAttempts: maxAttempts, resendEvery: resendEvery}
}

func (s *Service) TTL() time.Duration         { return s.ttl }
func (s *Service) MaxAttempts() int           { return s.maxAttempts }
func (s *Service) ResendEvery() time.Duration { return s.resendEvery }

// Generate returns a uniformly random 6-digit code. crypto/rand is used rather
// than math/rand so codes cannot be predicted from earlier ones.
func (s *Service) Generate() (string, error) {
	n, err := rand.Int(rand.Reader, bigMillion)
	if err != nil {
		return "", fmt.Errorf("generate code: %w", err)
	}
	return fmt.Sprintf("%06d", n.Int64()), nil
}

// Hash is what gets stored. Keyed with the server secret, so a leaked database
// alone does not let anyone verify or forge a code.
func (s *Service) Hash(code string) []byte {
	mac := hmac.New(sha256.New, s.secret)
	mac.Write([]byte(code))
	return mac.Sum(nil)
}

// Check reports what to do with a submitted code. It does not mutate anything:
// the caller records the attempt or consumes the code inside its transaction.
func (s *Service) Check(c Code, submitted string, now time.Time) Result {
	if c.ConsumedAt != nil {
		return Consumed
	}
	if c.Attempts >= s.maxAttempts {
		return Locked
	}
	if !now.Before(c.ExpiresAt) {
		return Expired
	}
	if subtle.ConstantTimeCompare(c.Hash, s.Hash(submitted)) != 1 {
		if c.Attempts+1 >= s.maxAttempts {
			return Locked
		}
		return Wrong
	}
	return Valid
}

// AttemptsLeft is reported to the user so they know when the seat is about to
// be released.
func (s *Service) AttemptsLeft(c Code) int {
	left := s.maxAttempts - c.Attempts
	if left < 0 {
		return 0
	}
	return left
}

// CanResend rate-limits new codes for one signup. A resend never extends the
// hold or the code's own expiry window, so asking again cannot buy time.
func (s *Service) CanResend(lastSentAt time.Time, now time.Time) bool {
	return !now.Before(lastSentAt.Add(s.resendEvery))
}
