// Package id makes the UUIDv4 primary keys.
//
// A 20-line generator keeps the dependency list short; crypto/rand means ids
// are not guessable, which matters because a signup id is what the verify
// endpoint takes.
package id

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"regexp"
)

var pattern = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)

// New returns a random UUIDv4 in the usual dashed form.
func New() (string, error) {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", fmt.Errorf("random id: %w", err)
	}
	b[6] = (b[6] & 0x0f) | 0x40 // version 4
	b[8] = (b[8] & 0x3f) | 0x80 // variant 10
	h := hex.EncodeToString(b[:])
	return h[0:8] + "-" + h[8:12] + "-" + h[12:16] + "-" + h[16:20] + "-" + h[20:32], nil
}

// MustNew is for startup paths such as seeding.
func MustNew() string {
	v, err := New()
	if err != nil {
		panic(err)
	}
	return v
}

// IsUUID reports whether a path parameter looks like a UUID, so a bad id gives
// 404 rather than a database error.
func IsUUID(v string) bool { return pattern.MatchString(v) }
