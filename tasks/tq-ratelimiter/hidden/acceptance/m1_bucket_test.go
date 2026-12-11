package acceptance

import (
	"errors"
	"math"
	"testing"

	"ratelimit"
)

func TestM1NewValidation(t *testing.T) {
	c := newFakeClock()
	if _, err := ratelimit.New(0, 1, c.Now); !errors.Is(err, ratelimit.ErrInvalidCapacity) {
		t.Fatalf("capacity 0: %v", err)
	}
	if _, err := ratelimit.New(-3, 1, c.Now); !errors.Is(err, ratelimit.ErrInvalidCapacity) {
		t.Fatalf("capacity -3: %v", err)
	}
	if _, err := ratelimit.New(1, 1, c.Now); err != nil {
		t.Fatalf("capacity 1 rejected: %v", err)
	}
	for _, r := range []float64{0, -1, math.NaN(), math.Inf(1), math.Inf(-1)} {
		if _, err := ratelimit.New(5, r, c.Now); !errors.Is(err, ratelimit.ErrInvalidRate) {
			t.Fatalf("rate %v: %v", r, err)
		}
	}
	if _, err := ratelimit.New(5, 0.0001, c.Now); err != nil {
		t.Fatalf("tiny positive rate rejected: %v", err)
	}
	if _, err := ratelimit.New(5, 1, nil); !errors.Is(err, ratelimit.ErrNilClock) {
		t.Fatalf("nil clock: %v", err)
	}
	// Argument order: capacity is reported before rate, rate before clock.
	if _, err := ratelimit.New(0, 0, nil); !errors.Is(err, ratelimit.ErrInvalidCapacity) {
		t.Fatalf("all invalid: want capacity error first, got %v", err)
	}
	if _, err := ratelimit.New(5, 0, nil); !errors.Is(err, ratelimit.ErrInvalidRate) {
		t.Fatalf("rate and clock invalid: want rate error first, got %v", err)
	}
}

func TestM1FullBucketAndExhaustion(t *testing.T) {
	c := newFakeClock()
	l := mustNew(t, 3, 1, c)
	// A new key starts full: exactly capacity single tokens are admitted.
	mustAllow(t, l, "a", 1, true)
	mustAllow(t, l, "a", 1, true)
	mustAllow(t, l, "a", 1, true)
	mustAllow(t, l, "a", 1, false)
	// Denials do not change anything, and the time does not move, so still denied.
	mustAllow(t, l, "a", 1, false)
}

func TestM1ExactRemainingIsAdmitted(t *testing.T) {
	c := newFakeClock()
	l := mustNew(t, 10, 1, c)
	mustAllow(t, l, "a", 7, true)  // 3 left
	mustAllow(t, l, "a", 4, false) // more than left: denied
	mustAllow(t, l, "a", 3, true)  // exactly what is left: admitted
	mustAllow(t, l, "a", 1, false)
}

func TestM1CostEqualToCapacity(t *testing.T) {
	c := newFakeClock()
	l := mustNew(t, 4, 1, c)
	mustAllow(t, l, "a", 4, true)
	mustAllow(t, l, "a", 4, false)
	c.Advance(3 * 1e9) // 3 tokens refilled, still not 4
	mustAllow(t, l, "a", 4, false)
	c.Advance(1e9)
	mustAllow(t, l, "a", 4, true)
}

func TestM1DeniedRequestConsumesNothing(t *testing.T) {
	c := newFakeClock()
	l := mustNew(t, 5, 1, c)
	mustAllow(t, l, "a", 5, true)
	mustAllow(t, l, "a", 2, false)
	mustAllow(t, l, "a", 2, false)
	c.Advance(2e9) // 2 tokens: a denied cost of 2 must not have consumed any
	mustAllow(t, l, "a", 2, true)
}

func TestM1CostErrors(t *testing.T) {
	c := newFakeClock()
	l := mustNew(t, 5, 1, c)
	for _, n := range []int{0, -1, -100} {
		ok, err := l.Allow("a", n)
		if ok || !errors.Is(err, ratelimit.ErrInvalidCost) {
			t.Fatalf("Allow cost %d = (%v, %v), want (false, ErrInvalidCost)", n, ok, err)
		}
	}
	for _, n := range []int{6, 100} {
		ok, err := l.Allow("a", n)
		if ok || !errors.Is(err, ratelimit.ErrCostExceedsCapacity) {
			t.Fatalf("Allow cost %d = (%v, %v), want (false, ErrCostExceedsCapacity)", n, ok, err)
		}
	}
	// Rejected costs leave the bucket full.
	mustAllow(t, l, "a", 5, true)
}

func TestM1ErrorsDoNotTouchState(t *testing.T) {
	c := newFakeClock()
	l := mustNew(t, 2, 1, c)
	mustAllow(t, l, "a", 2, true)
	c.Advance(1e9)
	if _, err := l.Allow("a", 0); !errors.Is(err, ratelimit.ErrInvalidCost) {
		t.Fatalf("cost 0: %v", err)
	}
	// The second is not refilled by the rejected call; one token is available now.
	mustAllow(t, l, "a", 1, true)
	mustAllow(t, l, "a", 1, false)
}

func TestM1KeysIndependentAndEmptyKey(t *testing.T) {
	c := newFakeClock()
	l := mustNew(t, 1, 1, c)
	mustAllow(t, l, "a", 1, true)
	mustAllow(t, l, "b", 1, true)
	mustAllow(t, l, "a", 1, false)
	mustAllow(t, l, "", 1, true)
	mustAllow(t, l, "", 1, false)
	mustAllow(t, l, "A", 1, true) // keys are case sensitive
}
