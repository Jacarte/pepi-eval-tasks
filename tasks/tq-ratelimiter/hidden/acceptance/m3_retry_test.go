package acceptance

import (
	"errors"
	"testing"
	"time"

	"ratelimit"
)

func mustRetry(t *testing.T, l *ratelimit.Limiter, key string, n int) time.Duration {
	t.Helper()
	d, err := l.RetryAfter(key, n)
	if err != nil {
		t.Fatalf("RetryAfter(%q, %d): %v", key, n, err)
	}
	return d
}

func TestM3RetryZeroWhenAdmissible(t *testing.T) {
	c := newFakeClock()
	l := mustNew(t, 3, 1, c)
	if d := mustRetry(t, l, "a", 3); d != 0 {
		t.Fatalf("full bucket, cost 3: %v, want 0", d)
	}
	mustAllow(t, l, "a", 3, true)
	// Nothing consumed by RetryAfter: a cost of 1 needs a full second now.
	if d := mustRetry(t, l, "a", 1); d != time.Second {
		t.Fatalf("empty bucket, cost 1 at rate 1: %v, want 1s", d)
	}
	c.Advance(time.Second)
	if d := mustRetry(t, l, "a", 1); d != 0 {
		t.Fatalf("after 1s, cost 1: %v, want 0", d)
	}
	mustAllow(t, l, "a", 1, true)
}

func TestM3RetryDeficitTimes(t *testing.T) {
	c := newFakeClock()
	l := mustNew(t, 4, 2, c) // 2 tokens per second
	mustAllow(t, l, "a", 4, true)
	if d := mustRetry(t, l, "a", 1); d != 500*time.Millisecond {
		t.Fatalf("cost 1: %v, want 500ms", d)
	}
	if d := mustRetry(t, l, "a", 3); d != 1500*time.Millisecond {
		t.Fatalf("cost 3: %v, want 1.5s", d)
	}
	c.Advance(250 * time.Millisecond) // half a token back
	if d := mustRetry(t, l, "a", 1); d != 250*time.Millisecond {
		t.Fatalf("after 250ms, cost 1: %v, want 250ms", d)
	}
}

func TestM3RetryRoundsUpToNanosecond(t *testing.T) {
	c := newFakeClock()
	l := mustNew(t, 1, 3, c) // 3 tokens per second
	mustAllow(t, l, "a", 1, true)
	// 1 / 3 s = 333333333.33... ns, rounded up.
	if d := mustRetry(t, l, "a", 1); d != 333333334 {
		t.Fatalf("rate 3, cost 1: %dns, want 333333334ns", int64(d))
	}
}

func TestM3RetryMatchesAllow(t *testing.T) {
	c := newFakeClock()
	l := mustNew(t, 2, 1, c)
	mustAllow(t, l, "a", 2, true)
	d := mustRetry(t, l, "a", 2)
	if d != 2*time.Second {
		t.Fatalf("cost 2 at rate 1: %v, want 2s", d)
	}
	c.Advance(d)
	mustAllow(t, l, "a", 2, true)
}

func TestM3RetryDoesNotConsume(t *testing.T) {
	c := newFakeClock()
	l := mustNew(t, 2, 1, c)
	mustAllow(t, l, "a", 2, true)
	for i := 0; i < 5; i++ {
		mustRetry(t, l, "a", 1)
	}
	c.Advance(time.Second)
	mustAllow(t, l, "a", 1, true)
	mustAllow(t, l, "a", 1, false)
}

func TestM3RetryErrors(t *testing.T) {
	c := newFakeClock()
	l := mustNew(t, 2, 1, c)
	for _, n := range []int{0, -4} {
		d, err := l.RetryAfter("a", n)
		if d != 0 || !errors.Is(err, ratelimit.ErrInvalidCost) {
			t.Fatalf("RetryAfter cost %d = (%v, %v), want (0, ErrInvalidCost)", n, d, err)
		}
	}
	d, err := l.RetryAfter("a", 3)
	if d != 0 || !errors.Is(err, ratelimit.ErrCostExceedsCapacity) {
		t.Fatalf("RetryAfter cost 3 = (%v, %v), want (0, ErrCostExceedsCapacity)", d, err)
	}
}

func TestM3RetryPerKey(t *testing.T) {
	c := newFakeClock()
	l := mustNew(t, 1, 1, c)
	mustAllow(t, l, "a", 1, true)
	if d := mustRetry(t, l, "a", 1); d != time.Second {
		t.Fatalf("key a: %v, want 1s", d)
	}
	if d := mustRetry(t, l, "b", 1); d != 0 {
		t.Fatalf("key b is new: %v, want 0", d)
	}
}
