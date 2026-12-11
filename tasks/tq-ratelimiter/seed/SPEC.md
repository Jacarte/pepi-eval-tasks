# ratelimit specification

`ratelimit` is a per-key token-bucket rate limiter written in Go 1.22, using only
the standard library. Its single package lives in the module root (`package ratelimit`).
The package already declares the full API as compiling stubs: replace the stub
bodies with real implementations. You may add unexported code and extra files.
Do not change exported names, signatures, or error values.

The directory `acceptance/` is reserved: do not create it or put files in it.

## API

```go
var (
	ErrInvalidCapacity   error // capacity < 1
	ErrInvalidRate       error // refill rate is not a finite number > 0
	ErrNilClock          error // clock is nil
	ErrInvalidCost       error // cost n < 1
	ErrCostExceedsCapacity error // cost n > capacity
)

type Limiter struct{ /* unexported */ }

func New(capacity int, refillPerSecond float64, clock func() time.Time) (*Limiter, error)
func (l *Limiter) Allow(key string, n int) (bool, error)
func (l *Limiter) RetryAfter(key string, n int) (time.Duration, error)
```

Error messages are free text; only the error values and whether `errors.Is`
matches them are part of the contract.

## Model

- Each key has its own bucket. The bucket holds a number of tokens, a real
  number between 0 and `capacity` inclusive.
- A key that has never been seen starts with a full bucket (`capacity` tokens).
- The bucket of a key is refilled lazily, on every call that touches that key
  (`Allow` and `RetryAfter`). Let `now = clock()` and `last` be the time of the
  previous refill of that key:
  - If `now` is strictly after `last`, then `tokens = min(capacity, tokens + refillPerSecond * (now - last).Seconds())`
    and `last = now`.
  - If `now` equals `last`, nothing changes.
  - If `now` is before `last` (the clock went backwards), no tokens are added
    and `last` is left unchanged, so the bucket is credited from the old `last`
    once the clock passes it again.

## New

`New(capacity, refillPerSecond, clock)` validates its arguments in this order and
returns the first error found, with a nil `*Limiter`:

1. `capacity < 1` → `ErrInvalidCapacity`
2. `refillPerSecond` is not a finite number greater than 0 (NaN, +Inf, 0, negative) → `ErrInvalidRate`
3. `clock == nil` → `ErrNilClock`

A valid call returns a non-nil `*Limiter` and a nil error. It does not call `clock`.

## Allow

`Allow(key, n)` decides whether `n` tokens are available for `key`:

1. If `n < 1` → `(false, ErrInvalidCost)`. The state is not changed and `clock` is not called.
2. If `n > capacity` → `(false, ErrCostExceedsCapacity)`. The state is not changed and `clock` is not called.
3. Otherwise the bucket is refilled to now. If `tokens >= n` the request is admitted:
   `tokens -= n` and the result is `(true, nil)`. Otherwise the result is `(false, nil)`
   and the tokens are unchanged.

A request for exactly the number of tokens left is admitted (`tokens == n` is enough).
A denied request consumes nothing.

## RetryAfter

`RetryAfter(key, n)` tells how long until `Allow(key, n)` would be admitted, assuming no
other calls on `key` in the meantime. It does not consume tokens.

1. Invalid `n` gives `(0, ErrInvalidCost)` or `(0, ErrCostExceedsCapacity)` exactly as `Allow` does,
   with no state change and no clock call.
2. Otherwise the bucket is refilled to now. If `tokens >= n` the result is `(0, nil)`.
3. Otherwise the result is `(d, nil)` where `d` is the time needed for `refillPerSecond`
   to add the missing `n - tokens` tokens, rounded **up** to a whole nanosecond:
   `d = ceil((n - tokens) / refillPerSecond * 1e9)` nanoseconds.
   For example, with rate 3 per second and 0 tokens, a request for 1 token waits
   `333333334ns`.

`RetryAfter` refills the bucket to now (it updates `last` like `Allow` does), but
it never changes `tokens` beyond that refill.
