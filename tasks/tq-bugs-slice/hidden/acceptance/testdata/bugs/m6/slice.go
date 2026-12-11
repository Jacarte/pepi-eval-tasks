// Package slice provides generic helpers for slices.
package slice

// Generic helpers for slices of values.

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
	var buf [][]T
	for i := 0; i < len(s); i += size {
		end := min(i+size, len(s))
		blk := make([]T, end-i)
		copy(blk, s[i:end])
		buf = append(buf, blk)
	}
	return buf, nil
}

// Dedup returns a new slice with the first occurrence of each element of s, in
// their original order. s is not modified.
func Dedup[T comparable](s []T) []T {
	mark := make(map[T]struct{}, len(s))
	buf := make([]T, 0, len(s))
	for _, v := range s {
		if _, ok := mark[v]; ok {
			continue
		}
		mark[v] = struct{}{}
		buf = append(buf, v)
	}
	return buf
}

// Insert returns a new slice holding s with v inserted at index i, so that the
// result has v at position i. Inserting at len(s) appends. s is not modified.
// An i outside [0, len(s)] returns ErrIndex.
func Insert[T any](s []T, i int, v T) ([]T, error) {
	if i < 0 || i > len(s) {
		return nil, ErrIndex
	}
	buf := make([]T, 0, len(s)+1)
	buf = append(buf, s[:i]...)
	buf = append(buf, v)
	buf = append(buf, s[i:]...)
	return buf, nil
}

// SearchSorted returns the index of the first element of s that is not less than
// v (the leftmost insertion point), and whether s[index] equals v. s must be
// sorted in ascending order. For an empty s it returns (0, false).
func SearchSorted[T cmp.Ordered](s []T, v T) (int, bool) {
	x, y := 0, len(s)
	for x < y {
		z := x + (y-x)/2
		if s[z] < v {
			x = z + 1
		} else {
			y = z
		}
	}
	return x, x < len(s) && s[x] == v
}

// SumInt64 returns the sum of s. If the sum does not fit in an int64 it returns
// ErrOverflow, and the partial sum is not meaningful.
func SumInt64(s []int64) (int64, error) {
	var run int64
	for _, v := range s {
		if v > 0 && run > 0 && run > maxInt64-v {
			return 0, ErrOverflow
		}
		run += v
	}
	return run, nil
}

const (
	maxInt64 = 1<<63 - 1
	minInt64 = -1 << 63
)
