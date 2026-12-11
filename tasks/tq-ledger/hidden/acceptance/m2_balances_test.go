package acceptance

import (
	"errors"
	"testing"

	"ledger"
)

func TestM2ZeroBalanceAllowed(t *testing.T) {
	l := ledger.New()
	mustOpen(t, l, "a", false)
	mustOpen(t, l, "b", true)
	mustPost(t, l, "fund", pair("b", "a", 100))
	mustPost(t, l, "spend all", pair("a", "b", 100))
	mustBalance(t, l, "a", 0)
	// Going one below zero is refused.
	if _, err := l.Post("one too many", pair("a", "b", 1)); !errors.Is(err, ledger.ErrInsufficientFunds) {
		t.Fatalf("overdraft by 1: %v", err)
	}
	mustBalance(t, l, "a", 0)
}

func TestM2NegativeAllowedAccount(t *testing.T) {
	l := ledger.New()
	mustOpen(t, l, "a", true)
	mustOpen(t, l, "b", false)
	mustPost(t, l, "overdraw", pair("a", "b", 500))
	mustBalance(t, l, "a", -500)
	mustBalance(t, l, "b", 500)
}

func TestM2NetPerAccountWithinTransaction(t *testing.T) {
	l := ledger.New()
	mustOpen(t, l, "a", false)
	mustOpen(t, l, "b", true)
	// a has balance 0: +500 and -500 on a net to 0, which is allowed.
	mustPost(t, l, "net zero", []ledger.Entry{
		{Account: "a", Amount: 500}, {Account: "a", Amount: -500},
	})
	mustBalance(t, l, "a", 0)
	// A net that ends below zero is refused even if an intermediate entry is positive.
	if _, err := l.Post("dips", []ledger.Entry{
		{Account: "a", Amount: 5}, {Account: "a", Amount: -6}, {Account: "b", Amount: 1},
	}); !errors.Is(err, ledger.ErrInsufficientFunds) {
		t.Fatalf("net -1: %v", err)
	}
	mustBalance(t, l, "a", 0)
}

func TestM2AtomicPosting(t *testing.T) {
	l := ledger.New()
	mustOpen(t, l, "a", false)
	mustOpen(t, l, "b", true)
	mustPost(t, l, "fund", pair("b", "a", 100))
	// The second account overdraws the first leg's account: nothing applies.
	if _, err := l.Post("split", []ledger.Entry{
		{Account: "a", Amount: -60}, {Account: "b", Amount: 30}, {Account: "b", Amount: 30}, {Account: "a", Amount: -60}, {Account: "b", Amount: 60},
	}); !errors.Is(err, ledger.ErrInsufficientFunds) {
		t.Fatalf("split overdraw: %v", err)
	}
	mustBalance(t, l, "a", 100)
	mustBalance(t, l, "b", -100)
}
