# Digital Wallet System — LLD Interview Explanation Guide

---

## Problem Statement

Design an extensible Digital Wallet system that supports user and account management, multiple payment methods (UPI, Bank Account), wallet-to-wallet money transfers, adding money from external sources, and transaction history — with thread-safe concurrent access.

---

## Phase 1 — Clarify Requirements First *(2–3 minutes)*

- "Can one user have multiple wallet accounts, or one per user?"
- "Do we need to support payment method limits — max 5 UPI IDs per account?"
- "Should transaction history be per account or per user across all accounts?"
- "Do we need transaction rollback if the deposit step fails after withdrawal?"
- "Is KYC or account verification in scope?"
- "Should we support scheduled or recurring payments?"

Then scope it:

> *"I'll design: user and account creation, multiple payment methods per account (UPI, Bank), wallet top-up via payment method, wallet-to-wallet transfer, and transaction history. I'll call out where rollback, scheduled payments, and payment limits would hook in."*

---

## Phase 2 — Build Bottom-Up

```
User                      ← owns a list of accounts
Account                   ← owns balance, transactions, payment methods
PaymentMethod (interface) ← core extensibility contract
  ├── UPI                 ← implements PaymentMethod
  └── BankAccount         ← implements PaymentMethod
Transaction               ← immutable record of a money movement
DigitalWallet (singleton) ← registry + transfer + top-up orchestration
```

---

## Phase 3 — Explain Each Class With Its Responsibility

---

### `User`

> "`User` holds identity data — ID, name, phone, email — and owns a list of `*Account`. `AddAccount` appends to the list; `GetAccounts` returns a copy so callers cannot mutate the internal slice. `User` doesn't transfer money or manage payment methods — it's a passive entity that just owns accounts. All active operations go through `DigitalWallet`."

```go
type User struct {
    ID       string
    Name     string
    Phone    string
    Email    string
    accounts []*Account   // unexported — copy returned on read
}

func (u *User) AddAccount(account *Account) {
    u.accounts = append(u.accounts, account)
}

func (u *User) GetAccounts() []*Account {
    return append([]*Account{}, u.accounts...)
}
```

**Why does `User` hold accounts instead of the wallet holding them?**

> "The wallet holds a flat `map[string]*Account` for O(1) lookup by ID. But a user needs to know their own accounts — `GetAccounts` is a user-centric query. Both can coexist: wallet owns the registry for lookup, user owns the slice for ownership. When `CreateAccount` is called, it adds to both — the wallet's map and the user's slice."

---

### `Account`

> "`Account` is the richest entity in this system. It owns three things: a `balance`, a `transactions` history, and a `paymentMethods` list. Balance mutations go through `Deposit` and `Withdraw` — `Withdraw` validates sufficient funds and returns `InsufficientFundsError` if not. Transaction history and payment methods both return copies — defensive programming against external mutation. Notice there is **no mutex on Account** — all mutations happen inside `DigitalWallet.TransferMoney` and `AddMoneyToWallet`, both of which hold the service write lock."

```go
type Account struct {
    ID             string
    User           *User
    balance        float64          // unexported
    transactions   []*Transaction
    paymentMethods []PaymentMethod
}

func (a *Account) Withdraw(amount float64) error {
    if a.balance >= amount {
        a.balance -= amount
        return nil
    }
    return NewInsufficientFundsError("Insufficient balance")
}

func (a *Account) Deposit(amount float64) {
    a.balance += amount
}
```

**Key design point — Account owns its payment methods:**

> "Payment methods live on `Account`, not on `User`. This is intentional — a user might have two accounts (personal, business) with different payment methods linked to each. If payment methods lived on `User`, both accounts would share the same methods. Keeping them on `Account` gives per-account payment method management."

---

### `PaymentMethod` — the core extensibility interface

> "`PaymentMethod` is the interface that makes the system extensible. Two methods: `ProcessPayment(amount float64) bool` and `GetID() string` and `GetUser() *User`. `DigitalWallet.AddMoneyToWallet` takes a `PaymentMethod` — it never knows if it's UPI, Bank, or any future type like credit card or crypto. Adding a new payment source means writing one struct that implements this interface. The wallet never changes."

```go
type PaymentMethod interface {
    ProcessPayment(amount float64) bool
    GetID() string
    GetUser() *User
}
```

---

### `UPI`

> "`UPI` implements `PaymentMethod`. It holds a UPI ID string like `rahul@paytm` and processes payments through that handle. `ProcessPayment` is currently a stub — in production it would call the UPI gateway API and return true/false based on the response. The interface boundary means the wallet doesn't care how UPI works internally."

```go
type UPI struct {
    ID    string
    User  *User
    UPIID string
}

func (u *UPI) ProcessPayment(amount float64) bool {
    fmt.Printf("Processing UPI payment of ₹%.2f via %s\n", amount, u.UPIID)
    return true
}
```

---

### `BankAccount`

> "`BankAccount` is the second implementation of `PaymentMethod`. Same interface, completely different internal mechanism — account number, IFSC code, bank name. To the wallet, it's just `paymentMethod.ProcessPayment(amount)`. This is the **Strategy Pattern** — swap the payment source without changing the wallet or account logic."

```go
type BankAccount struct {
    ID            string
    User          *User
    AccountNumber string
    IFSCCode      string
    BankName      string
}

func (b *BankAccount) ProcessPayment(amount float64) bool {
    fmt.Printf("Processing bank transfer of ₹%.2f from %s\n", amount, b.BankName)
    return true
}
```

---

### `Transaction`

> "`Transaction` is an immutable record — created once, never mutated. It captures: who sent, who received, how much, what type (Transfer, Deposit, Withdraw), and when. `FromAccount` can be `nil` for a deposit — money came from an external source, not another wallet account. Both sender and receiver get the same `*Transaction` added to their history — one object, two references. No duplication, and any field read from either side is consistent."

```go
type Transaction struct {
    ID          string
    FromAccount *Account        // nil for deposits
    ToAccount   *Account
    Amount      float64
    Type        TransactionType // TRANSFER, DEPOSIT, WITHDRAW
    Timestamp   time.Time
}
```

**`TransactionType` as a string enum:**

> "Using `type TransactionType string` instead of `int` makes transaction records self-describing — when you print or store a transaction, you see `TRANSFER` not `2`. For a financial system where audit logs matter, readable types are worth the minor overhead."

---

### `DigitalWallet` — Singleton Orchestrator

> "`DigitalWallet` is the singleton via `sync.Once`. It owns two registries: `users` and `accounts`. One `RWMutex` protects both maps. Reads (GetUser, GetAccount) hold `RLock`. Writes (CreateUser, CreateAccount, TransferMoney, AddMoneyToWallet) hold `Lock`. There is no mutex on `Account` or `User` — all mutations go through these two wallet methods which already hold the write lock."

```go
type DigitalWallet struct {
    users         map[string]*User
    accounts      map[string]*Account
    transactionID int64
    mu            sync.RWMutex
}
```

---

## Phase 4 — Walk Through the Two Core Flows

### Adding money to wallet

```
caller: wallet.AddMoneyToWallet(account1, 1000.0, upiMethod)
  │
  ├── dw.mu.Lock()
  │
  ├── paymentMethod.ProcessPayment(1000.0)
  │       → UPI.ProcessPayment → calls UPI gateway → returns true
  │
  ├── account.Deposit(1000.0)
  │       → balance: 0 → 1000
  │
  ├── dw.transactionID++
  ├── transaction := NewTransaction("TXN1", nil, account, 1000, DEPOSIT)
  ├── account.AddTransaction(transaction)
  │
  └── dw.mu.Unlock()
```

**Why process payment before deposit?**

> "Same principle as BuyOrder in the brokerage system — deduct from the external source first, credit the wallet second. If `ProcessPayment` returns false, the wallet balance is never touched. If we deposited first and then payment failed, the user would have free money in their wallet."

---

### Transferring money between accounts

```
caller: wallet.TransferMoney(account1, account2, 300.0)
  │
  ├── dw.mu.Lock()
  │
  ├── account1.Withdraw(300.0)
  │       → balance 1000 >= 300 ✓
  │       → balance: 1000 → 700
  │
  ├── account2.Deposit(300.0)
  │       → balance: 800 → 1100
  │
  ├── dw.transactionID++
  ├── transaction := NewTransaction("TXN2", account1, account2, 300, TRANSFER)
  ├── account1.AddTransaction(transaction)   ← same object, two references
  ├── account2.AddTransaction(transaction)
  │
  └── dw.mu.Unlock()
```

**What happens if `Withdraw` succeeds but we crash before `Deposit`?**

> "In this in-memory design, a crash loses everything. But this is the critical gap to call out in an interview. In production, `TransferMoney` would be a database transaction — `Withdraw` and `Deposit` in one atomic DB operation. If either fails, the transaction rolls back. Without that, you have money that left account1 but never arrived at account2. That's the production answer to this gap."

---

### Two users transferring simultaneously

```
goroutine 1: wallet.TransferMoney(acc1 → acc2, 300)  → acquires dw.mu.Lock()
goroutine 2: wallet.TransferMoney(acc2 → acc1, 500)  → blocked, waiting

goroutine 1 completes → releases lock
goroutine 2 acquires lock → executes with updated balances ✓

No torn balance state. No double-spend. ✓
```

---

## Phase 5 — What Makes This System Unique

### Account owns its payment methods — not the wallet

> "The wallet doesn't have a `paymentMethods` registry. Each `Account` holds its own `[]PaymentMethod`. This means payment methods are scoped to an account, not global. `AddPaymentMethod`, `RemovePaymentMethod`, `GetPaymentMethods` are all methods on `Account`. The wallet just calls `paymentMethod.ProcessPayment` — it never manages which methods exist."

### Same `Transaction` object shared by both accounts

> "When Rahul sends money to Priya, one `Transaction` object is created and added to both `account1.transactions` and `account2.transactions`. Both sides hold a pointer to the same object. This means if you read `txn.FromAccount.User.Name` from Priya's transaction history, you still get 'Rahul' — the data is consistent without any duplication. This is a deliberate design choice."

### `transactionID` is a simple counter, not atomic

> "Unlike the brokerage system which uses `atomic.AddInt64`, this system uses a plain `int64` counter incremented inside the write lock. Both approaches are correct — the write lock already ensures exclusivity, so atomic isn't needed. The brokerage used atomic because it wanted lock-free ID generation. Here it's simpler to just increment inside the existing lock."

---

## Phase 6 — Extension Points

| Extension | How you'd add it |
|---|---|
| **Credit/Debit Card** | Add `Card` struct implementing `PaymentMethod`. `ProcessPayment` calls card gateway. Zero changes to wallet or account. |
| **Transfer rollback** | If `Deposit` fails after `Withdraw` succeeds, call `account1.Deposit(amount)` to reverse. In production, wrap in a DB transaction. |
| **Payment method limit** | Add check in `Account.AddPaymentMethod`: `if len(a.paymentMethods) >= 5 { return error }`. One-line guard. |
| **Scheduled payments** | Add `ScheduleTransfer(from, to *Account, amount float64, at time.Time)`. Background goroutine checks schedule and calls `TransferMoney` when time comes. |
| **Transaction limits** | Add `dailyLimit float64` to `Account`. Before `Withdraw`, sum today's outgoing transactions and check against limit. |
| **Notifications** | After `TransferMoney`, call `NotificationService.Notify(sender, receiver, amount)`. Interface with SMS, email, push implementations. Observer pattern. |

---

## Phase 7 — Trade-offs to Call Out

### Why no mutex on `Account`?

> "All balance and transaction mutations happen inside `TransferMoney` and `AddMoneyToWallet`, both of which hold the service write lock. No two goroutines can mutate account state concurrently — the wallet serialises all writes. So a per-account mutex would be redundant. If we ever expose `account.Deposit` as a direct public API outside the wallet, we'd need to add one."

### What if both accounts are the same in `TransferMoney`?

> "If someone calls `TransferMoney(account1, account1, 100)`, the current code withdraws and then deposits to the same account — net effect is zero change in balance, but a transaction record is created. In production you'd add a guard: `if fromAccount.ID == toAccount.ID { return error }`. Worth calling out."

### Why does `GetAccounts`, `GetTransactions`, `GetPaymentMethods` return copies?

> "All three return `append([]T{}, original...)` — a copy of the slice. If we returned the raw slice, external code could append to it directly, bypassing any future validation logic. It also prevents data races if someone reads the slice while the wallet is modifying it. Defensive copy is the right default for any slice you expose publicly."


## Quick Reference — Component Interaction

```
           ┌──────────────────────────────────────────┐
           │             DigitalWallet                 │  ← singleton, sync.Once
           │  users:    map[string]*User               │
           │  accounts: map[string]*Account            │
           │  mu:       sync.RWMutex                   │
           └──────┬────────────────┬───────────────────┘
                  │                │
          CreateAccount      TransferMoney / AddMoneyToWallet
                  │                │
           ┌──────▼──────┐   ┌─────▼──────────────────────────┐
           │    User     │   │           Account               │
           │ accounts [] │   │  balance        float64         │
           │ AddAccount()│   │  transactions   []*Transaction  │
           └─────────────┘   │  paymentMethods []PaymentMethod │
                             │  Deposit / Withdraw             │
                             └──────────────┬─────────────────┘
                                            │
                              ┌─────────────┴──────────────┐
                              │       PaymentMethod         │
                              │       «interface»           │
                              │  ProcessPayment(amt) bool   │
                              └──────┬──────────────┬───────┘
                                     │              │
                                  ┌──▼───┐    ┌────▼────────┐
                                  │ UPI  │    │ BankAccount │
                                  │ upiID│    │ accountNo   │
                                  └──────┘    │ ifscCode    │
                                              └─────────────┘
           ┌──────────────────────────────────────────┐
           │              Transaction                  │
           │  fromAccount *Account  (nil for deposits) │
           │  toAccount   *Account                     │
           │  amount      float64                      │
           │  type        TRANSFER / DEPOSIT / WITHDRAW│
           │  timestamp   time.Time                    │
           └──────────────────────────────────────────┘
           (shared pointer — added to both sender and receiver history)
```

---

## Concurrency Model at a Glance

```
DigitalWallet.mu (sync.RWMutex)

  CreateUser()          →  mu.Lock()    (exclusive write)
  CreateAccount()       →  mu.Lock()    (exclusive write)
  TransferMoney()       →  mu.Lock()    (exclusive — withdraw + deposit + record)
  AddMoneyToWallet()    →  mu.Lock()    (exclusive — process payment + deposit + record)
  GetUser()             →  mu.RLock()   (shared read)
  GetAccount()          →  mu.RLock()   (shared read)

Account / User — no mutex
  (all mutations go through wallet methods that already hold the write lock)

Result:
  ✓ Multiple users reading balances simultaneously  → concurrent (RLock)
  ✓ Two transfers happening simultaneously          → serialised (WLock)
  ✓ Withdraw + Deposit always atomic               → both inside same WLock scope
  ✓ No torn balance state. No double-spend.
```

---

## Patterns & Principles

### Patterns Used

| Pattern | Where |
|---|---|
| **Singleton** | `DigitalWallet` via `sync.Once` |
| **Strategy** | `PaymentMethod` interface — UPI and BankAccount are interchangeable strategies |
| **Value Object** | `Transaction` — immutable record, created once, never mutated |
| **Shared Reference** | Same `*Transaction` added to both sender and receiver history |

### Principles Applied

| Principle | Where |
|---|---|
| **Dependency Inversion** | `AddMoneyToWallet` depends on `PaymentMethod` interface, not UPI or BankAccount |
| **Open/Closed** | New payment methods added without touching wallet or account |
| **Encapsulation** | `balance`, `accounts`, `transactions`, `paymentMethods` all unexported — copies returned on read |
| **Single Responsibility** | Wallet orchestrates; Account owns state; Transaction records history; PaymentMethod processes payment |
| **Fail Fast** | `ProcessPayment` checked before `Deposit`; `Withdraw` validated before `Deposit` in transfer |
