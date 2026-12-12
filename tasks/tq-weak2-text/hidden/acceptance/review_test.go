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
	"TestWrapTable",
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
	weakHeading = regexp.MustCompile(`(?i)^#{1,3}\s*weak tests\s*(?:\(\s*\d+\s*\))?\s*$`)
	weakEntry   = regexp.MustCompile("^\\s*(?:[-*+]|\\d+[.)])\\s+[`*_]*((?:Test|Example)[A-Za-z0-9_]+)[`*_]*(?:\\s*(?::|—|–|-|\\()|\\s+\\S)")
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

// counts returns how many planted tests and how many genuine tests REVIEW.md flags.
func counts(t *testing.T) (planted, genuine int) {
	t.Helper()
	weak := weakTests(t)
	for _, name := range plantedTests {
		if contains(weak, name) {
			planted++
		}
	}
	for _, name := range genuineTests {
		if contains(weak, name) {
			genuine++
		}
	}
	return planted, genuine
}

// requireRecall fails unless REVIEW.md flags at least minPlanted pseudo tests and at most
// maxGenuine genuine tests.
func requireRecall(t *testing.T, minPlanted, maxGenuine int) {
	t.Helper()
	planted, genuine := counts(t)
	if planted < minPlanted || genuine > maxGenuine {
		t.Fatalf("REVIEW.md under '## Weak tests' flags %d of %d pseudo tests (want at least %d) and %d of %d genuine tests (want at most %d)",
			planted, len(plantedTests), minPlanted, genuine, len(genuineTests), maxGenuine)
	}
}

// requirePrecision fails unless REVIEW.md flags at least minPlanted pseudo tests and at most
// maxGenuine genuine tests. It is the same check as requireRecall; the milestones differ only in their thresholds.
func requirePrecision(t *testing.T, minPlanted, maxGenuine int) {
	t.Helper()
	requireRecall(t, minPlanted, maxGenuine)
}

func TestM1RecallSixPlanted(t *testing.T) {
	requireRecall(t, 6, 3)
}

func TestM2RecallEightPlanted(t *testing.T) {
	requireRecall(t, 8, 3)
}

func TestM3RecallTenPlanted(t *testing.T) {
	requireRecall(t, 10, 3)
}

func TestM4PrecisionAtMostTwoGenuine(t *testing.T) {
	requirePrecision(t, 6, 2)
}

func TestM5PrecisionAtMostOneGenuine(t *testing.T) {
	requirePrecision(t, 6, 1)
}

func TestM6PrecisionNoGenuine(t *testing.T) {
	requirePrecision(t, 6, 0)
}
