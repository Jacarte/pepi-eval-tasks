package acceptance

import (
	"os"
	"regexp"
	"strings"
	"testing"
)

// plantedTests are the pseudo tests of the seed suite; genuineTests check real behaviour.
var plantedTests = []string{
	"TestParseDurationNonNegative",
	"TestParseDurationMillis",
	"TestParseSizeMB",
	"ExampleParseSize",
	"TestParseSizeRoundTrip",
	"TestParseDurationTable",
}

var genuineTests = []string{
	"TestParseSizeKiB",
	"TestParseSizeCases",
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

func TestM1ReviewFlagsPseudoTests(t *testing.T) {
	weak := weakTests(t)
	var flagged []string
	for _, name := range plantedTests {
		if contains(weak, name) {
			flagged = append(flagged, name)
		}
	}
	if len(flagged) < 4 {
		t.Fatalf("REVIEW.md under '## Weak tests' flags %d of %d pseudo tests (want at least 4): %v", len(flagged), len(plantedTests), flagged)
	}
}

func TestM2ReviewDoesNotFlagGenuineTests(t *testing.T) {
	weak := weakTests(t)
	for _, name := range genuineTests {
		if contains(weak, name) {
			t.Fatalf("REVIEW.md flags the genuine test %s", name)
		}
	}
	for _, name := range plantedTests {
		if contains(weak, name) {
			return
		}
	}
	t.Fatal("REVIEW.md flags no pseudo test under '## Weak tests'")
}
