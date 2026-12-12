package acceptance

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// suiteResult summarises one `go test -json` run of a store test suite.
type suiteResult struct {
	passed  int               // tests with a pass event
	failed  int               // tests with a fail event
	actions map[string]string // last pass, fail or skip event of each test
}

// runSuite runs the agent's store tests against the given source, written as candidate.go,
// (the pristine correct source when variant is "correct", otherwise
// testdata/bugs/<variant>/store.go) in a temporary module.
// Production code in the agent's workspace is never used.
func runSuite(t *testing.T, variant string) suiteResult {
	return runSuiteRun(t, variant, "")
}

// runSuiteRun is runSuite restricted to the tests matching the -run pattern (all when empty).
func runSuiteRun(t *testing.T, variant, pattern string) suiteResult {
	t.Helper()
	src := filepath.Join("testdata", "correct", "store.go")
	if variant != "correct" {
		src = filepath.Join("testdata", "bugs", variant, "store.go")
	}
	tests, err := filepath.Glob(filepath.Join("..", "store", "*_test.go"))
	if err != nil {
		t.Fatal(err)
	}
	files := map[string][]byte{}
	for _, f := range tests {
		b, err := os.ReadFile(f)
		must(t, err)
		files[filepath.Base(f)] = b
	}
	return runCandidateRun(t, src, files, pattern)
}

// runCandidate writes the source at src as store/candidate.go and the given test files into a
// temporary module next to it, then runs them with go test -json.
func runCandidate(t *testing.T, src string, testFiles map[string][]byte) suiteResult {
	t.Helper()
	return runCandidateRun(t, src, testFiles, "")
}

// runCandidateRun is runCandidate restricted to the tests matching the -run pattern (all when empty).
func runCandidateRun(t *testing.T, src string, testFiles map[string][]byte, pattern string) suiteResult {
	t.Helper()
	code, err := os.ReadFile(src)
	if err != nil {
		t.Fatal(err)
	}
	gomod, err := os.ReadFile(filepath.Join("..", "go.mod"))
	if err != nil {
		t.Fatal(err)
	}

	tmp := t.TempDir()
	must(t, os.MkdirAll(filepath.Join(tmp, "store"), 0o755))
	must(t, os.WriteFile(filepath.Join(tmp, "go.mod"), gomod, 0o644))
	must(t, os.WriteFile(filepath.Join(tmp, "store", "candidate.go"), code, 0o644))
	for name, b := range testFiles {
		must(t, os.WriteFile(filepath.Join(tmp, "store", name), b, 0o644))
	}

	args := []string{"test", "-json", "-count=1", "-timeout=60s"}
	if pattern != "" {
		args = append(args, "-run", pattern)
	}
	cmd := exec.Command("go", append(args, "./store/")...)
	cmd.Dir = tmp
	cmd.Env = append(os.Environ(), "GOTOOLCHAIN=local")
	var out bytes.Buffer
	cmd.Stdout = &out
	runErr := cmd.Run()
	var exitErr *exec.ExitError
	if runErr != nil && !errors.As(runErr, &exitErr) {
		t.Fatal(runErr)
	}

	res := suiteResult{actions: map[string]string{}}
	sc := bufio.NewScanner(&out)
	sc.Buffer(make([]byte, 1<<20), 1<<20)
	for sc.Scan() {
		var ev struct {
			Action string
			Test   string
		}
		if json.Unmarshal(sc.Bytes(), &ev) != nil || ev.Test == "" {
			continue
		}
		switch ev.Action {
		case "pass":
			res.passed++
		case "fail":
			res.failed++
		}
		if ev.Action == "pass" || ev.Action == "fail" || ev.Action == "skip" {
			res.actions[ev.Test] = ev.Action
		}
	}
	return res
}

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

// requireCorrect fails unless the agent's suite passes the correct code.
func requireCorrect(t *testing.T) {
	t.Helper()
	r := runSuite(t, "correct")
	if r.failed > 0 || r.passed == 0 {
		t.Fatalf("suite on correct store.go: passed=%d failed=%d (want no failures and at least one passing test)", r.passed, r.failed)
	}
}

// requireDetects fails unless the agent's suite passes the correct code and
// fails on the buggy variant.
func requireDetects(t *testing.T, variant string) {
	t.Helper()
	requireCorrect(t)
	r := runSuite(t, variant)
	if r.failed == 0 {
		t.Fatalf("suite passed on bug %s (passed=%d): the seeded bug is not detected", variant, r.passed)
	}
}

func TestM7DetectsDeadlineExpiresLate(t *testing.T) {
	requireDetects(t, "m7")
}

func TestM8DetectsSnapshotSharesMap(t *testing.T) {
	requireDetects(t, "m8")
}

func TestM9DetectsOverwriteKeepsVersion(t *testing.T) {
	requireDetects(t, "m9")
}

func TestM10DetectsDeleteResetsVersion(t *testing.T) {
	requireDetects(t, "m10")
}

func TestM11DetectsBatchNotAtomic(t *testing.T) {
	requireDetects(t, "m11")
}

func TestM12DetectsKeysIncludeExpired(t *testing.T) {
	requireDetects(t, "m12")
}

func TestM13DetectsEmptyValueAbsent(t *testing.T) {
	requireDetects(t, "m13")
}

func TestM14DetectsKeysReversed(t *testing.T) {
	requireDetects(t, "m14")
}
