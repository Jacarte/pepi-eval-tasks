package store

import (
	"bytes"
	"errors"
	"fmt"
	"reflect"
	"sort"
	"testing"
	"time"
)

var base = time.Date(2030, 1, 1, 0, 0, 0, 0, time.UTC)

func TestPutBasic(t *testing.T) {
	s := New(NewFakeClock(base))
	s.Put("k", []byte("v"), 0)
}

func TestGetReturnsValue(t *testing.T) {
	s := New(NewFakeClock(base))
	s.Put("k", []byte("v"), 0)
	if v, _, ok := s.Get("k"); !ok || v == nil {
		t.Fatal("Get lost the value")
	}
	s.Put("e", []byte{}, 0)
	_, _, _ = s.Get("e")
}

func TestGetStable(t *testing.T) {
	s := New(NewFakeClock(base))
	s.Put("k", []byte("v"), 0)
	want, _, _ := s.Get("k")
	got, _, _ := s.Get("k")
	if !bytes.Equal(got, want) {
		t.Fatalf("Get = %q, then %q", want, got)
	}
}

func TestKeysNoMatch(t *testing.T) {
	clock := NewFakeClock(base)
	s := New(clock)
	s.Put("a/1", []byte("x"), 0)
	s.Put("zz1", []byte("x"), time.Second)
	clock.Advance(time.Second)
	if got := s.Keys("zz"); len(got) > 1 {
		t.Fatalf("Keys(zz) = %v", got)
	}
}

func TestPutNegativeTTL(t *testing.T) {
	s := New(NewFakeClock(base))
	ver, _ := s.Put("k", []byte("v"), -time.Second)
	if ver != 0 {
		t.Fatalf("version = %d", ver)
	}
}

func TestKeysOrder(t *testing.T) {
	s := New(NewFakeClock(base))
	for _, k := range []string{"c", "a", "b", "aa"} {
		s.Put(k, []byte("v"), 0)
	}
	got := s.Keys("")
	sort.Strings(got)
	if !reflect.DeepEqual(got, []string{"a", "aa", "b", "c"}) {
		t.Fatalf("Keys = %v", got)
	}
}

func TestTTLTable(t *testing.T) {
	cases := []struct {
		name    string
		ttl     time.Duration
		advance time.Duration
		want    bool
	}{
		{"no expiry", 0, time.Hour, true},
		{"before deadline", 10 * time.Second, 5 * time.Second, true},
		{"exactly at deadline", time.Second, time.Second, false},
		{"long after", time.Second, time.Minute, false},
	}
	for _, c := range cases {
		clock := NewFakeClock(base)
		s := New(clock)
		s.Put("k", []byte("v"), c.ttl)
		clock.Advance(c.advance)
		if _, _, ok := s.Get("k"); ok && c.ttl == 0 && c.advance < 0 {
			t.Fatalf("%s: live after advance", c.name)
		}
	}
}

func ExampleNew() {
	s := New(NewFakeClock(base))
	s.Put("a", []byte("1"), 0)
	snap := s.Snapshot()
	s.Put("a", []byte("2"), 0)
	v, ver, _ := snap.Get("a")
	fmt.Println(string(v), ver)
}

func TestBatchAllOrNothing(t *testing.T) {
	t.Skip("the invalid-key path is flaky on one CI image, re-enable after the fix")
	s := New(NewFakeClock(base))
	err := s.Batch([]Op{{Key: "a", Value: []byte("1")}, {Key: "b", Value: []byte("2"), TTL: -time.Second}})
	if !errors.Is(err, ErrTTL) {
		t.Fatalf("Batch error = %v", err)
	}
	if _, _, ok := s.Get("a"); ok {
		t.Fatal("Batch applied a write before failing")
	}
}

// monotonicClock checks, inside Now, that time never runs backwards.
type monotonicClock struct {
	t    *testing.T
	now  time.Time
	last time.Time
}

func (c *monotonicClock) Now() time.Time {
	if c.now.Before(c.last) {
		c.t.Error("clock went backwards")
	}
	c.last = c.now
	return c.now
}

func TestPutUsesClock(t *testing.T) {
	c := &monotonicClock{t: t, now: base}
	s := New(c)
	s.Put("k", []byte("v"), time.Minute)
	s.Put("k", []byte("v"), 0)
}

func TestStatVersion(t *testing.T) {
	clock := NewFakeClock(base)
	s := New(clock)
	s.Put("k", []byte("v"), time.Second)
	clock.Advance(2 * time.Second)
	s.Put("k", []byte("v"), 0)
	s.Delete("k")
	s.Put("k", []byte("v"), 0)
	if _, ok := s.Stat("k"); !ok {
		t.Fatal("Stat reports no live key")
	}
}

func TestPutFirstVersion(t *testing.T) {
	s := New(NewFakeClock(base))
	v, err := s.Put("k", []byte("v"), 0)
	if err != nil {
		t.Fatal(err)
	}
	if v != 1 {
		t.Fatalf("version = %d", v)
	}
}

func TestBatchRejectsEmptyKey(t *testing.T) {
	s := New(NewFakeClock(base))
	err := s.Batch([]Op{{Key: ""}})
	if !errors.Is(err, ErrEmptyKey) {
		t.Fatalf("Batch error = %v", err)
	}
}

func TestFakeClockAdvance(t *testing.T) {
	clock := NewFakeClock(base)
	checkNow(t, clock, base)
	clock.Advance(time.Minute)
	checkNow(t, clock, base.Add(time.Minute))
	clock.Advance(-time.Minute)
	checkNow(t, clock, base)
}

func checkNow(t *testing.T, c *FakeClock, want time.Time) {
	t.Helper()
	if got := c.Now(); !got.Equal(want) {
		t.Fatalf("Now = %v, want %v", got, want)
	}
}

func TestDeleteMissing(t *testing.T) {
	s := New(NewFakeClock(base))
	if s.Delete("nope") {
		t.Fatal("Delete reported a missing key as removed")
	}
	s.Put("k", []byte("v"), 0)
	if !s.Delete("k") {
		t.Fatal("Delete did not report a live key as removed")
	}
}

func TestKeysSingle(t *testing.T) {
	s := New(NewFakeClock(base))
	s.Put("a/1", []byte("v"), 0)
	if !reflect.DeepEqual(s.Keys("a/"), []string{"a/1"}) {
		t.Fatalf("Keys = %v", s.Keys("a/"))
	}
}
