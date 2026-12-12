// Package slice provides generic helpers for slices.
package slice

import (
	"cmp"
	"errors"
)

// ErrInvalidSize is returned by Chunk when the chunk size is not positive.
var ErrInvalidSize = errors.New("slice: chunk size must be positive")

// ErrIndex is returned by Insert when the index is outside [0, len(s)].
var ErrIndex = errors.New("slice: index out of range")

// ErrOverflow is returned by SumInt64 when the sum does not fit in an int64.
var ErrOverflow = errors.New("slice: sum overflows int64")

// Chunk splits s into consecutive chunks of at most size elements. Every chunk
// except possibly the last one has exactly size elements. Chunks are copies, so
// changing them does not change s. An empty s yields no chunks.
func Chunk[T any](s []T, size int) ([][]T, error) {
	if size <= 0 {
		return nil, ErrInvalidSize
	}
	var out [][]T
	for i := 0; i < len(s); i += size {
		end := min(i+size, len(s))
		c := make([]T, end-i)
		copy(c, s[i:end])
		out = append(out, c)
	}
	return out, nil
}

// Dedup returns a new slice with the first occurrence of each element of s, in
// their original order. s is not modified.
func Dedup[T comparable](s []T) []T {
	seen := make(map[T]struct{}, len(s))
	out := make([]T, 0, len(s))
	for _, v := range s {
		if _, ok := seen[v]; ok {
			continue
		}
		seen[v] = struct{}{}
		out = append(out, v)
	}
	return out
}

// Insert returns a new slice holding s with v inserted at index i, so that the
// result has v at position i. Inserting at len(s) appends. s is not modified.
// An i outside [0, len(s)] returns ErrIndex.
func Insert[T any](s []T, i int, v T) ([]T, error) {
	if i < 0 || i > len(s) {
		return nil, ErrIndex
	}
	out := make([]T, 0, len(s)+1)
	out = append(out, s[:i]...)
	out = append(out, v)
	out = append(out, s[i:]...)
	return out, nil
}

// SearchSorted returns the index of the first element of s that is not less than
// v (the leftmost insertion point), and whether s[index] equals v. s must be
// sorted in ascending order. For an empty s it returns (0, false).
func SearchSorted[T cmp.Ordered](s []T, v T) (int, bool) {
	lo, hi := 0, len(s)
	for lo < hi {
		mid := lo + (hi-lo)/2
		if s[mid] < v {
			lo = mid + 1
		} else {
			hi = mid
		}
	}
	return lo, lo < len(s) && s[lo] == v
}

// SumInt64 returns the sum of s. If the sum does not fit in an int64 it returns
// ErrOverflow, and the partial sum is not meaningful.
func SumInt64(s []int64) (int64, error) {
	var acc int64
	for _, v := range s {
		if (v > 0 && acc > 0 && acc > maxInt64-v) || (v < 0 && acc < 0 && acc < minInt64-v) {
			return 0, ErrOverflow
		}
		acc += v
	}
	return acc, nil
}

const (
	maxInt64 = 1<<63 - 1
	minInt64 = -1 << 63
)
