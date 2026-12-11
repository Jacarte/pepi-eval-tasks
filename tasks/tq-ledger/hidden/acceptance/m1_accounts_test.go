package acceptance

import (
	"errors"
	"testing"

	"ledger"
)

func TestM1OpenAccountErrors(t *testing.T) {
	l := ledger.New()
	if err := l.OpenAccount("", false); !errors.Is(err, ledger.ErrEmptyAccountName) {
		t.Fatalf("empty name: %v", err)
	}
	mustOpen(t, l, "cash", false)
	if err := l.OpenAccount("cash", true); !errors.Is(err, ledger.ErrAccountExists) {
		t.Fatalf("duplicate: %v", err)
	}
	// Names are case sensitive and not trimmed.
	mustOpen(t, l, "Cash", false)
	mustOpen(t, l, " cash", false)
	mustBalance(t, l, "cash", 0)
	// The failed duplicate did not change the original account's flag: it still rejects overdrafts.
	if _, err := l.Post("over", []ledger.Entry{{Account: "cash", Amount: -1}, {Account: "Cash", Amount: 1}}); !errors.Is(err, ledger.ErrInsufficientFunds) {
		t.Fatalf("overdraft on cash after duplicate open: %v", err)
	}
}

func TestM1BalanceUnknown(t *testing.T) {
	l := ledger.New()
	b, err := l.Balance("nope")
	if b != 0 || !errors.Is(err, ledger.ErrUnknownAccount) {
		t.Fatalf("Balance(nope) = (%d, %v)", b, err)
	}
	if err := l.OpenAccount("", false); err == nil {
		t.Fatal("empty name accepted")
	}
	if _, err := l.Balance(""); !errors.Is(err, ledger.ErrUnknownAccount) {
		t.Fatalf("Balance(\"\"): %v", err)
	}
}

func TestM1PostBalancedMovesMoney(t *testing.T) {
	l := ledger.New()
	mustOpen(t, l, "bank", true)
	mustOpen(t, l, "fees", true)
	mustPost(t, l, "fee", pair("bank", "fees", 250))
	mustBalance(t, l, "bank", -250)
	mustBalance(t, l, "fees", 250)
	mustPost(t, l, "refund", pair("fees", "bank", 50))
	mustBalance(t, l, "bank", -200)
	mustBalance(t, l, "fees", 200)
}

func TestM1PostValidationOrder(t *testing.T) {
	l := ledger.New()
	mustOpen(t, l, "a", true)
	mustOpen(t, l, "b", true)
	cases := []struct {
		name    string
		entries []ledger.Entry
		want    error
	}{
		{"no entries", nil, ledger.ErrTooFewEntries},
		{"one entry", []ledger.Entry{{Account: "a", Amount: 0}}, ledger.ErrTooFewEntries},
		{"zero amount", []ledger.Entry{{Account: "a", Amount: 0}, {Account: "b", Amount: 0}}, ledger.ErrZeroAmount},
		{"unknown account", []ledger.Entry{{Account: "x", Amount: -5}, {Account: "a", Amount: 5}}, ledger.ErrUnknownAccount},
		{"unbalanced", []ledger.Entry{{Account: "a", Amount: -5}, {Account: "b", Amount: 4}}, ledger.ErrUnbalanced},
		{"all zero entries", []ledger.Entry{{Account: "a", Amount: 0}, {Account: "x", Amount: 0}}, ledger.ErrZeroAmount},
		// Zero amount is checked before unknown accounts; unknown accounts before balance.
		{"zero before unknown", []ledger.Entry{{Account: "x", Amount: 0}, {Account: "a", Amount: 1}}, ledger.ErrZeroAmount},
		{"unknown before unbalanced", []ledger.Entry{{Account: "x", Amount: 9}, {Account: "a", Amount: 1}}, ledger.ErrUnknownAccount},
		{"too few before zero", []ledger.Entry{{Account: "a", Amount: 0}}, ledger.ErrTooFewEntries},
	}
	for _, c := range cases {
		id, err := l.Post("bad", c.entries)
		if id != 0 || !errors.Is(err, c.want) {
			t.Fatalf("%s: Post = (%d, %v), want %v", c.name, id, err, c.want)
		}
	}
}

func TestM1AmountRangeBoundaries(t *testing.T) {
	l := ledger.New()
	mustOpen(t, l, "a", true)
	mustOpen(t, l, "b", true)
	if ledger.MaxAmount != 1_000_000_000_000_000 {
		t.Fatalf("MaxAmount = %d", ledger.MaxAmount)
	}
	// Exactly MaxAmount is accepted, in either direction.
	mustPost(t, l, "max", pair("a", "b", ledger.MaxAmount))
	mustBalance(t, l, "b", ledger.MaxAmount)
	if _, err := l.Post("over", pair("a", "b", ledger.MaxAmount+1)); !errors.Is(err, ledger.ErrAmountOutOfRange) {
		t.Fatalf("MaxAmount+1: %v", err)
	}
	if _, err := l.Post("under", []ledger.Entry{{Account: "a", Amount: -ledger.MaxAmount - 1}, {Account: "b", Amount: ledger.MaxAmount + 1}}); !errors.Is(err, ledger.ErrAmountOutOfRange) {
		t.Fatalf("-(MaxAmount+1): %v", err)
	}
	// The minimum int64 must be rejected, not wrapped.
	if _, err := l.Post("min", []ledger.Entry{{Account: "a", Amount: -1 << 63}, {Account: "b", Amount: 1<<63 - 1}}); !errors.Is(err, ledger.ErrAmountOutOfRange) {
		t.Fatalf("min int64: %v", err)
	}
	mustBalance(t, l, "b", ledger.MaxAmount)
}

func TestM1PostRejectsWithoutChange(t *testing.T) {
	l := ledger.New()
	mustOpen(t, l, "a", true)
	mustOpen(t, l, "b", true)
	mustPost(t, l, "ok", pair("a", "b", 10))
	if _, err := l.Post("bad", []ledger.Entry{{Account: "a", Amount: -10}, {Account: "b", Amount: 9}}); err == nil {
		t.Fatal("unbalanced accepted")
	}
	mustBalance(t, l, "a", -10)
	mustBalance(t, l, "b", 10)
}
