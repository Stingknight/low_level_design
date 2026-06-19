# Vending Machine — LLD Interview Explanation Guide

---

## Problem Statement

Design an extensible Vending Machine that supports product selection, multiple payment methods, inventory management, change calculation, and a clean state-driven flow.

---

## The Mental Model: Think Out Loud, Not Just Present

> Interviewers don't just want to hear **what** you designed — they want to see **how** you think.
> The best candidates narrate their reasoning, not just their conclusions.

---

## Phase 1 — Clarify Requirements First *(2–3 minutes)*

Before drawing anything, ask clarifying questions. This signals seniority. Good ones for this problem:

- "Does the machine need to support multiple payment types — cash, UPI, card?"
- "Should we handle partial payments (inserting money in multiple steps)?"
- "Is the inventory fixed at startup, or can an admin restock it at runtime?"
- "Do we need to handle concurrent users, or is this a single-user machine?"
- "Should change be returned in coins, or just tracked as a balance?"

Then explicitly say:

> *"I'll scope this to: product selection, cash and UPI payment, inventory management, change calculation, and a state-driven transaction flow. I'll call out extension points as I go."*

This shows you can scope ambiguity rather than just diving in.

---

## Phase 2 — Start With the Core Entities, Not the Machine

Most candidates jump straight to `VendingMachine`. Don't. Start with the **smallest meaningful units** — `Product`, `Slot`, and `Inventory`. This shows bottom-up thinking.

**Say something like:**

> "The atomic unit here is a `Product`. A `Slot` wraps a product with a quantity. `Inventory` aggregates slots. Once the data layer is clear, I layer payment strategies and change strategies on top. Only then does `VendingMachine` come in to orchestrate everything via the **State Pattern**."

Build upward:

```
Product → Slot → Inventory
PaymentMethod (interface) → CashPayment / UPIPayment
ChangeStrategy (interface) → SimpleChangeStrategy
VendingMachineState (interface) → 5 concrete states
VendingMachine → orchestrates all of the above
```

---

## Phase 3 — Explain Each Class With Its *Responsibility*, Not Just Its Fields

Don't just list fields. Frame each class around what **decision** it owns.

---

### `Product`

> "`Product` is a pure value object — ID, name, price. No behavior. This is intentional: a product doesn't know how it's paid for, how it's dispensed, or how many are in stock. Those responsibilities belong to other classes. `Product` is just a descriptor."

```go
type Product struct {
    ID    string
    Name  string
    Price int
}
```

---

### `Slot`

> "`Slot` pairs a product with its quantity. This separation is important — the same product could theoretically occupy multiple slots (different positions on the machine). Slot is the **unit of inventory**, not the product itself."

```go
type Slot struct {
    Product  *Product
    Quantity int
}
```

---

### `Inventory`

> "`Inventory` owns all slot management. Its key methods are `GetProduct` and `ReduceQuantity`. Notice that `GetProduct` checks both existence *and* quantity — it returns an error if the product is unavailable. This is **defensive design**: the caller never needs to check availability separately."

```go
type Inventory struct {
    Slots map[string]*Slot
}
```

| Method | Responsibility |
|---|---|
| `AddSlot(slot)` | Registers a slot by product ID |
| `GetProduct(id)` | Returns slot or error if unavailable/out of stock |
| `ReduceQuantity(id)` | Decrements count after dispense |

**Key design point:**

> "I chose `map[string]*Slot` over a slice for O(1) lookup by product ID. In a real machine with hundreds of SKUs, linear scan would be unacceptable."

---

### `PaymentMethod` (Interface — Strategy Pattern)

> "Payment is modeled as a **Strategy interface**. `VendingMachine` never knows whether you paid with cash or UPI — it just calls `Pay(amount)`. Adding a new payment type (card, wallet) means writing one new struct that implements `PaymentMethod`. Nothing else changes. This is **Open/Closed**."

```go
type PaymentMethod interface {
    Pay(amount int) error
}

// Concrete implementations:
type CashPayment struct{}        // logs cash payment
type UPIPayment struct {         // logs UPI payment via ID
    UPIID string
}
```

---

### `ChangeStrategy` (Interface — Strategy Pattern)

> "`ChangeStrategy` is a second Strategy interface. Today it's `SimpleChangeStrategy` which just subtracts price from paid. Tomorrow it could be `CoinDispenserStrategy` that tracks physical coin denominations, or `CashbackStrategy` that issues store credit. The machine doesn't care — it just calls `ComputeChange(paid, price)`."

```go
type ChangeStrategy interface {
    ComputeChange(paid int, price int) int
}
```

---

### `VendingMachineState` (Interface — State Pattern)

> "This is the **heart of the design**. A vending machine is naturally a state machine — it behaves differently depending on where it is in a transaction. Rather than writing one giant class with `if currentState == 'idle'` conditionals everywhere, I model each state as its own struct. Each state knows exactly what it allows and what it rejects."

```go
type VendingMachineState interface {
    SelectProduct(productID string)
    InsertMoney(amount int)
    ProcessPayment(method PaymentMethod)
    Dispense()
    ReturnChange()
}
```

**The 5 states and their allowed actions:**

| State | Allowed | Rejected |
|---|---|---|
| `IdleState` | `SelectProduct` | Everything else |
| `SelectionState` | `InsertMoney` | Select again, Pay, Dispense |
| `PaymentState` | `InsertMoney` (top-up), `ProcessPayment` | Dispense before payment |
| `DispenseState` | `Dispense` | Everything else |
| `ChangeReturnState` | `ReturnChange` | Everything until change collected |

---

### `VendingMachine`

> "`VendingMachine` is the **Context** in the State Pattern. It holds references to all 5 state objects, the current state, selected slot, paid amount, and the two strategies. Its public methods — `SelectProduct`, `InsertMoney`, `Pay`, `Dispense`, `ReturnChange` — all delegate directly to `currentState`. The machine itself has no conditional logic. **All branching lives inside the states.**"

```go
type VendingMachine struct {
    inventory      *Inventory
    currentState   VendingMachineState
    idleState      VendingMachineState
    selectionState VendingMachineState
    paymentState   VendingMachineState
    dispenseState  VendingMachineState
    changeState    VendingMachineState

    selectedSlot   *Slot
    paidAmount     int
    changeStrategy ChangeStrategy
}
```

**Key design point to call out:**

> "All 5 state objects are created once at construction and reused — they're not re-instantiated on every transition. Each state holds a back-reference to `vm` so it can read/write shared state and call `vm.SetState()` to trigger transitions. This is the classic **State Pattern structure**."

---

## Phase 4 — Walk Through the Complete Transaction Flow

Always narrate the **happy path** + one **failure case**.

### Happy Path — Buying a Coke

```
vm.SelectProduct("1")
    → IdleState.SelectProduct("1")
    → Inventory.GetProduct("1") → returns Slot{Coke, 5}
    → vm.selectedSlot = slot
    → transition to SelectionState

vm.InsertMoney(50)
    → SelectionState.InsertMoney(50)
    → vm.paidAmount = 50
    → transition to PaymentState

vm.Pay(CashPayment{})
    → PaymentState.ProcessPayment(CashPayment{})
    → paidAmount(50) >= price(50) ✓
    → CashPayment.Pay(50) called
    → transition to DispenseState

vm.Dispense()
    → DispenseState.Dispense()
    → prints "Dispensing: Coke"
    → Inventory.ReduceQuantity("1") → Coke qty: 5→4
    → transition to ChangeReturnState

vm.ReturnChange()
    → ChangeReturnState.ReturnChange()
    → SimpleChangeStrategy.ComputeChange(50, 50) = 0
    → prints "Returning change: 0"
    → reset: paidAmount=0, selectedSlot=nil
    → transition back to IdleState ✓
```

---

### Failure Case — Insufficient Payment

```
vm.SelectProduct("2")       // Water = ₹30
vm.InsertMoney(20)          // only ₹20 inserted
vm.Pay(CashPayment{})
    → PaymentState.ProcessPayment()
    → paidAmount(20) < price(30)
    → prints "Insufficient balance"
    → state stays at PaymentState ✓

vm.InsertMoney(10)          // top-up ₹10 → total ₹30
vm.Pay(CashPayment{})       // now succeeds ✓
```

> "Notice that `PaymentState.InsertMoney` supports top-ups — a player can insert money in multiple steps. The state doesn't transition on each insert, only on a successful payment. This is a deliberate design choice that mirrors real machine behavior."

---

### Failure Case — Wrong State Action

```
vm.InsertMoney(50)  // machine is in IdleState
    → IdleState.InsertMoney()
    → prints "Select a product first"
    → state unchanged ✓
```

> "This is the **biggest win of the State Pattern**. There's no `if currentState == idle` check anywhere in `VendingMachine`. The state object itself rejects invalid actions. Adding a new state never requires touching the machine's public methods."

---

## Phase 5 — Patterns Used (Be Ready to Name Them)

Be ready to name patterns you've *already used* before the interviewer asks.

### State Pattern *(primary)*

> "The core of this design. `VendingMachine` is the Context; `VendingMachineState` is the State interface; `IdleState`, `SelectionState`, etc. are concrete states. Each state handles all 5 actions — valid ones transition the machine, invalid ones print a rejection message. No conditionals in the machine itself."

### Strategy Pattern *(payment + change)*

> "Used twice — once for payment method, once for change calculation. Both are injected interfaces. The machine doesn't know which payment type it's running or how change is computed. Swapping strategies requires zero changes to `VendingMachine`."

### Factory / Constructor Pattern

> "`NewVendingMachine()` wires all 5 states, injects `SimpleChangeStrategy`, and sets the initial state to `IdleState`. Object construction is encapsulated — callers never build a half-initialized machine."

### Composition

> "`VendingMachine` composes `Inventory`, 5 state objects, and 2 strategies. No inheritance anywhere. This keeps the dependency graph flat and each component independently testable."

---

## Phase 6 — Proactively Mention Extension Points

This is what separates good candidates from great ones. Without being asked, say:

| Extension | Pattern | What you'd say |
|---|---|---|
| Card / wallet payment | Strategy Pattern | "Add `CardPayment` or `WalletPayment` implementing `PaymentMethod`. Zero changes to machine." |
| Coin-based change return | Strategy Pattern | "Add `CoinDispenserStrategy` implementing `ChangeStrategy`. Tracks denominations internally." |
| Admin restock flow | New `AdminState` | "Add an `AdminState` that only accepts restock commands. Transition via an admin key event." |
| Refund / cancel mid-flow | New `CancelState` or method | "Add `Cancel()` to the interface — each state decides if cancellation is allowed and what to refund." |
| Concurrent users | Mutex on `SetState` | "Wrap `SetState` and shared fields in a mutex. Lock at the state transition level, not per method." |
| Audit / logging | Observer Pattern | "Machine emits events (`ProductSelected`, `PaymentProcessed`) — a logger or audit service subscribes without coupling to the machine." |

---

## Phase 7 — Trade-offs Most Candidates Miss

### Why State Pattern over a giant switch/if-else?

> "The naive approach puts all logic in `VendingMachine` with a `currentState` enum and a switch in every method. That works for 3 states. At 5+ states with 5 actions each, you have 25 cases — and every new state adds 5 more. The State Pattern distributes this into self-contained objects. Adding a new state means adding one new struct, not editing 5 existing methods."


### Why does `Inventory.GetProduct` check both existence and quantity?

> "It collapses two checks into one call. The caller doesn't need to do `exists && quantity > 0` — it just checks for an error. This is **defensive design**: the API makes the right thing easy and the wrong thing impossible."

### Why two Strategy interfaces instead of one?

> "Payment and change are orthogonal concerns. Mixing them in one interface would force every payment type to also implement change logic — a violation of **Interface Segregation**. Keeping them separate means each interface stays minimal and focused."

---

## Design Principles Applied

| Principle | Where Applied |
|---|---|
| **State Pattern** | Each machine state is a self-contained object; no conditionals in `VendingMachine` |
| **Strategy Pattern** | `PaymentMethod` and `ChangeStrategy` are injected interfaces — swappable at runtime |
| **Single Responsibility** | `Inventory` manages stock; `VendingMachine` orchestrates; states handle transitions |
| **Open/Closed** | New payment type = new struct only; new state = new struct only |
| **Interface Segregation** | `PaymentMethod` and `ChangeStrategy` are minimal, focused interfaces |
| **Defensive Programming** | `GetProduct` errors on missing/empty; `ProcessPayment` guards on insufficient balance |
| **Composition** | `VendingMachine` composes all dependencies — no inheritance |

---



## The One Sentence to Open With

> *"Before I start, let me confirm scope — a vending machine is a classic State Pattern problem, but the interesting design decisions are around payment extensibility, change calculation, and inventory management. I'll design the core cleanly and show exactly where each of those hooks in."*

That single sentence signals **pattern fluency**, **foresight**, and **communication skills** all at once. Everything else flows from there.

---

## Quick Reference — State Transition Diagram

```
                    ┌─────────────────────────────────────────────┐
                    │                                             │
                    ▼                                             │
              ┌──────────┐   SelectProduct()   ┌───────────────┐ │
              │  Idle    │ ─────────────────► │   Selection   │ │
              │  State   │                    │    State      │ │
              └──────────┘                    └───────────────┘ │
                                                      │          │
                                               InsertMoney()     │
                                                      │          │
                                                      ▼          │
                                              ┌──────────────┐  │
                                              │   Payment    │  │
                                              │    State     │  │
                                              └──────────────┘  │
                                                      │          │
                                            ProcessPayment()     │
                                                      │          │
                                                      ▼          │
                                              ┌──────────────┐  │
                                              │  Dispense    │  │
                                              │    State     │  │
                                              └──────────────┘  │
                                                      │          │
                                                 Dispense()      │
                                                      │          │
                                                      ▼          │
                                              ┌──────────────┐  │
                                              │    Change    │  │
                                              │  Return State│  │
                                              └──────────────┘  │
                                                      │          │
                                               ReturnChange() ───┘
```

---

*Good luck with your LLD interviews!*
