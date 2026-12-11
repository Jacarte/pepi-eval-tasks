package acceptance

import (
	"testing"

	"ledger"
)

func TestM3IDsSequentialAndFailedPostUsesNone(t *testing.T) {
	l := ledger.New()
	mustOpen(t, l, "a", true)
	mustOpen(t, l, "b", true)
	if id := mustPost(t, l, "one", pair("a", "b", 1)); id != 1 {
		t.Fatalf("first id = %d, want 1", id)
	}
	if _, err := l.Post("bad", []ledger.Entry{{Account: "a", Amount: 1}}); err == nil {
		t.Fatal("one entry accepted")
	}
	if id := mustPost(t, l, "two", pair("a", "b", 1)); id != 2 {
		t.Fatalf("id after failed post = %d, want 2", id)
	}
}

func TestM3JournalOrderAndContent(t *testing.T) {
	l := ledger.New()
	if j := l.Journal(); j == nil || len(j) != 0 {
		t.Fatalf("empty journal = %#v", j)
	}
	mustOpen(t, l, "a", true)
	mustOpen(t, l, "b", true)
	mustPost(t, l, "first", pair("a", "b", 3))
	mustPost(t, l, "", pair("b", "a", 7))
	j := l.Journal()
	if len(j) != 2 {
		t.Fatalf("journal length %d", len(j))
	}
	if j[0].ID != 1 || j[0].Description != "first" || len(j[0].Entries) != 2 {
		t.Fatalf("tx 1 = %+v", j[0])
	}
	if j[1].ID != 2 || j[1].Description != "" {
		t.Fatalf("tx 2 = %+v", j[1])
	}
	if j[0].Entries[0] != (ledger.Entry{Account: "a", Amount: -3}) || j[0].Entries[1] != (ledger.Entry{Account: "b", Amount: 3}) {
		t.Fatalf("entries of tx 1 = %+v", j[0].Entries)
	}
}

func TestM3JournalIsACopy(t *testing.T) {
	l := ledger.New()
	mustOpen(t, l, "a", true)
	mustOpen(t, l, "b", true)
	mustPost(t, l, "x", pair("a", "b", 4))
	j := l.Journal()
	j[0].Description = "changed"
	j[0].Entries[0].Amount = 999
	j[0].Entries = append(j[0].Entries, ledger.Entry{Account: "a", Amount: 1})
	j = append(j, ledger.Transaction{ID: 99})
	again := l.Journal()
	if len(again) != 1 || again[0].Description != "x" || again[0].Entries[0].Amount != -4 || len(again[0].Entries) != 2 {
		t.Fatalf("ledger changed through the copy: %+v", again)
	}
	mustBalance(t, l, "a", -4)
}

func TestM3JournalSumsToZeroPerTransaction(t *testing.T) {
	l := ledger.New()
	mustOpen(t, l, "a", true)
	mustOpen(t, l, "b", true)
	mustOpen(t, l, "c", true)
	mustPost(t, l, "three", []ledger.Entry{{Account: "a", Amount: -10}, {Account: "b", Amount: 4}, {Account: "c", Amount: 6}})
	for _, tx := range l.Journal() {
		var sum int64
		for _, e := range tx.Entries {
			sum += e.Amount
		}
		if sum != 0 {
			t.Fatalf("tx %d sums to %d", tx.ID, sum)
		}
	}
}
