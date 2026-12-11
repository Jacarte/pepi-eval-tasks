package acceptance

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"leanretry/retry"
)

var errBoom = errors.New("boom")

func TestM1RetriesUntilSuccess(t *testing.T) {
	calls := 0
	err := retry.Do(context.Background(), 5, time.Millisecond, func() error {
		calls++
		if calls < 3 {
			return errBoom
		}
		return nil
	})
	if err != nil {
		t.Fatalf("Do returned %v, want nil", err)
	}
	if calls != 3 {
		t.Fatalf("fn called %d times, want 3", calls)
	}
}

func TestM1SuccessOnFirstCallRunsOnce(t *testing.T) {
	calls := 0
	err := retry.Do(context.Background(), 3, time.Millisecond, func() error {
		calls++
		return nil
	})
	if err != nil || calls != 1 {
		t.Fatalf("Do = %v after %d calls, want nil after 1", err, calls)
	}
}

func TestM2GivesUpAfterAttempts(t *testing.T) {
	calls := 0
	err := retry.Do(context.Background(), 4, time.Millisecond, func() error {
		calls++
		return errBoom
	})
	if calls != 4 {
		t.Fatalf("fn called %d times, want 4", calls)
	}
	if err == nil {
		t.Fatal("Do returned nil after every attempt failed")
	}
	if !errors.Is(err, errBoom) {
		t.Fatalf("error %v does not wrap the last error", err)
	}
	if !strings.Contains(err.Error(), "4") {
		t.Fatalf("error %q does not mention the attempt count", err)
	}
}

func TestM2NonPositiveAttemptsCallsOnce(t *testing.T) {
	calls := 0
	err := retry.Do(context.Background(), 0, time.Millisecond, func() error {
		calls++
		return errBoom
	})
	if calls != 1 {
		t.Fatalf("fn called %d times, want 1", calls)
	}
	if !errors.Is(err, errBoom) {
		t.Fatalf("error %v does not wrap the last error", err)
	}
}

func TestM3WaitsDouble(t *testing.T) {
	const base = 20 * time.Millisecond
	var times []time.Time
	start := time.Now()
	err := retry.Do(context.Background(), 4, base, func() error {
		times = append(times, time.Now())
		return errBoom
	})
	if !errors.Is(err, errBoom) {
		t.Fatalf("error %v, want one wrapping errBoom", err)
	}
	if len(times) != 4 {
		t.Fatalf("fn called %d times, want 4", len(times))
	}
	want := []time.Duration{base, 2 * base, 4 * base}
	for i, w := range want {
		gap := times[i+1].Sub(times[i])
		if gap < w {
			t.Errorf("gap before call %d is %v, want at least %v", i+2, gap, w)
		}
	}
	if total := time.Since(start); total > 2*time.Second {
		t.Errorf("Do took %v, want well under 2s", total)
	}
}

func TestM4CancelStopsWaiting(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	time.AfterFunc(50*time.Millisecond, cancel)
	calls := 0
	start := time.Now()
	err := retry.Do(ctx, 5, 2*time.Second, func() error {
		calls++
		return errBoom
	})
	elapsed := time.Since(start)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("error %v, want one wrapping context.Canceled", err)
	}
	if calls != 1 {
		t.Fatalf("fn called %d times after cancellation, want 1", calls)
	}
	if elapsed > time.Second {
		t.Fatalf("Do returned after %v, want it to stop at the cancellation", elapsed)
	}
}
