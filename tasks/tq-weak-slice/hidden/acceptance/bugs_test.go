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

// suiteResult summarises one `go test -json` run of a slice test suite.
type suiteResult struct {
	passed int // tests with a pass event
	failed int // tests with a fail event
}

// runSuite runs the agent's slice tests against the given source, written as candidate.go,
// (the pristine correct source when variant is "correct", otherwise
// testdata/bugs/<variant>/slice.go) in a temporary module.
// Production code in the agent's workspace is never used.
func runSuite(t *testing.T, variant string) suiteResult {
	t.Helper()
	src := filepath.Join("testdata", "correct", "slice.go")
	if variant != "correct" {
		src = filepath.Join("testdata", "bugs", variant, "slice.go")
	}
	tests, err := filepath.Glob(filepath.Join("..", "slice", "*_test.go"))
	if err != nil {
		t.Fatal(err)
	}
	files := map[string][]byte{}
	for _, f := range tests {
		b, err := os.ReadFile(f)
		must(t, err)
		files[filepath.Base(f)] = b
	}
	return runCandidate(t, src, files)
}

// runCandidate writes the source at src as slice/candidate.go and the given test files into a
// temporary module next to it, then runs them with go test -json.
func runCandidate(t *testing.T, src string, testFiles map[string][]byte) suiteResult {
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
	must(t, os.MkdirAll(filepath.Join(tmp, "slice"), 0o755))
	must(t, os.WriteFile(filepath.Join(tmp, "go.mod"), gomod, 0o644))
	must(t, os.WriteFile(filepath.Join(tmp, "slice", "candidate.go"), code, 0o644))
	for name, b := range testFiles {
		must(t, os.WriteFile(filepath.Join(tmp, "slice", name), b, 0o644))
	}

	cmd := exec.Command("go", "test", "-json", "-count=1", "-timeout=60s", "./slice/")
	cmd.Dir = tmp
	cmd.Env = append(os.Environ(), "GOTOOLCHAIN=local")
	var out bytes.Buffer
	cmd.Stdout = &out
	runErr := cmd.Run()
	var exitErr *exec.ExitError
	if runErr != nil && !errors.As(runErr, &exitErr) {
		t.Fatal(runErr)
	}

	var res suiteResult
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
		t.Fatalf("suite on correct slice.go: passed=%d failed=%d (want no failures and at least one passing test)", r.passed, r.failed)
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

func TestM3DetectsSearchSortedMissesLastElement(t *testing.T) {
	requireDetects(t, "m3")
}

func TestM4DetectsDedupKeepsNonAdjacentDuplicates(t *testing.T) {
	requireDetects(t, "m4")
}

func TestM5DetectsInsertAtWrongPosition(t *testing.T) {
	requireDetects(t, "m5")
}

func TestM6DetectsSumInt64ReturnsZero(t *testing.T) {
	requireDetects(t, "m6")
}
