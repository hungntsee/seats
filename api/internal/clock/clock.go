// Package clock provides the time source used by the whole API.
//
// Nothing in this codebase calls time.Now() directly: the seat rules depend on
// expiry, so tests need to move time forward without sleeping.
package clock

import (
	"sync"
	"time"
)

// Clock is the time source. Production uses System; tests use Fake.
type Clock interface {
	Now() time.Time
}

// System reads the machine clock.
type System struct{}

func (System) Now() time.Time { return time.Now().UTC() }

// Fake is a clock the tests move by hand.
type Fake struct {
	mu  sync.Mutex
	now time.Time
}

func NewFake(t time.Time) *Fake { return &Fake{now: t.UTC()} }

func (f *Fake) Now() time.Time {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.now
}

// Advance moves the clock forward.
func (f *Fake) Advance(d time.Duration) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.now = f.now.Add(d)
}
