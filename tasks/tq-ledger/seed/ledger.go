// Package ledger implements an in-memory double-entry ledger. See SPEC.md.
package ledger

import "errors"

var (
	ErrEmptyAccountName   = errors.New("ledger: account name must not be empty")
	ErrAccountExists      = errors.New("ledger: account already exists")
	ErrUnknownAccount     = errors.New("ledger: unknown account")
	ErrTooFewEntries      = errors.New("ledger: a transaction needs at least 2 entries")
	ErrZeroAmount         = errors.New("ledger: entry amount must not be zero")
	ErrAmountOutOfRange   = errors.New("ledger: entry amount out of range")
	ErrUnbalanced         = errors.New("ledger: entries do not sum to zero")
	ErrInsufficientFunds  = errors.New("ledger: insufficient funds")
	ErrUnknownTransaction = errors.New("ledger: unknown transaction")
	ErrAlreadyReversed    = errors.New("ledger: transaction already reversed")
)

var errNotImplemented = errors.New("ledger: not implemented")

// MaxAmount is the largest absolute value of one entry amount, in minor units.
const MaxAmount int64 = 1_000_000_000_000_000

// Entry is one leg of a transaction: a signed amount posted to an account.
type Entry struct {
	Account string
	Amount  int64
}

// Transaction is a posted, balanced set of entries.
type Transaction struct {
	ID          uint64
	Description string
	Entries     []Entry
}

// Ledger holds accounts, balances and the journal.
type Ledger struct{}

// New returns an empty ledger.
func New() *Ledger { return &Ledger{} }

// OpenAccount opens a new account.
func (l *Ledger) OpenAccount(name string, allowNegative bool) error { return errNotImplemented }

// Balance returns the balance of an account.
func (l *Ledger) Balance(account string) (int64, error) { return 0, errNotImplemented }

// Post posts a balanced transaction and returns its id.
func (l *Ledger) Post(description string, entries []Entry) (uint64, error) {
	return 0, errNotImplemented
}

// Reverse posts the cancelling transaction of id and returns its id.
func (l *Ledger) Reverse(id uint64) (uint64, error) { return 0, errNotImplemented }

// Journal returns a copy of all transactions in id order.
func (l *Ledger) Journal() []Transaction { return nil }
