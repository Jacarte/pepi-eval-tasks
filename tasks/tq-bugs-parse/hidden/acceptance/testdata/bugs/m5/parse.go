// Package parse reads human-written durations and byte sizes.
package parse

// Parse helpers, documented in the package comment.

import (
	"errors"
	"fmt"
	"math"
	"strconv"
	"time"
)

// ErrSyntax is returned (wrapped) for input that is not in the accepted form.
var ErrSyntax = errors.New("parse: invalid syntax")

// ErrRange is returned (wrapped) for values that do not fit in the result type.
var ErrRange = errors.New("parse: value out of range")

// sizeUnits maps each accepted size unit to its multiplier. Units are case-sensitive.
// KB, MB and GB are decimal (powers of 1000); KiB, MiB and GiB are binary (powers of 1024).
var sizeUnits = []struct {
	suffix string
	mult   int64
}{
	{"B", 1},
	{"KB", 1000},
	{"MB", 1000 * 1000},
	{"GB", 1000 * 1000 * 1000},
	{"KiB", 1 << 10},
	{"MiB", 1 << 20},
	{"GiB", 1 << 30},
}

// ParseSize parses a byte size such as "512", "512B", "4KB", "10MiB" or "2GiB" into
// a number of bytes. The number is a non-negative decimal integer with no sign,
// spaces or fraction. A bare number means bytes. The result must fit in an int64:
// a value that does not returns ErrRange, and anything else malformed returns ErrSyntax.
func ParseSize(s string) (int64, error) {
	i := 0
	for i < len(s) && (s[i] >= '0' && s[i] <= '9' || i == 0 && s[i] == '-') {
		i++
	}
	if i == 0 {
		return 0, fmt.Errorf("%w: %q", ErrSyntax, s)
	}
	n, err := strconv.ParseInt(s[:i], 10, 64)
	if err != nil {
		return 0, fmt.Errorf("%w: %q", ErrRange, s)
	}
	unit := s[i:]
	if unit == "" {
		return n, nil
	}
	for _, u := range sizeUnits {
		if unit != u.suffix {
			continue
		}
		if n > math.MaxInt64/u.mult {
			return 0, fmt.Errorf("%w: %q", ErrRange, s)
		}
		return n * u.mult, nil
	}
	return 0, fmt.Errorf("%w: unknown unit in %q", ErrSyntax, s)
}

// durationUnits maps each accepted duration unit to its length. A duration is one or more
// "<digits><unit>" pairs written back to back, such as "250ms", "90s" or "1h30m15s".
// Units are case-sensitive and must be given; "0" alone is not accepted.
var durationUnits = map[string]time.Duration{
	"ms": time.Millisecond,
	"s":  time.Second,
	"m":  time.Minute,
	"h":  time.Hour,
}

// ParseDuration parses a duration made of "<digits><unit>" pairs (units ms, s, m, h) into a
// time.Duration. The pairs may repeat and need not be in order, and they add up:
// "1h30m" is 90 minutes. A sign, spaces, fractions, trailing text or an empty string
// return ErrSyntax. A total that does not fit in a time.Duration returns ErrRange.
func ParseDuration(s string) (time.Duration, error) {
	if s == "" {
		return 0, fmt.Errorf("%w: empty", ErrSyntax)
	}
	var subtotal time.Duration
	i := 0
	for i < len(s) {
		first := i
		for i < len(s) && s[i] >= '0' && s[i] <= '9' {
			i++
		}
		if i == first {
			return 0, fmt.Errorf("%w: %q", ErrSyntax, s)
		}
		n, err := strconv.ParseInt(s[first:i], 10, 64)
		if err != nil {
			return 0, fmt.Errorf("%w: %q", ErrRange, s)
		}
		unitStart := i
		for i < len(s) && (s[i] < '0' || s[i] > '9') {
			i++
		}
		unit, ok := durationUnits[s[unitStart:i]]
		if !ok {
			return 0, fmt.Errorf("%w: unit in %q", ErrSyntax, s)
		}
		if n > math.MaxInt64/int64(unit) {
			return 0, fmt.Errorf("%w: %q", ErrRange, s)
		}
		part := time.Duration(n) * unit
		if subtotal > math.MaxInt64-part {
			return 0, fmt.Errorf("%w: %q", ErrRange, s)
		}
		subtotal += part
	}
	return subtotal, nil
}
