package acceptance

import (
	"testing"
	"time"

	"ratelimit"
)

func TestM2RefillRate(t *testing.T) {
	c := newFakeClock()
	l := mustNew(t, 4, 2, c) // 2 tokens per second
	mustAllow(t, l, "a", 4, true)
	mustAllow(t, l, "a", 1, false)
	c.Advance(250 * time.Millisecond) // 0.5 token: not enough
	mustAllow(t, l, "a", 1, false)
	c.Advance(250 * time.Millisecond) // 1.0 token in total
	mustAllow(t, l, "a", 1, true)
	mustAllow(t, l, "a", 1, false)
}

func TestM2RefillFractionalAccumulates(t *testing.T) {
	c := newFakeClock()
	l := mustNew(t, 10, 0.5, c) // one token every 2 seconds
	mustAllow(t, l, "a", 10, true)
	c.Advance(time.Second)
	mustAllow(t, l, "a", 1, false) // 0.5 tokens
	c.Advance(time.Second)
	mustAllow(t, l, "a", 1, true) // 1.0 token
	c.Advance(6 * time.Second)    // 3 tokens
	mustAllow(t, l, "a", 3, true)
	mustAllow(t, l, "a", 1, false)
}

func TestM2CapacityCapsRefill(t *testing.T) {
	c := newFakeClock()
	l := mustNew(t, 3, 1, c)
	mustAllow(t, l, "a", 3, true)
	c.Advance(time.Hour) // would be 3600 tokens, capped at 3
	mustAllow(t, l, "a", 3, true)
	mustAllow(t, l, "a", 1, false)
}

func TestM2CapCheckedAfterRefillNotBefore(t *testing.T) {
	c := newFakeClock()
	l := mustNew(t, 2, 1, c)
	mustAllow(t, l, "a", 2, true)
	c.Advance(10 * time.Second) // capped at 2
	mustAllow(t, l, "a", 1, true)
	c.Advance(1 * time.Second) // 1 token: capacity 2 is not exceeded
	mustAllow(t, l, "a", 2, true)
	mustAllow(t, l, "a", 1, false)
}

func TestM2ClockStillNoChange(t *testing.T) {
	c := newFakeClock()
	l := mustNew(t, 2, 1, c)
	mustAllow(t, l, "a", 2, true)
	// No time passes between calls: nothing is refilled.
	mustAllow(t, l, "a", 1, false)
	mustAllow(t, l, "a", 1, false)
}

func TestM2ClockGoesBackwards(t *testing.T) {
	c := newFakeClock()
	l := mustNew(t, 2, 2, c)
	mustAllow(t, l, "a", 2, true) // last refill at t0
	c.Advance(-time.Second)       // clock now t0-1s: no tokens added
	mustAllow(t, l, "a", 1, false)
	// last stayed at t0, so from t0 the bucket is credited with the forward time only.
	c.Advance(time.Second + 500*time.Millisecond) // now t0+500ms: 1 token
	mustAllow(t, l, "a", 1, true)
	mustAllow(t, l, "a", 1, false)
}

func TestM2KeysRefillIndependently(t *testing.T) {
	c := newFakeClock()
	l := mustNew(t, 1, 1, c)
	mustAllow(t, l, "a", 1, true)
	c.Advance(500 * time.Millisecond)
	mustAllow(t, l, "b", 1, true) // b is new: full, unaffected by a
	c.Advance(500 * time.Millisecond)
	mustAllow(t, l, "a", 1, true) // a has refilled to 1
	mustAllow(t, l, "b", 1, false)
}

func TestM2LazyRefillAcrossManyCalls(t *testing.T) {
	c := newFakeClock()
	l := mustNew(t, 5, 1, c)
	mustAllow(t, l, "a", 5, true)
	// Each call sees one new token; refill is measured from the previous call.
	for i := 0; i < 5; i++ {
		c.Advance(time.Second)
		mustAllow(t, l, "a", 1, true)
		mustAllow(t, l, "a", 1, false)
	}
}

var _ = ratelimit.ErrInvalidRate
