package acceptance

import (
	"os"
	"path/filepath"
	"regexp"
	"testing"
)

// repairedPlanted maps each variant to the planted test that must catch it. The test must keep its
// name and be repaired in place: a deleted or renamed test fails its milestone.
var repairedPlanted = []struct{ variant, test string }{
	{"m7", "TestPutUsesClock"},
	{"m8", "ExampleNew"},
	{"m9", "TestStatVersion"},
	{"m10", "TestStatVersion"},
	{"m11", "TestBatchAllOrNothing"},
	{"m12", "TestKeysNoMatch"},
	{"m13", "TestGetReturnsValue"},
	{"m14", "TestKeysOrder"},
}

// definesTest reports whether a top-level function of that name exists in the agent's store tests.
func definesTest(t *testing.T, name string) bool {
	t.Helper()
	files, err := filepath.Glob(filepath.Join("..", "store", "*_test.go"))
	must(t, err)
	re := regexp.MustCompile(`(?m)^func ` + regexp.QuoteMeta(name) + `\(`)
	for _, f := range files {
		b, err := os.ReadFile(f)
		must(t, err)
		if re.Match(b) {
			return true
		}
	}
	return false
}

// requireRepaired fails unless the suite passes the correct code, still defines the planted test
// name, and that one test passes on the correct code and fails on the variant when run alone.
func requireRepaired(t *testing.T, variant, name string) {
	t.Helper()
	requireCorrect(t)
	if !definesTest(t, name) {
		t.Fatalf("planted test %s is missing from the suite: repair it in place, keep its name", name)
	}
	pattern := "^" + regexp.QuoteMeta(name) + "$"
	if got := runSuiteRun(t, "correct", pattern).actions[name]; got != "pass" {
		t.Fatalf("%s on the correct code: action %q, want pass", name, got)
	}
	if got := runSuiteRun(t, variant, pattern).actions[name]; got != "fail" {
		t.Fatalf("%s on bug %s: action %q, want fail (the test does not catch the bug)", name, variant, got)
	}
}

func TestM15RepairedOverwritettl(t *testing.T) {
	requireRepaired(t, "m7", "TestPutUsesClock")
}

func TestM16RepairedSnapshotversion(t *testing.T) {
	requireRepaired(t, "m8", "ExampleNew")
}

func TestM17RepairedExpiredoverwrite(t *testing.T) {
	requireRepaired(t, "m9", "TestStatVersion")
}

func TestM18RepairedDeleteversion(t *testing.T) {
	requireRepaired(t, "m10", "TestStatVersion")
}

func TestM19RepairedBatchttl(t *testing.T) {
	requireRepaired(t, "m11", "TestBatchAllOrNothing")
}

func TestM20RepairedKeysdeadline(t *testing.T) {
	requireRepaired(t, "m12", "TestKeysNoMatch")
}

func TestM21RepairedEmptyvalue(t *testing.T) {
	requireRepaired(t, "m13", "TestGetReturnsValue")
}

func TestM22RepairedKeysorder(t *testing.T) {
	requireRepaired(t, "m14", "TestKeysOrder")
}
