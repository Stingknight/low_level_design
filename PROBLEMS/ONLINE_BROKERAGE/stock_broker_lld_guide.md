# Online Stock Brokerage System — LLD Interview Explanation Guide

---

## Problem Statement

Design an extensible Online Stock Brokerage system that supports account management, stock catalogue, buy/sell order placement, sequential order processing, and portfolio tracking — with a deliberately minimal locking strategy powered by a channel-based order queue.

---

## Phase 1 — Clarify Requirements First *(2–3 minutes)*

Before drawing anything, ask clarifying questions:

- "Should orders execute at market price or at a user-specified limit price?"
- "Is order execution synchronous (caller waits) or async (fire and forget)?"
- "Should we support partial fills — buy 10 shares when only 6 are available?"
- "Do we need order history per account, or just current portfolio state?"
- "Should stock prices update in real time, and do pending orders react to price changes?"


Then scope it explicitly:

> *"I'll design: user and account management, stock catalogue, buy and sell orders with balance and portfolio validation, and a channel-based sequential order processor. I'll call out where limit orders, order history, real-time price feeds, and partial fills would hook in."*

---

## Phase 2 — Build Bottom-Up, Not From the Broker Down

Most candidates start with `StockBroker`. Don't. Start with the smallest units.

> "The atomic units are `User`, `Stock`, and `Portfolio` — pure data with minimal behaviour. `Account` wraps a user, a balance, and a portfolio. `BaseOrder` captures the shared fields of any order. `BuyOrder` and `SellOrder` embed `BaseOrder` and provide their own `Execute` logic. `Order` is the interface that makes the queue generic. `StockBroker` is the singleton that owns the registry and drives the queue."

```
User                     ← pure data
Stock                    ← price data + update behaviour
Portfolio                ← holdings map, add/remove stock
Account                  ← owns balance + portfolio, Deposit/Withdraw
Order (interface)        ← Execute() error — core extensibility contract
  BaseOrder              ← shared fields: account, stock, qty, price, status
    BuyOrder             ← Execute: withdraw balance → add to portfolio
    SellOrder            ← Execute: remove from portfolio → deposit balance
StockBroker (singleton)  ← registry + channel queue + sequential processor
```

---

## Phase 3 — Explain Each Class With Its Responsibility

---

### `User`

> "`User` is a pure passive data entity — ID, name, email. No behaviour, no mutex. Set once at creation, never mutated. Same reasoning as every other system: immutable after creation means no concurrency concern."

```go
type User struct {
    UserID string
    Name   string
    Email  string
}
```

---

### `Stock`

> "`Stock` holds market data for one ticker — symbol, name, and current price. `UpdatePrice` and `GetPrice` are the only behaviours. Notice there is **no mutex on `Stock`**. This is a deliberate design decision: in this system, stock prices are only updated sequentially through the order processor goroutine, so no concurrent writes happen. If we added a real-time price feed goroutine updating prices concurrently, we'd add a `RWMutex` then. Don't add locks you don't need."

```go
type Stock struct {
    Symbol string
    Name   string
    price  float64  // unexported
}

func (s *Stock) UpdatePrice(newPrice float64) { s.price = newPrice }
func (s *Stock) GetPrice() float64            { return s.price }
```

---

### `Portfolio`

> "`Portfolio` owns one map: `holdings map[string]int` — stock symbol to quantity owned. Three operations: `AddStock`, `RemoveStock`, and `GetHoldings`. `RemoveStock` validates you own enough shares before removing — it returns an `InsufficientStockError` if not. `GetHoldings` returns a **copy** of the map — callers can't mutate internal state. Again, **no mutex** — portfolio mutations only happen inside order execution, which runs sequentially in one goroutine."

```go
type Portfolio struct {
    holdings map[string]int
}

func (p *Portfolio) AddStock(stock *Stock, quantity int) {
    p.holdings[stock.Symbol] += quantity
}

func (p *Portfolio) RemoveStock(stock *Stock, quantity int) error {
    current, exists := p.holdings[stock.Symbol]
    if !exists || current < quantity {
        return NewInsufficientStockError("insufficient stock in portfolio")
    }
    p.holdings[stock.Symbol] -= quantity
    if p.holdings[stock.Symbol] == 0 {
        delete(p.holdings, stock.Symbol)
    }
    return nil
}
```

---

### `Account`

> "`Account` ties a `*User`, a `balance`, and a `*Portfolio` together. `Deposit` and `Withdraw` are the only balance mutations. `Withdraw` validates sufficient funds before deducting — returns `InsufficientFundsError` if not. Again, **no mutex on Account**. This is the most important design decision in this system — the channel queue guarantees that only one order executes at a time, so account state is never touched concurrently. The queue *is* the synchronisation mechanism."

```go
type Account struct {
    AccountID string
    User      *User
    balance   float64     // unexported
    Portfolio *Portfolio
}

func (a *Account) Deposit(amount float64)         { a.balance += amount }
func (a *Account) Withdraw(amount float64) error  {
    if a.balance < amount {
        return NewInsufficientFundsError("insufficient funds")
    }
    a.balance -= amount
    return nil
}
func (a *Account) GetBalance() float64            { return a.balance }
```

**Key design point — why no mutex on Account?**

> "Every other system we've designed has a mutex on mutable state. This system deliberately removes it. The reason: all order execution goes through a single goroutine reading from a buffered channel. Only one `Execute()` call runs at a time. Sequential processing is the synchronisation — it's a single-writer model. Adding a mutex on `Account` would be redundant overhead. This is a conscious trade-off: simpler code, but it only works as long as all mutations go through the queue."

---

### `Order` Interface — the core extensibility contract

> "`Order` is the interface that makes the queue generic. Three methods: `Execute() error`, `GetStatus() OrderStatus`, `SetStatus(OrderStatus)`. `StockBroker.PlaceOrder` accepts any `Order` — it doesn't know if it's a buy, sell, limit, stop-loss, or any future type. Adding a new order type means implementing one interface. The broker and queue never change. This is **Dependency Inversion** + **Open/Closed**."

```go
type Order interface {
    Execute() error
    GetStatus() OrderStatus
    SetStatus(status OrderStatus)
}
```

---

### `BaseOrder` — shared fields via embedding

> "`BaseOrder` captures the fields every order type shares: order ID, account, stock, quantity, price, and status. `BuyOrder` and `SellOrder` both embed `BaseOrder` — they inherit `GetStatus` and `SetStatus` for free and only need to implement `Execute`. This is Go's **composition over inheritance** — we don't have classes, but embedding gives us the same field and method reuse without the fragile base class problem."

```go
type BaseOrder struct {
    OrderID  string
    Account  *Account
    Stock    *Stock
    Quantity int
    Price    float64
    Status   OrderStatus
}

func (o *BaseOrder) GetStatus() OrderStatus      { return o.Status }
func (o *BaseOrder) SetStatus(s OrderStatus)     { o.Status = s }
```

---

### `BuyOrder`

> "`BuyOrder` embeds `BaseOrder` and implements `Execute`. The logic is: calculate total cost, withdraw from account balance, add stock to portfolio, mark Executed. If withdrawal fails (insufficient funds), mark Rejected and return the error. The order itself handles its own failure mode — no external error handling needed in the processor."

```go
func (o *BuyOrder) Execute() error {
    totalCost := float64(o.Quantity) * o.Price

    if err := o.Account.Withdraw(totalCost); err != nil {
        o.Status = OrderStatusRejected
        return err
    }

    o.Account.Portfolio.AddStock(o.Stock, o.Quantity)
    o.Status = OrderStatusExecuted
    return nil
}
```

**The sequence matters:**

> "Withdraw first, then AddStock. If we did it in reverse — add stock, then withdraw — and the withdraw failed, the user would own stock they didn't pay for. The correct order is: deduct cost first, credit asset second. Same principle as the e-commerce system: charge payment before confirming order."

---

### `SellOrder`

> "`SellOrder` is the mirror of `BuyOrder`. Execute: remove stock from portfolio, deposit proceeds to balance. If portfolio removal fails (insufficient shares), mark Rejected. Deposit second — only credit money after confirming the shares exist to sell."

```go
func (o *SellOrder) Execute() error {
    if err := o.Account.Portfolio.RemoveStock(o.Stock, o.Quantity); err != nil {
        o.Status = OrderStatusRejected
        return err
    }

    totalProceeds := float64(o.Quantity) * o.Price
    o.Account.Deposit(totalProceeds)
    o.Status = OrderStatusExecuted
    return nil
}
```

---

### Custom Errors — `InsufficientFundsError` and `InsufficientStockError`

> "Both error types implement Go's `error` interface via an `Error() string` method. Using typed errors instead of `fmt.Errorf` strings allows callers to do type-switch handling: `if _, ok := err.(*InsufficientFundsError); ok { ... }`. This matters for an interviewer — it shows you think about how errors are consumed, not just produced."

```go
type InsufficientFundsError struct{ message string }
func (e *InsufficientFundsError) Error() string { return e.message }

type InsufficientStockError struct{ message string }
func (e *InsufficientStockError) Error() string { return e.message }
```

---

### `StockBroker` — Singleton + Channel Queue

> "`StockBroker` is the singleton via `sync.Once`. It owns two registries (accounts, stocks), one buffered channel (`orderQueue chan Order`, capacity 100), and one `RWMutex` — which only protects the registry maps, not order execution. The single most important thing to say about this class is: it has **only one mutex** and it doesn't protect account or portfolio state. The channel does that job instead."

```go
type StockBroker struct {
    accounts       map[string]*Account
    stocks         map[string]*Stock
    orderQueue     chan Order        // buffered, capacity 100
    accountIDCount int64            // atomic counter
    mu             sync.RWMutex    // ONLY protects the maps
}
```

**`sync.Once` also starts the processor goroutine:**

```go
func GetStockBroker() *StockBroker {
    once.Do(func() {
        instance = &StockBroker{
            accounts:   make(map[string]*Account),
            stocks:     make(map[string]*Stock),
            orderQueue: make(chan Order, 100),
        }
        go instance.processOrders()   // ← started exactly once
    })
    return instance
}
```

> "`sync.Once` not only initialises the struct — it also starts the `processOrders` goroutine exactly once. This is the right place to do it: the goroutine is inseparable from the broker's existence. If we started it elsewhere, someone could forget to call it, or call it twice."

---

### `processOrders` — the heart of the design

> "`processOrders` is a goroutine that reads from `orderQueue` in an infinite loop. One order at a time, sequentially. This is the **single-writer pattern** — all mutations to account balance and portfolio state flow through this one goroutine. No two orders ever execute concurrently, so no mutex is needed on `Account` or `Portfolio`. The channel itself is the synchronisation primitive."

```go
func (sb *StockBroker) processOrders() {
    for order := range sb.orderQueue {
        if err := order.Execute(); err != nil {
            fmt.Printf("Order failed: %v\n", err)
        }
    }
}
```

**`PlaceOrder` is non-blocking:**

```go
func (sb *StockBroker) PlaceOrder(order Order) {
    sb.orderQueue <- order   // sends to buffered channel, returns immediately
}
```

> "The caller does not wait for execution. `PlaceOrder` pushes to the buffered channel and returns. The processor goroutine picks it up asynchronously. This is the **Producer-Consumer pattern** — callers are producers, `processOrders` is the sole consumer. If the queue fills up (100 orders waiting), the next `PlaceOrder` call will block until space is available — natural backpressure."

---

## Phase 4 — Walk Through the Two Core Flows

### Buy order execution

```
caller: broker.PlaceOrder(buyOrder)
  │
  └── orderQueue <- buyOrder          ← non-blocking push to buffered channel

processOrders goroutine:
  │
  └── order := <-orderQueue           ← dequeues buyOrder
          │
          └── buyOrder.Execute()
                  │
                  ├── totalCost = 10 * 150.0 = 1500.0
                  ├── account.Withdraw(1500.0)
                  │       ├── balance 10000 >= 1500 ✓
                  │       └── balance = 8500
                  ├── portfolio.AddStock(AAPL, 10)
                  │       └── holdings["AAPL"] = 10
                  └── status = Executed
```

---

### Two orders queued — sequential guarantee

```
caller pushes:    [BuyOrder O001] → [BuyOrder O002] → [SellOrder O003]
                       queue: [O001, O002, O003]

processOrders:
  step 1: Execute O001 (buy 10 AAPL @ 150) → balance: 10000 → 8500, AAPL: 10
  step 2: Execute O002 (buy 5 GOOGL @ 2000) → balance: 8500 → -1500?
              → Withdraw fails: InsufficientFundsError
              → O002.Status = Rejected
  step 3: Execute O003 (sell 5 AAPL @ 160) → AAPL: 10→5, balance: 8500→9300

No race conditions. No mutex on Account needed.
All mutations are sequential. ✓
```

---

## Phase 5 — What Makes This System Architecturally Different

### The channel replaces the mutex — this is the key insight

> "Every other system we've designed uses a mutex to protect shared mutable state. This system uses a **channel** instead. The channel enforces that only one goroutine ever touches account and portfolio state at a time — the `processOrders` goroutine. This is a fundamentally different concurrency model: instead of locking around critical sections, we funnel all mutations through a single sequential processor. Fewer locks = less chance of deadlock, simpler reasoning about state."

**When to use each model:**

| Model | Use when |
|---|---|
| Mutex | Multiple goroutines need concurrent read access, occasional writes |
| Channel / Single processor | All mutations must be ordered, throughput per account matters less than correctness |

---

### `Order` interface enables the Command Pattern

> "Each order is a self-contained command — it knows how to execute itself. `BuyOrder.Execute` knows to withdraw then add stock. `SellOrder.Execute` knows to remove stock then deposit. The broker doesn't know the difference — it just calls `order.Execute()`. This is the **Command Pattern**: actions are encapsulated as objects, queued, and executed by a processor. Adding `LimitOrder`, `StopLossOrder`, or `MarketOrder` means writing a new struct with `Execute` — the queue and broker never change."

---

### `atomic.AddInt64` for account ID

> "Account IDs are generated with an atomic counter — `A001`, `A002`, etc. `atomic.AddInt64` is lock-free: it doesn't need the service mutex. This is correct because `CreateAccount` already holds the write lock, but using an atomic counter means if we ever generate IDs outside a lock (for example, in a pre-allocation step), it's still safe. Atomic counter > timestamp for IDs because it's monotonically unique with zero collision risk."

---
## Patterns Used
 
| Pattern | Where |
|---|---|
| **Singleton** | `StockBroker` via `sync.Once` |
| **Command** | `Order` interface — each order executes itself |
| **Producer-Consumer** | `PlaceOrder` pushes to channel, `processOrders` consumes |

---
 
## Principles Applied
 
| Principle | Where |
|---|---|
| **Dependency Inversion** | Broker depends on `Order` interface, not `BuyOrder`/`SellOrder` |
| **Open/Closed** | New order types added without touching broker or queue |
| **Encapsulation** | `Account.balance` and `Stock.price` unexported |
| **Separation of Concerns** | Broker owns queue; Order owns logic; Account owns balance; Portfolio owns holdings |
| **Single Responsibility** | Each struct has exactly one job |

---

## Phase 6 — Extension Points

| Extension | How you'd add it |
|---|---|
| **Limit orders** | Add `LimitOrder` struct embedding `BaseOrder`. `Execute` checks `stock.GetPrice() <= o.Price` before buying. If price condition isn't met, requeue or mark `OrderStatusPending` for later retry. |
| **Order history** | Add `orders []*BaseOrder` to `Account` with an `AddOrder` method. `processOrders` calls `order.Account.AddOrder(order)` after each execution. Full audit trail per account. |
| **Real-time price feed** | Add a `PriceFeed` goroutine pushing price updates into a `priceQueue chan PriceUpdate`. `processOrders` selects between `orderQueue` and `priceQueue` — updates stock prices between order executions. Now `Stock` needs a `RWMutex`. |
| **Multiple portfolios** | Add `portfolios map[string]*Portfolio` to `Account` — one per strategy (growth, income, speculative). Orders specify which portfolio. `Portfolio` remains the same struct. |
| **Order cancellation** | Add `CancelOrder(orderID string)` on `StockBroker`. Since the queue is buffered, add a `cancelled map[string]bool` set. `processOrders` checks this set before calling `Execute` — skips cancelled orders. |
| **Multiple accounts per user** | `StockBroker.accounts` already supports this — just call `CreateAccount` multiple times for the same user. Add `GetAccountsByUser(userID string) []*Account` to query them. |

---

## Phase 7 — Trade-offs to Call Out

### Why no mutex on `Account` and `Portfolio`?

> "The single-processor goroutine guarantees sequential execution — only one `Execute()` runs at a time. This makes mutexes on `Account` and `Portfolio` redundant. The trade-off: this only works if every mutation goes through the queue. If someone calls `account.Deposit()` directly from outside the queue — bypassing the processor — you have a race condition. The design enforces this implicitly, not explicitly. A production system might make `Deposit` and `Withdraw` package-private to prevent external callers."

### What happens when the queue fills up (100 orders)?

> "The buffered channel has capacity 100. If 100 orders are queued and `processOrders` hasn't caught up, the 101st `PlaceOrder` call blocks the caller until space opens. This is natural **backpressure** — the system slows down producers when the consumer can't keep up. The alternative is an unbounded queue (replace channel with a slice) — never blocks callers but can grow indefinitely and cause OOM. The bounded channel is the right production default."

### Why is `processOrders` a single goroutine and not a pool?

> "A goroutine pool would allow concurrent order execution — higher throughput. But then `Account` and `Portfolio` would need mutexes again, and we'd have the same TOCTOU problem as every other system. The single goroutine trades throughput for simplicity and correctness. For a production system with millions of accounts, you'd shard: one processor goroutine per account, each account has its own queue. Orders for account A1 and A2 process concurrently; orders within A1 are sequential."


### Limitations to call out honestly:

> "This design has no limit orders, no order history, no real-time price feeds, no partial fills, and no order cancellation. All orders execute at the price specified at creation time — not the market price at execution time. For production — Zerodha, Robinhood, IBKR — these are all critical. I'd position this as the clean in-memory LLD foundation demonstrating the channel-based sequential processing pattern. Real brokerages layer matching engines, FIX protocol adapters, and regulatory audit trails on top."

---


## Quick Reference — Component Interaction

```
           ┌──────────────────────────────────────────┐
           │              StockBroker                  │  ← singleton, sync.Once
           │  accounts:   map[string]*Account          │
           │  stocks:     map[string]*Stock             │
           │  orderQueue: chan Order (buffered, 100)    │
           │  mu:         sync.RWMutex (maps only)     │
           └──────┬──────────────────┬─────────────────┘
                  │                  │
        PlaceOrder(order)     processOrders() ← single goroutine
                  │                  │
                  │         ┌────────▼──────────────┐
                  │         │   order.Execute()      │  ← polymorphic dispatch
                  │         │                        │
                  │         │  BuyOrder.Execute()    │
                  │         │    Withdraw → AddStock │
                  │         │                        │
                  │         │  SellOrder.Execute()   │
                  │         │    RemoveStock→Deposit │
                  │         └────────────────────────┘
                  │
       ┌──────────▼──────────┐
       │   orderQueue        │  ← buffered channel, capacity 100
       │   [O001,O002,O003]  │     producers: callers
       └─────────────────────┘     consumer: processOrders goroutine

       ┌──────────┐    ┌────────────────────────────┐
       │  Account │    │         Portfolio           │
       │  balance │    │  holdings map[string]int   │
       │  Deposit │    │  AddStock / RemoveStock     │
       │  Withdraw│    │  GetHoldings() → copy       │
       └──────────┘    └────────────────────────────┘
       (no mutex —     (no mutex —
        queue ensures   queue ensures
        sequential      sequential
        access)         access)
```

---

## Concurrency Model at a Glance

```
StockBroker.mu (sync.RWMutex) — protects registry maps ONLY

  CreateAccount()  →  mu.Lock()    (exclusive write)
  AddStock()       →  mu.Lock()    (exclusive write)
  GetAccount()     →  mu.RLock()   (shared read)
  GetStock()       →  mu.RLock()   (shared read)

orderQueue (chan Order, buffered 100) — the real synchronisation

  PlaceOrder()         →  orderQueue <- order    (producer, non-blocking while space)
  processOrders()      →  for order := range orderQueue (single consumer goroutine)
  order.Execute()      →  runs sequentially, one at a time, no mutex needed

accountIDCount  →  atomic.AddInt64 (lock-free monotonic counter)

Result:
  ✓ Multiple callers placing orders simultaneously → all enqueue, none block (while < 100)
  ✓ Account balance mutations → always sequential (one processor goroutine)
  ✓ Portfolio mutations → always sequential (same goroutine)
  ✓ No deadlock possible on Account/Portfolio — no locks to deadlock
  ✓ Registry reads → concurrent (RLock on broker)
```
---

**The architectural insight that makes this system unique:**

> *"Every other system uses mutexes to protect shared state from concurrent access. This system eliminates concurrent access entirely by routing all mutations through one goroutine. The channel is the lock. When your concurrency problem is ordered sequential mutations — not concurrent reads — a channel processor is cleaner than a mutex. Knowing which tool fits which problem is what separates a good LLD answer from a great one."*

---

*Good luck with your LLD interviews!*
