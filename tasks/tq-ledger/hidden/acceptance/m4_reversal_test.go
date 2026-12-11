package acceptance

import (
	"errors"
	"testing"

	"ledger"
)

func TestM4ReverseCancels(t *testing.T) {
	l := ledger.New()
	mustOpen(t, l, "a", false)
	mustOpen(t, l, "b", false)
	mustOpen(t, l, "c", true)
	mustPost(t, l, "seed", pair("c", "a", 100))
	id := mustPost(t, l, "pay", pair("a", "b", 40))
	rid, err := l.Reverse(id)
	if err != nil {
		t.Fatalf("Reverse: %v", err)
	}
	if rid != 3 {
		t.Fatalf("reversal id = %d, want 3", rid)
	}
	mustBalance(t, l, "a", 100)
	mustBalance(t, l, "b", 0)
	j := l.Journal()
	rev := j[2]
	if rev.ID != 3 || rev.Description != "reversal of 2" {
		t.Fatalf("reversal tx = %+v", rev)
	}
	want := []ledger.Entry{{Account: "a", Amount: 40}, {Account: "b", Amount: -40}}
	if len(rev.Entries) != 2 || rev.Entries[0] != want[0] || rev.Entries[1] != want[1] {
		t.Fatalf("reversal entries = %+v", rev.Entries)
	}
}

func TestM4ReverseErrors(t *testing.T) {
	l := ledger.New()
	mustOpen(t, l, "a", true)
	mustOpen(t, l, "b", true)
	id := mustPost(t, l, "x", pair("a", "b", 1))
	for _, bad := range []uint64{0, id + 1, 1000} {
		if rid, err := l.Reverse(bad); rid != 0 || !errors.Is(err, ledger.ErrUnknownTransaction) {
			t.Fatalf("Reverse(%d) = (%d, %v)", bad, rid, err)
		}
	}
	if _, err := l.Reverse(id); err != nil {
		t.Fatalf("first reverse: %v", err)
	}
	if rid, err := l.Reverse(id); rid != 0 || !errors.Is(err, ledger.ErrAlreadyReversed) {
		t.Fatalf("second reverse = (%d, %v)", rid, err)
	}
	if len(l.Journal()) != 2 {
		t.Fatalf("journal length after refused reversal = %d", len(l.Journal()))
	}
}

func TestM4ReverseInsufficientFundsChangesNothing(t *testing.T) {
	l := ledger.New()
	mustOpen(t, l, "a", true)
	mustOpen(t, l, "b", false)
	id := mustPost(t, l, "lend", pair("a", "b", 50))
	mustPost(t, l, "spend", pair("b", "a", 30))
	// Reversing the first transaction would debit b by 50 but b has only 20.
	if rid, err := l.Reverse(id); rid != 0 || !errors.Is(err, ledger.ErrInsufficientFunds) {
		t.Fatalf("Reverse = (%d, %v), want insufficient funds", rid, err)
	}
	mustBalance(t, l, "b", 20)
	if _, err := l.Reverse(id); !errors.Is(err, ledger.ErrInsufficientFunds) {
		t.Fatalf("retry should still be refused, got %v", err)
	}
}

func TestM4ReverseExactBalanceAllowed(t *testing.T) {
	l := ledger.New()
	mustOpen(t, l, "a", true)
	mustOpen(t, l, "b", false)
	id := mustPost(t, l, "lend", pair("a", "b", 50))
	mustPost(t, l, "spend", pair("b", "a", 20))
	// b holds 30 after the spend; the reversal debits it by 50, so it is refused.
	if _, err := l.Reverse(id); !errors.Is(err, ledger.ErrInsufficientFunds) {
		t.Fatalf("want insufficient funds, got %v", err)
	}
	mustPost(t, l, "repay", pair("a", "b", 20))
	if rid, err := l.Reverse(id); err != nil || rid == 0 {
		t.Fatalf("Reverse with exact balance: (%d, %v)", rid, err)
	}
	mustBalance(t, l, "b", 0)
}

func TestM4ReversalOfReversal(t *testing.T) {
	l := ledger.New()
	mustOpen(t, l, "a", true)
	mustOpen(t, l, "b", true)
	id := mustPost(t, l, "x", pair("a", "b", 9))
	rid, err := l.Reverse(id)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := l.Reverse(rid); err != nil {
		t.Fatalf("reversing the reversal: %v", err)
	}
	mustBalance(t, l, "a", -9)
	mustBalance(t, l, "b", 9)
	if _, err := l.Reverse(rid); !errors.Is(err, ledger.ErrAlreadyReversed) {
		t.Fatalf("second reversal of reversal: %v", err)
	}
	if _, err := l.Reverse(id); !errors.Is(err, ledger.ErrAlreadyReversed) {
		t.Fatalf("original again: %v", err)
	}
}
