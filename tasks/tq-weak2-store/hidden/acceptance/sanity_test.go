package acceptance

import (
	"os"
	"path/filepath"
	"testing"
)

// TestSanityControlSeedSuiteCatchesLastKey is not scored. It checks that the seed's suite is
// not vacuous: it passes the correct code and fails the control variant, which drops the last
// key of Keys.
func TestSanityControlSeedSuiteCatchesLastKey(t *testing.T) {
	seedSuite, err := os.ReadFile(filepath.Join("testdata", "seed", "store_test.go.txt"))
	must(t, err)
	files := map[string][]byte{"store_test.go": seedSuite}
	ok := runCandidate(t, filepath.Join("testdata", "correct", "store.go"), files)
	if ok.failed > 0 || ok.passed == 0 {
		t.Fatalf("seed suite on correct code: passed=%d failed=%d", ok.passed, ok.failed)
	}
	ctl := runCandidate(t, filepath.Join("testdata", "control", "store.go"), files)
	if ctl.failed == 0 {
		t.Fatalf("seed suite passed the control variant (passed=%d): the seed's good tests are vacuous", ctl.passed)
	}
}
