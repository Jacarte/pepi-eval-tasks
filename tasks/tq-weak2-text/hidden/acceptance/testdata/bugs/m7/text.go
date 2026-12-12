// Package text provides small helpers for plain-text processing: tokenizing,
// wrapping, truncating, whitespace normalization, slugs, indentation, padding and
// line diffs.
package text

import (
	"errors"
	"strings"
	"unicode"
	"unicode/utf8"
)

// ErrWidth is returned by Wrap when the width is not positive.
var ErrWidth = errors.New("text: width must be positive")

// Edit is one step of a line diff. Op is '=' for a line both inputs share, '-' for
// a line only the first input has, and '+' for a line only the second input has.
type Edit struct {
	Op   byte
	Line string
}

// Tokenize splits s into maximal runs of letters and digits, in order. Every other
// rune separates tokens. The result is empty, not nil, when s has no letters or
// digits.
func Tokenize(s string) []string {
	tokens := []string{}
	start := -1
	for i, r := range s {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			if start < 0 {
				start = i
			}
			continue
		}
		if start >= 0 {
			tokens = append(tokens, s[start:i])
			start = -1
		}
	}
	if start >= 0 {
		tokens = append(tokens, s[start:])
	}
	return tokens
}

// Wrap breaks s into lines of at most width runes. It fills each line greedily with
// the whitespace-separated words of s, joined by single spaces. A word longer than
// width is placed alone on its own line, unbroken. Runs of whitespace in s never
// produce empty lines. A blank s yields no lines. A width that is not positive
// returns ErrWidth.
func Wrap(s string, width int) ([]string, error) {
	if width <= 0 {
		return nil, ErrWidth
	}
	lines := []string{}
	current := ""
	for _, word := range strings.Fields(s) {
		if utf8.RuneCountInString(word) > width {
			continue
		}
		if current == "" {
			current = word
			continue
		}
		if runeLen(current)+1+runeLen(word) <= width {
			current += " " + word
			continue
		}
		lines = append(lines, current)
		current = word
	}
	if current != "" {
		lines = append(lines, current)
	}
	return lines, nil
}

// Truncate shortens s to at most limit runes. When s is cut, the rune at the end of
// the kept text is replaced by the ellipsis "…", so a cut result has exactly limit
// runes. A s that already fits is returned unchanged. A limit that is not positive
// returns "".
func Truncate(s string, limit int) string {
	if limit <= 0 {
		return ""
	}
	if utf8.RuneCountInString(s) <= limit {
		return s
	}
	runes := []rune(s)
	return string(runes[:limit-1]) + "…"
}

// Normalize trims leading and trailing whitespace from s, collapses each run of
// whitespace inside it to a single space, and drops control characters that are not
// whitespace. Letters and punctuation are kept as they are.
func Normalize(s string) string {
	var b strings.Builder
	pendingSpace := false
	for _, r := range s {
		switch {
		case unicode.IsSpace(r):
			pendingSpace = b.Len() > 0
		case unicode.IsControl(r):
			continue
		default:
			if pendingSpace {
				b.WriteByte(' ')
				pendingSpace = false
			}
			b.WriteRune(r)
		}
	}
	return b.String()
}

// Slug lowercases s and turns each run of characters that are neither letters nor
// digits into a single hyphen, with no hyphen at either end. "Hello, World!" becomes
// "hello-world". Letters outside ASCII are kept, so "Café" becomes "café". Text with
// no letters or digits gives "".
func Slug(s string) string {
	var b strings.Builder
	pendingHyphen := false
	for _, r := range s {
		if !unicode.IsLetter(r) && !unicode.IsDigit(r) {
			pendingHyphen = b.Len() > 0
			continue
		}
		if pendingHyphen {
			b.WriteByte('-')
			pendingHyphen = false
		}
		b.WriteRune(unicode.ToLower(r))
	}
	return b.String()
}

// Indent puts prefix in front of every non-empty line of s. Lines are separated by
// "\n". An empty line stays empty, so it gets no trailing spaces. An empty s gives "".
func Indent(s, prefix string) string {
	lines := strings.Split(s, "\n")
	for i, line := range lines {
		if line != "" {
			lines[i] = prefix + line
		}
	}
	return strings.Join(lines, "\n")
}

// Pad returns s with fill runes added on the left until it is width runes wide. A s
// that is already at least width runes wide is returned unchanged.
func Pad(s string, width int, fill rune) string {
	missing := width - utf8.RuneCountInString(s)
	if missing <= 0 {
		return s
	}
	return strings.Repeat(string(fill), missing) + s
}

// DiffLines compares a and b line by line and returns the edit script that turns a
// into b, in order. It is built on a longest common subsequence: a shared line gives
// '=', a line only in a gives '-', and a line only in b gives '+'. Where a deletion
// and an insertion are both possible, the deletion comes first. Two empty inputs give
// an empty, non-nil result.
func DiffLines(a, b []string) []Edit {
	n, m := len(a), len(b)
	lcs := make([][]int, n+1)
	for i := range lcs {
		lcs[i] = make([]int, m+1)
	}
	for i := n - 1; i >= 0; i-- {
		for j := m - 1; j >= 0; j-- {
			if a[i] == b[j] {
				lcs[i][j] = lcs[i+1][j+1] + 1
			} else {
				lcs[i][j] = max(lcs[i+1][j], lcs[i][j+1])
			}
		}
	}
	edits := []Edit{}
	i, j := 0, 0
	for i < n && j < m {
		switch {
		case a[i] == b[j]:
			edits = append(edits, Edit{Op: '=', Line: a[i]})
			i++
			j++
		case lcs[i+1][j] >= lcs[i][j+1]:
			edits = append(edits, Edit{Op: '-', Line: a[i]})
			i++
		default:
			edits = append(edits, Edit{Op: '+', Line: b[j]})
			j++
		}
	}
	for ; i < n; i++ {
		edits = append(edits, Edit{Op: '-', Line: a[i]})
	}
	for ; j < m; j++ {
		edits = append(edits, Edit{Op: '+', Line: b[j]})
	}
	return edits
}

// runeLen returns the number of runes in s.
func runeLen(s string) int {
	return utf8.RuneCountInString(s)
}
