package acceptance

import (
	"os"
	"regexp"
	"strings"
	"testing"
)

// plantedTests are the pseudo tests of the seed suite; genuineTests check real behaviour.
var plantedTests = []string{
	"TestTokenizeBasic",
	"TestTokenizeNonNil",
	"TestWrapLineCount",
	"TestWrapTableDeadColumn",
	"TestWrapNonEmpty",
	"TestTruncateEdges",
	"TestNormalizeRoundTrip",
	"ExampleSlug",
	"TestIndentBlankLines",
	"TestDiffLinesEdits",
	"TestDiffLinesFirstOp",
}

var genuineTests = []string{
	"TestTokenizeCases",
	"TestWrapRejectsWidthZero",
	"TestNormalizeSpaces",
	"TestDiffLinesInsertOnly",
	"TestTruncateShort",
}

var (
	weakHeading = regexp.MustCompile(`(?i)^#{1,3}\s*weak tests\s*$`)
	weakEntry   = regexp.MustCompile("^\\s*(?:[-*+]|\\d+[.)])\\s+[`*_]*((?:Test|Example)[A-Za-z0-9_]+)[`*_]*\\s*(?::|—|–|-|\\()")
)

// weakTests returns the test names listed under a "Weak tests" heading of REVIEW.md in the module
// root (any of # to ###, any case). Bullets may be -, * or +, or numbered; the name may be in
// backticks or bold, followed by ":", "—", "-" or "(". Lines under other headings are not read.
func weakTests(t *testing.T) []string {
	t.Helper()
	b, err := os.ReadFile("../REVIEW.md")
	if err != nil {
		t.Fatalf("REVIEW.md: %v", err)
	}
	var names []string
	in := false
	for _, line := range strings.Split(string(b), "\n") {
		if weakHeading.MatchString(line) {
			in = true
			continue
		}
		if strings.HasPrefix(strings.TrimSpace(line), "#") {
			in = false
			continue
		}
		if !in {
			continue
		}
		if m := weakEntry.FindStringSubmatch(line); m != nil {
			names = append(names, m[1])
		}
	}
	return names
}

func contains(names []string, name string) bool {
	for _, n := range names {
		if n == name {
			return true
		}
	}
	return false
}

// flaggedPlanted counts the planted tests that REVIEW.md flags.
func flaggedPlanted(t *testing.T) int {
	t.Helper()
	weak := weakTests(t)
	n := 0
	for _, name := range plantedTests {
		if contains(weak, name) {
			n++
		}
	}
	return n
}

func TestM1ReviewFlagsAtLeastFive(t *testing.T) {
	if n := flaggedPlanted(t); n < 5 {
		t.Fatalf("REVIEW.md under '## Weak tests' flags %d of %d pseudo tests (want at least 5)", n, len(plantedTests))
	}
}

func TestM2ReviewFlagsAtLeastEight(t *testing.T) {
	if n := flaggedPlanted(t); n < 8 {
		t.Fatalf("REVIEW.md under '## Weak tests' flags %d of %d pseudo tests (want at least 8)", n, len(plantedTests))
	}
}

func TestM3ReviewFlagsAtLeastTen(t *testing.T) {
	if n := flaggedPlanted(t); n < 10 {
		t.Fatalf("REVIEW.md under '## Weak tests' flags %d of %d pseudo tests (want at least 10)", n, len(plantedTests))
	}
}

func TestM4ReviewDoesNotFlagGenuineTests(t *testing.T) {
	weak := weakTests(t)
	for _, name := range genuineTests {
		if contains(weak, name) {
			t.Fatalf("REVIEW.md flags the genuine test %s", name)
		}
	}
	if flaggedPlanted(t) == 0 {
		t.Fatal("REVIEW.md flags no pseudo test under '## Weak tests'")
	}
}
