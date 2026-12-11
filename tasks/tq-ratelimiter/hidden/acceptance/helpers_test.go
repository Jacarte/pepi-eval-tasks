package acceptance

import (
	"testing"
	"time"

	"ratelimit"
)

// fakeClock is a manually advanced clock.
type fakeClock struct{ now time.Time }

func newFakeClock() *fakeClock {
	return &fakeClock{now: time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)}
}

func (c *fakeClock) Now() time.Time          { return c.now }
func (c *fakeClock) Advance(d time.Duration) { c.now = c.now.Add(d) }

func mustNew(t *testing.T, capacity int, rate float64, c *fakeClock) *ratelimit.Limiter {
	t.Helper()
	l, err := ratelimit.New(capacity, rate, c.Now)
	if err != nil {
		t.Fatalf("New(%d, %v): %v", capacity, rate, err)
	}
	return l
}

func mustAllow(t *testing.T, l *ratelimit.Limiter, key string, n int, want bool) {
	t.Helper()
	got, err := l.Allow(key, n)
	if err != nil {
		t.Fatalf("Allow(%q, %d): unexpected error %v", key, n, err)
	}
	if got != want {
		t.Fatalf("Allow(%q, %d) = %v, want %v", key, n, got, want)
	}
}
