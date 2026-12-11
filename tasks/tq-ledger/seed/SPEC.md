# ledger specification

`ledger` is an in-memory double-entry ledger written in Go 1.22, using only the
standard library. Its single package lives in the module root (`package ledger`).
The package already declares the full API as compiling stubs: replace the stub
bodies with real implementations. You may add unexported code and extra files.
Do not change exported names, signatures, or error values.

The directory `acceptance/` is reserved: do not create it or put files in it.

## Model

- Amounts are integers in minor units (cents). `int64`.
- An account has a unique non-empty name (compared exactly, case-sensitive), a balance
  (starts at 0), and a flag `allowNegative`.
- A transaction has an id, a description (any string, may be empty) and two or more entries.
  An entry is an account name and a non-zero amount. An amount is positive (debit) or negative (credit).
- A posted transaction is balanced: the amounts of its entries sum to exactly 0.
- Balances change only by posting transactions. The sum of all account balances is always 0.

## API

```go
var (
	ErrEmptyAccountName   error // OpenAccount with ""
	ErrAccountExists      error // OpenAccount with a name already open
	ErrUnknownAccount     error // an account name that was never opened
	ErrTooFewEntries      error // fewer than 2 entries
	ErrZeroAmount         error // an entry amount of 0
	ErrAmountOutOfRange   error // an entry amount with |amount| > MaxAmount
	ErrUnbalanced         error // entry amounts do not sum to 0
	ErrInsufficientFunds  error // an account would go below 0 and does not allow negative balances
	ErrUnknownTransaction error // Reverse with an id that was never posted
	ErrAlreadyReversed    error // Reverse of a transaction that was already reversed
)

const MaxAmount int64 = 1_000_000_000_000_000 // 1e15

type Entry struct {
	Account string
	Amount  int64
}

type Transaction struct {
	ID          uint64
	Description string
	Entries     []Entry
}

type Ledger struct{ /* unexported */ }

func New() *Ledger
func (l *Ledger) OpenAccount(name string, allowNegative bool) error
func (l *Ledger) Balance(account string) (int64, error)
func (l *Ledger) Post(description string, entries []Entry) (uint64, error)
func (l *Ledger) Reverse(id uint64) (uint64, error)
func (l *Ledger) Journal() []Transaction
```

Error messages are free text; only the error values and whether `errors.Is`
matches them are part of the contract.

## Accounts (M1)

- `OpenAccount(name, allowNegative)`: `name == ""` gives `ErrEmptyAccountName`;
  a name that is already open gives `ErrAccountExists`. A failed call changes nothing.
  A new account has balance 0.
- `Balance(account)`: returns the balance, or `ErrUnknownAccount` (balance 0) for an unopened name.

## Posting (M1, M2)

`Post(description, entries)` validates the whole transaction before changing anything.
The checks run in this order and the first failing one is returned:

1. `len(entries) < 2` → `ErrTooFewEntries`
2. for each entry in order: `Amount == 0` → `ErrZeroAmount`; `Amount > MaxAmount` or `Amount < -MaxAmount` → `ErrAmountOutOfRange`
3. for each entry in order: an account name that is not open → `ErrUnknownAccount`
4. the amounts do not sum to exactly 0 → `ErrUnbalanced`
5. for an account that does not allow negative balances, its balance after this transaction
   (the balance plus the **net** of all entries of this transaction for that account) would be below 0
   → `ErrInsufficientFunds`. Several entries for the same account are netted first: an account with
   `+500` and `-500` in one transaction is unchanged, and a balance of exactly 0 is allowed.

A transaction that passes all checks is applied to every account at once. On success `Post`
returns its new id. A failed `Post` changes no balance, and it does not use up an id.

## Journal and ids (M3)

- Transaction ids are `uint64` starting at 1 and increase by 1 for each successful `Post` or `Reverse`
  (no gaps; failed calls use no id).
- `Journal()` returns every posted transaction in id order (oldest first). It returns a copy: the caller may
  modify the result, including its `Entries` slices, without changing the ledger. An empty ledger
  returns an empty, non-nil slice. Entries are kept in the order they were posted.

## Reversal (M4)

`Reverse(id)` posts a new transaction that cancels transaction `id`:

1. no transaction with that id → `ErrUnknownTransaction`
2. transaction `id` was already reversed (by an earlier successful `Reverse`) → `ErrAlreadyReversed`
3. otherwise the reversal is posted as a normal transaction, with the same account and the negated
   amounts of every entry of `id`, and the description `reversal of <id>` (decimal id). It goes through
   the same checks as `Post` (including `ErrInsufficientFunds`), and when it succeeds `Reverse`
   returns its id and marks `id` as reversed. A failed `Reverse` changes nothing.

A reversal is itself a transaction, so it can be reversed too; reversing a reversal is a
normal reversal of that transaction (and marks the reversal, not the original, as reversed).
