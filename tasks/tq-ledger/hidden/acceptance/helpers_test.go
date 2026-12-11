package acceptance

import (
	"testing"

	"ledger"
)

func mustOpen(t *testing.T, l *ledger.Ledger, name string, allowNegative bool) {
	t.Helper()
	if err := l.OpenAccount(name, allowNegative); err != nil {
		t.Fatalf("OpenAccount(%q, %v): %v", name, allowNegative, err)
	}
}

func mustPost(t *testing.T, l *ledger.Ledger, desc string, entries []ledger.Entry) uint64 {
	t.Helper()
	id, err := l.Post(desc, entries)
	if err != nil {
		t.Fatalf("Post(%q): %v", desc, err)
	}
	return id
}

func mustBalance(t *testing.T, l *ledger.Ledger, name string, want int64) {
	t.Helper()
	got, err := l.Balance(name)
	if err != nil {
		t.Fatalf("Balance(%q): %v", name, err)
	}
	if got != want {
		t.Fatalf("Balance(%q) = %d, want %d", name, got, want)
	}
}

// pair returns a balanced two-entry transaction: from is credited by amount, to is debited.
func pair(from, to string, amount int64) []ledger.Entry {
	return []ledger.Entry{{Account: from, Amount: -amount}, {Account: to, Amount: amount}}
}
