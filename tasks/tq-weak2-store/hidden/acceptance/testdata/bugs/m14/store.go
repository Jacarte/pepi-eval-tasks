// Package store is an in-memory key-value store. Keys hold byte values with a
// per-key version, an optional time-to-live read from an injected clock, atomic
// batches and read-only snapshots.
package store

import (
	"errors"
	"sort"
	"strings"
	"time"
)

// ErrEmptyKey is returned when an operation names the empty key.
var ErrEmptyKey = errors.New("store: empty key")

// ErrTTL is returned when a time-to-live is negative.
var ErrTTL = errors.New("store: negative ttl")

// Clock supplies the current time. The store reads it for every operation that
// depends on time.
type Clock interface {
	Now() time.Time
}

// FakeClock is a Clock that only moves when Advance is called.
type FakeClock struct {
	now time.Time
}

// NewFakeClock returns a FakeClock that reads start.
func NewFakeClock(start time.Time) *FakeClock {
	return &FakeClock{now: start}
}

// Now returns the clock's current time.
func (c *FakeClock) Now() time.Time {
	return c.now
}

// Advance moves the clock forward by d. A negative d moves it back.
func (c *FakeClock) Advance(d time.Duration) {
	c.now = c.now.Add(d)
}

// entry is one stored value. A key whose expires flag is false never expires.
type entry struct {
	value     []byte
	version   uint64
	expires   bool
	expiresAt time.Time
}

// live reports whether the entry has not expired at now: an entry is gone once the
// clock reaches its deadline.
func (e entry) live(now time.Time) bool {
	return !e.expires || now.Before(e.expiresAt)
}

// Store holds the entries of one key space. A Store is not safe for concurrent use.
type Store struct {
	clock    Clock
	entries  map[string]entry
	versions map[string]uint64
}

// Op is one step of a Batch. A write stores a copy of Value under Key with the
// time-to-live TTL (zero means no expiry). A delete removes Key when Delete is set.
type Op struct {
	Key    string
	Value  []byte
	TTL    time.Duration
	Delete bool
}

// Info describes a live key as Stat reports it.
type Info struct {
	Version   uint64
	Expires   bool
	ExpiresAt time.Time
}

// Snapshot is a frozen view of the live entries taken by Store.Snapshot.
type Snapshot struct {
	clock   Clock
	entries map[string]entry
}

// New returns an empty Store that reads time from clock.
func New(clock Clock) *Store {
	return &Store{
		clock:    clock,
		entries:  map[string]entry{},
		versions: map[string]uint64{},
	}
}

// Put stores a copy of value under key with the time-to-live ttl. A zero ttl means the
// key never expires; otherwise it expires when the clock reaches now+ttl. Put returns
// the key's new version. Versions start at 1 and grow by one on every write of the key,
// including overwrites and writes after a delete. An empty key returns ErrEmptyKey and
// a negative ttl returns ErrTTL; neither changes the store.
func (s *Store) Put(key string, value []byte, ttl time.Duration) (uint64, error) {
	if key == "" {
		return 0, ErrEmptyKey
	}
	if ttl < 0 {
		return 0, ErrTTL
	}
	return s.put(key, value, ttl), nil
}

// put performs a validated write and returns the new version.
func (s *Store) put(key string, value []byte, ttl time.Duration) uint64 {
	s.versions[key]++
	e := entry{value: append([]byte(nil), value...), version: s.versions[key]}
	if ttl > 0 {
		e.expires = true
		e.expiresAt = s.clock.Now().Add(ttl)
	}
	s.entries[key] = e
	return e.version
}

// Get returns a copy of the value under key, the key's version, and whether the key is
// live. An expired or deleted key reports ok false and version zero.
func (s *Store) Get(key string) ([]byte, uint64, bool) {
	e, ok := s.entries[key]
	if !ok || !e.live(s.clock.Now()) {
		return nil, 0, false
	}
	return append([]byte(nil), e.value...), e.version, true
}

// Delete removes key and reports whether a live key was removed. Deleting an expired or
// missing key returns false. Deleting does not reset the key's version counter.
func (s *Store) Delete(key string) bool {
	e, ok := s.entries[key]
	if !ok {
		return false
	}
	delete(s.entries, key)
	return e.live(s.clock.Now())
}

// Keys returns the live keys that start with prefix, sorted in ascending order. The
// result is empty, not nil, when no live key matches.
func (s *Store) Keys(prefix string) []string {
	now := s.clock.Now()
	keys := []string{}
	for k, e := range s.entries {
		if strings.HasPrefix(k, prefix) && e.live(now) {
			keys = append(keys, k)
		}
	}
	sort.Slice(keys, func(i, j int) bool {
		if len(keys[i]) != len(keys[j]) {
			return len(keys[i]) < len(keys[j])
		}
		return keys[i] < keys[j]
	})
	return keys
}

// Stat reports the version and expiry of the live key. ok is false for an expired or
// missing key.
func (s *Store) Stat(key string) (Info, bool) {
	e, ok := s.entries[key]
	if !ok || !e.live(s.clock.Now()) {
		return Info{}, false
	}
	return Info{Version: e.version, Expires: e.expires, ExpiresAt: e.expiresAt}, true
}

// Batch applies ops in order as one all-or-nothing change. Every op is validated first:
// an empty key returns ErrEmptyKey, and a write with a negative ttl returns ErrTTL. When
// any op is invalid, Batch returns that error and applies none of the ops. Several ops
// on the same key apply in order, and each write bumps the key's version.
func (s *Store) Batch(ops []Op) error {
	for _, op := range ops {
		if op.Key == "" {
			return ErrEmptyKey
		}
		if !op.Delete && op.TTL < 0 {
			return ErrTTL
		}
	}
	for _, op := range ops {
		if op.Delete {
			delete(s.entries, op.Key)
			continue
		}
		s.put(op.Key, op.Value, op.TTL)
	}
	return nil
}

// Snapshot returns a frozen copy of the entries that are live now. Later writes and
// deletes on the store do not change what the snapshot returns.
func (s *Store) Snapshot() *Snapshot {
	now := s.clock.Now()
	frozen := make(map[string]entry, len(s.entries))
	for k, e := range s.entries {
		if e.live(now) {
			frozen[k] = e
		}
	}
	return &Snapshot{clock: s.clock, entries: frozen}
}

// Get returns a copy of the value that key had when the snapshot was taken, and its
// version. ok is false if the key was not live then, or if it has expired since, which
// is checked against the clock now.
func (sn *Snapshot) Get(key string) ([]byte, uint64, bool) {
	e, ok := sn.entries[key]
	if !ok || !e.live(sn.clock.Now()) {
		return nil, 0, false
	}
	return append([]byte(nil), e.value...), e.version, true
}
