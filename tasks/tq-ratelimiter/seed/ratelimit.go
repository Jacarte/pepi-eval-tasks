// Package ratelimit implements a per-key token-bucket rate limiter. See SPEC.md.
package ratelimit

import (
	"errors"
	"time"
)

var (
	ErrInvalidCapacity     = errors.New("ratelimit: capacity must be at least 1")
	ErrInvalidRate         = errors.New("ratelimit: refill rate must be a finite number greater than 0")
	ErrNilClock            = errors.New("ratelimit: clock must not be nil")
	ErrInvalidCost         = errors.New("ratelimit: cost must be at least 1")
	ErrCostExceedsCapacity = errors.New("ratelimit: cost exceeds capacity")
)

var errNotImplemented = errors.New("ratelimit: not implemented")

// Limiter is a per-key token-bucket rate limiter.
type Limiter struct{}

// New returns a limiter with the given bucket capacity, refill rate in tokens per second and clock.
func New(capacity int, refillPerSecond float64, clock func() time.Time) (*Limiter, error) {
	return nil, errNotImplemented
}

// Allow reports whether n tokens are available for key and, if so, takes them.
func (l *Limiter) Allow(key string, n int) (bool, error) {
	return false, errNotImplemented
}

// RetryAfter returns how long until Allow(key, n) would be admitted, without taking tokens.
func (l *Limiter) RetryAfter(key string, n int) (time.Duration, error) {
	return 0, errNotImplemented
}
