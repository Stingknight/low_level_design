# Splitwise — LLD Interview Explanation Guide

---

## Problem Statement

Design a simplified Splitwise system that supports user management, group-based expense tracking, multiple split strategies (equal, percentage), balance management, and settlement between users.

---

## The Mental Model: Think Out Loud, Not Just Present

> Interviewers don't just want to hear **what** you designed — they want to see **how** you think.
> The best candidates narrate their reasoning, not just their conclusions.

Structure your walkthrough in these phases:

---

## Phase 1 — Clarify Requirements First *(2–3 minutes)*

Before drawing anything, ask clarifying questions. This signals seniority. Good ones for this problem:

- "Should splits only be equal and percentage-based, or also exact amount splits?"
- "Do we need group-level settlement or just pairwise settlement between users?"
- "Should we support expense deletion or editing after the fact?"
- "Is there a notification system when someone owes money?"
- "Is this a single-instance system or multi-tenant (multiple independent groups)?"

Then explicitly say:

> *"I'll scope this to: user and group management, equal and percentage splits, balance tracking per user pair, and pairwise settlement. I'll note extension points for exact splits, debt simplification, and notifications as I go."*

This shows you can scope ambiguity rather than just diving in.

---

## Phase 2 — Start With the Core Entities, Not the Service

Most candidates jump straight to `SplitwiseService`. Don't. Start with the **smallest meaningful units** — `User`, `Split`, and `Expense`. This shows bottom-up thinking.

**Say something like:**

> "The atomic units here are `User`, `Split`, and `Expense`. `User` stores identity and balances. `Split` is a Strategy interface that represents how one person's share is calculated. `Expense` is the transaction record. `Group` aggregates users and expenses. Only then does `SplitwiseService` come in as the orchestrator — a Singleton that ties everything together."

Build upward:

```
User
Split (interface) → EqualSplit / PercentSplit
Expense → holds PaidBy (*User) + Splits ([]Split)
Group → holds Members ([]*User) + Expenses ([]*Expense)
SplitwiseService → orchestrates all of the above (Singleton)
```

---

## Phase 3 — Explain Each Class With Its *Responsibility*, Not Just Its Fields

Don't just list fields. Frame each class around what **decision** it owns.

---

### `User`

> "`User` stores identity and a balance map. The balance map is keyed by `'userID1:userID2'` and stores how much `user1` is owed by `user2`. Positive means user1 is owed money; negative means user1 owes money. This directional balance design avoids a separate `Balance` entity and keeps settlement O(1) per pair."

```go
type User struct {
    ID       string
    Name     string
    Balances map[string]float64   // key: "ownerID:otherID", value: net amount
}
```

**Key design point to call out:**

> "The balance map lives on `User`, not on `SplitwiseService`. This is a deliberate **ownership decision** — a user's financial state is personal data and belongs to the user. The service just updates it; it doesn't own it."

---

### `Split` (Interface — Strategy Pattern)

> "`Split` is a **Strategy interface** — the most important design decision in this problem. Each split type knows how to calculate one person's share. `SplitwiseService` never uses conditionals to decide how to split — it calls `split.GetAmount()` polymorphically. This is **Open/Closed**: adding an exact-amount split means writing one new struct, zero changes to the service."

```go
type Split interface {
    GetAmount() float64
    SetAmount(amount float64)
    GetUser() *User
}
```

**Why `SetAmount` is on the interface:**

> "`SetAmount` exists because the service *computes* the amount after the split is created. `EqualSplit` doesn't know the total at construction time — only `SplitwiseService` does, once all splits are registered. So the service calls `SetAmount` after calculation. This is a clean separation: the split type defines *how* to calculate, the service provides *what* to calculate from."

---

### `EqualSplit`

> "`EqualSplit` is the simplest strategy. It holds a user and an amount. The amount is computed by dividing the total equally across all splits. At construction time, amount is zero — `SplitwiseService.splitExpense()` fills it in."

```go
type EqualSplit struct {
    User   *User
    Amount float64
}
// Amount = totalExpense / totalSplits
```

---

### `PercentSplit`

> "`PercentSplit` adds a `Percent` field. The service computes `amount = total * percent / 100`. This means a group can mix split types on the same expense — e.g., Alice and Bob split equally, Charlie takes 20%. The interface makes this seamless."

```go
type PercentSplit struct {
    User    *User
    Amount  float64
    Percent float64
}
// Amount = totalExpense * Percent / 100
```

---

### `Expense`

> "`Expense` is the transaction record. It knows who paid (`PaidBy`), the total amount, and a list of splits. It doesn't compute splits itself — that's the service's job. `Expense` is pure data with one helper: `AddSplit`. This is **Single Responsibility** — `Expense` records what happened, `SplitwiseService` decides what it means financially."

```go
type Expense struct {
    ID          string
    Amount      float64
    Description string
    PaidBy      *User
    Splits      []Split
}
```

---

### `Group`

> "`Group` is an aggregator — it holds members and expenses. It has no business logic. `AddMember` and `AddExpense` are pure append operations. The group doesn't split expenses, doesn't track balances, and doesn't settle debts. All of that belongs to `SplitwiseService`. Group is a **data container**, not an actor."

```go
type Group struct {
    ID       string
    Name     string
    Members  []*User
    Expenses []*Expense
}
```

---

### `Transaction`

> "`Transaction` is a record of a settlement payment — who sent money, who received it, and how much. In this implementation it's printed as a log. In a real system it would be persisted and shown in the transaction history. It's intentionally kept as a dumb value object."

```go
type Transaction struct {
    ID       string
    Sender   *User
    Receiver *User
    Amount   float64
}
```

---

### `SplitwiseService` (Singleton)

> "`SplitwiseService` is the **orchestrator and Singleton**. It uses `sync.Once` for thread-safe initialization. It holds all users and groups. Its three core operations are `AddExpense`, `splitExpense`, and `updateBalances` — and they're deliberately separated into private methods even though they're always called together. This makes each step independently testable."

```go
type SplitwiseService struct {
    users   map[string]*User
    groups  map[string]*Group
    mu      sync.Mutex
}
```

| Method | Responsibility |
|---|---|
| `AddUser / AddGroup` | Registers entities in the service |
| `AddExpense(groupID, expense)` | Entry point — adds expense, then delegates to split + balance update |
| `splitExpense(expense)` | Computes and sets the amount on each `Split` based on its type |
| `updateBalances(expense)` | For each split, updates both directions of the balance map |
| `SettleBalance(id1, id2)` | Reads the net balance, creates a transaction, zeros both sides |

---

## Phase 4 — Walk Through the Two Core Flows

Always narrate the **happy path** + one **edge case**.

### Adding an Expense (Rent: ₹300, Alice pays, 3-way split)

```
expense := NewExpense("1", 300, "Rent", alice)
expense.AddSplit(NewEqualSplit(alice))
expense.AddSplit(NewEqualSplit(bob))
expense.AddSplit(NewPercentSplit(charlie, 20))

service.AddExpense(groupID, expense)
    │
    ├── group.AddExpense(expense)
    │
    ├── splitExpense(expense)
    │       EqualSplit(alice)   → SetAmount(300/3)  = ₹100   ← wait, mixed splits!
    │       EqualSplit(bob)     → SetAmount(300/3)  = ₹100
    │       PercentSplit(charlie, 20%) → SetAmount(300*20/100) = ₹60
    │       ⚠️  Note: totalSplits = 3 used for equal division —
    │           this is a known simplification (see trade-offs)
    │
    └── updateBalances(expense)
            for each split where split.User != paidBy (alice):
                bob owes alice ₹100
                    alice.Balances["1:2"] += 100
                    bob.Balances["2:1"]   -= 100
                charlie owes alice ₹60
                    alice.Balances["1:3"] += 60
                    charlie.Balances["3:1"] -= 60
```

---

### Settling a Balance

```
service.SettleBalance("1", "2")   // Alice and Bob
    │
    ├── key = "1:2"
    ├── balance = alice.Balances["1:2"] = +100  (positive → alice is owed)
    │
    ├── balance > 0 → createTransaction(alice, bob, 100)
    │       prints: "Transaction: Bob pays Alice 100.00"
    │
    └── zero out both sides:
            alice.Balances["1:2"] = 0
            bob.Balances["2:1"]   = 0
```

---

### Edge Case — Self-Split Exclusion

```go
if paidBy != user {
    s.updateBalance(paidBy, user, amount)
    s.updateBalance(user, paidBy, -amount)
}
```

> "When Alice pays and has her own `EqualSplit`, we skip the balance update for her. Alice doesn't owe herself money. This guard prevents inflating Alice's balance with a phantom self-debt. It's a small check but interviewers notice it."

---

## Phase 5 — Patterns Used (Be Ready to Name Them)

### Strategy Pattern *(Split types)*

> "The core extensibility mechanism. `Split` is the strategy interface. `EqualSplit` and `PercentSplit` are concrete strategies. `SplitwiseService.splitExpense()` uses a type switch to dispatch — this could be made fully polymorphic by moving computation into each split type, but the current approach keeps computation logic in one place which is easier to audit."

### Singleton Pattern *(SplitwiseService)*

> "`SplitwiseService` uses `sync.Once` for thread-safe lazy initialization. There's exactly one service managing all users and groups — consistent with a single-backend financial service. `sync.Once` is Go's idiomatic Singleton: no locks after first init, no double-check needed."

### Factory / Constructor Pattern

> "`NewUser`, `NewGroup`, `NewExpense`, `NewEqualSplit`, `NewPercentSplit` ensure safe initialization with no half-built objects. Especially important for `User` — `NewUser` initializes the `Balances` map so no nil-map panic occurs on first write."

### Composition

> "`Expense` composes `[]Split`. `Group` composes `[]*User` and `[]*Expense`. `SplitwiseService` composes everything. No inheritance anywhere — pure composition keeps the dependency graph flat."

---

## Phase 6 — Proactively Mention Extension Points

This is what separates good candidates from great ones. Without being asked, say:

| Extension | Pattern | What you'd say |
|---|---|---|
| Exact amount split | Strategy Pattern | "Add `ExactSplit` implementing `Split` with a fixed `Amount`. Zero changes to service." |
| Notifications | Observer Pattern | "Service emits `ExpenseAdded` events. Notification service subscribes and sends push/email. Fully decoupled." |
| Expense history | Persistence layer | "Add a `Repository` interface — `UserRepository`, `GroupRepository`. Swap in-memory map for DB-backed store without touching service logic." |
| Concurrency safety | Mutex on writes | "Wrap `updateBalance` in `mu.Lock()` — balance map writes are not goroutine-safe. Lock at the balance-update level, not the entire service." |
| Admin: edit/delete expense | Command Pattern | "Each `AddExpense` becomes a reversible `Command`. Undo replays the inverse balance updates." |

---

## Phase 7 — Trade-offs Most Candidates Miss

### Why balances are stored on `User` as a map, not a separate `Balance` entity?

> "A dedicated `Balance` struct is cleaner in a relational DB sense, but for in-memory LLD it adds indirection without benefit. Storing `map[string]float64` on `User` gives O(1) lookup by user-pair key and keeps the object graph flat. In a production system I'd mention moving this to a `balances` table with `(user1_id, user2_id, amount)` and a unique constraint on the pair."

### Why the balance key is `"userID1:userID2"` and not a sorted pair?

> "The key is directional — `'1:2'` means 'what user1 is owed by user2'. This lets us store signed values and read direction from the key structure. A sorted key `'1:2'` always would require storing a direction flag separately. The current approach is simpler for pairwise settlement, though it means every pair has two keys — a known trade-off."

### The mixed-split calculation issue (interview-worthy honesty):

> "There's a subtle bug worth calling out: when mixing `EqualSplit` and `PercentSplit`, the equal split amount is computed as `total / totalSplits` — which includes the percent split in the denominator. This over-divides the equal shares. The correct approach: subtract all percent-split amounts first, then divide the remainder equally. I'd flag this and fix it if the interviewer probes."

```go
// Current (simplified):
equalAmount = total / totalSplits   // ← includes percent users in divisor

// Correct:
percentTotal = sum of all PercentSplit amounts
equalAmount  = (total - percentTotal) / countOfEqualSplits
```

### Why `SplitwiseService` has a `sync.Mutex` but doesn't use it in `updateBalances`?

> "The `mu` field exists for future use — specifically for `SettleBalance` which reads and zeroes two balances atomically. In a concurrent system I'd wrap the read-compute-write in `mu.Lock()`. Calling this out shows production mindset even though the demo is single-threaded."

---

## Design Principles Applied

| Principle | Where Applied |
|---|---|
| **Strategy Pattern** | `Split` interface → `EqualSplit` / `PercentSplit` — swap split logic without touching service |
| **Singleton** | `SplitwiseService` via `sync.Once` — one consistent financial state |
| **Single Responsibility** | `Expense` records; `Group` aggregates; `SplitwiseService` computes; `User` holds balances |
| **Open/Closed** | New split type = new struct only; service's `splitExpense` handles it via interface |
| **Composition** | `Expense` owns `[]Split`; `Group` owns members and expenses; no inheritance |
| **Defensive Programming** | Self-split guard (`paidBy != user`); nil-safe map init in `NewUser` |

---

---

## The One Sentence to Open With

> *"Before I start, let me confirm scope — Splitwise looks like a data model problem, but the interesting design decisions are around extensibility of split types, correctness of balance tracking, and how to minimize transactions during settlement. I'll design the core cleanly and call out exactly where each of those hooks in."*

That single sentence signals **depth**, **foresight**, and **communication skills** all at once. Everything else flows from there.

---

## Quick Reference — Data Flow

```
                        AddExpense(groupID, expense)
                                    │
                    ┌───────────────┼───────────────┐
                    │               │               │
           group.AddExpense    splitExpense     updateBalances
                    │               │               │
           expense stored    for each Split:   for each Split:
           in group          ├─ EqualSplit →    if user != paidBy:
                             │  amount =          paidBy.balance[key] += amount
                             │  total/count       user.balance[key]   -= amount
                             └─ PercentSplit →
                                amount =
                                total*pct/100
```

---

*Good luck with your LLD interviews!*
