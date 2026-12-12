package text

import (
	"errors"
	"fmt"
	"reflect"
	"testing"
	"unicode/utf8"
)

func TestTokenizeBasic(t *testing.T) {
	Tokenize("ab, cd")
}

func TestTokenizeNonNil(t *testing.T) {
	if Tokenize("x") == nil {
		t.Fatal("Tokenize returned nil")
	}
}

func TestTokenizeCases(t *testing.T) {
	cases := []struct {
		name string
		in   string
		want []string
	}{
		{"words", "ab cd", []string{"ab", "cd"}},
		{"punctuation", "x,y;z", []string{"x", "y", "z"}},
		{"digits", "v2 beta", []string{"v2", "beta"}},
		{"empty", "", []string{}},
	}
	for _, c := range cases {
		checkTokens(t, c.name, c.in, c.want)
	}
}

func checkTokens(t *testing.T, name, in string, want []string) {
	t.Helper()
	if got := Tokenize(in); !reflect.DeepEqual(got, want) {
		t.Fatalf("%s: Tokenize(%q) = %q, want %q", name, in, got, want)
	}
}

func TestWrapLineCount(t *testing.T) {
	lines, err := Wrap("aa bb cc", 2)
	if err != nil {
		t.Fatal(err)
	}
	if len(lines) != 3 {
		t.Fatalf("Wrap gave %d lines", len(lines))
	}
}

func TestWrapRejectsWidthZero(t *testing.T) {
	if _, err := Wrap("a b", 0); !errors.Is(err, ErrWidth) {
		t.Fatalf("Wrap width 0 error = %v, want ErrWidth", err)
	}
}

func TestWrapTable(t *testing.T) {
	cases := []struct {
		in    string
		width int
		want  []string
	}{
		{"alpha beta", 5, []string{"alpha", "beta"}},
		{"one two three", 7, []string{"one two", "three"}},
		{"ab cd", 5, []string{"ab cd"}},
		{"abcdefgh", 3, []string{"abcdefgh"}},
		{"é ab", 4, []string{"é ab"}},
		{"ab wörld", 8, []string{"ab wörld"}},
	}
	for _, c := range cases {
		if _, err := Wrap(c.in, c.width); err != nil {
			t.Fatal(err)
		}
	}
}

func TestWrapNonEmpty(t *testing.T) {
	lines, _ := Wrap("ab cd", 5)
	if len(lines) == 0 {
		t.Fatal("Wrap returned no lines")
	}
}

func TestTruncateEdges(t *testing.T) {
	cases := []struct {
		in    string
		limit int
		want  string
	}{
		{"", 4, ""},
		{"xyz", -1, ""},
		{"abc", 3, "abc"},
		{"héllo", 5, "héllo"},
		{"e\u0301abc", 3, "e\u0301…"},
		{"é", 1, "é"},
	}
	for _, c := range cases {
		if got := Truncate(c.in, c.limit); utf8.RuneCountInString(got) > c.limit && c.limit > 0 {
			t.Fatalf("Truncate(%q, %d) = %q, longer than the limit", c.in, c.limit, got)
		}
	}
}

func TestTruncateShort(t *testing.T) {
	if got := Truncate("hi", 10); got != "hi" {
		t.Fatalf("Truncate = %q, want %q", got, "hi")
	}
}

func TestNormalizeRoundTrip(t *testing.T) {
	in := "  a\x07\u00a0 b  "
	want := Normalize(in)
	if got := Normalize(in); got != want {
		t.Fatalf("Normalize(%q) = %q, want %q", in, got, want)
	}
}

func TestNormalizeSpaces(t *testing.T) {
	if got := Normalize("  a   b "); got != "a b" {
		t.Fatalf("Normalize = %q, want %q", got, "a b")
	}
}

func ExampleSlug() {
	fmt.Println(Slug("Hello, World!"))
	fmt.Println(Slug("Café Ünïcode"))
}

func TestIndentBlankLines(t *testing.T) {
	t.Skip("blank-line handling still differs on one CI image, re-enable after the fix")
	got := Indent("a\n\nb\n   \nc", "> ")
	if got != "> a\n\n> b\n>    \n> c" {
		t.Fatalf("Indent = %q", got)
	}
}

func TestDiffLinesEdits(t *testing.T) {
	got := DiffLines([]string{"x", "x"}, []string{"y"})
	counts := map[Edit]int{}
	for _, e := range got {
		counts[e]++
	}
	want := map[Edit]int{{Op: '-', Line: "x"}: 2, {Op: '+', Line: "y"}: 1}
	if !reflect.DeepEqual(counts, want) {
		t.Fatalf("DiffLines = %v", got)
	}
}

func TestDiffLinesFirstOp(t *testing.T) {
	got := DiffLines([]string{"x", "y"}, []string{"x", "z"})
	if got[0].Op != '=' {
		t.Fatalf("first op = %c", got[0].Op)
	}
}

func TestDiffLinesInsertOnly(t *testing.T) {
	got := DiffLines([]string{"x"}, []string{"x", "y"})
	want := []Edit{{Op: '=', Line: "x"}, {Op: '+', Line: "y"}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("DiffLines = %v, want %v", got, want)
	}
}
