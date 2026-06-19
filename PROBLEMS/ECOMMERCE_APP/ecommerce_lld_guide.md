# E-Commerce System — LLD Interview Explanation Guide

---

## Problem Statement

Design an extensible E-Commerce system that supports user registration, product catalogue management, shopping cart, order placement, and multiple payment methods — with clean decoupling between components and thread-safe concurrent access.

---

## The Mental Model: Think Out Loud, Not Just Present

> Interviewers don't just want to hear **what** you designed — they want to see **how** you think.
> The best candidates narrate their reasoning, not just their conclusions.

---

## Phase 1 — Clarify Requirements First *(2–3 minutes)*

Before drawing anything, ask clarifying questions. This signals seniority. Good ones for this problem:

- "Should a user have one active cart, or multiple carts (wishlist, saved-for-later)?"
- "Should we support multiple payment methods per order, or one?"
- "Do we need order history per user, or just a global orders map?"
- "Should product search be exact match, prefix, or full-text?"
- "Do we need a checkout flow — address, delivery slot — or just payment?"
- "Should cancelled orders restore inventory?"

Then explicitly scope it:

> *"I'll design: user registration, product catalogue with inventory, a shopping cart, order placement with payment abstraction, and order status management. I'll call out where discount/coupon, multi-payment, delivery tracking, and search indexing would hook in."*

---

## Phase 2 — Build Bottom-Up, Not From the Service Down

Most candidates start with `OnlineShoppingService`. Don't. Start with the **smallest meaningful units**.

**Say something like:**

> "The atomic units are `Product` and `User` — pure data with behaviour scoped to themselves. `OrderItem` links a product to a quantity. `ShoppingCart` manages a collection of order items. `Order` is a snapshot of a cart at checkout. `Payment` is the extensibility interface. `OnlineShoppingService` is just the top-level registry and orchestrator — it owns no core logic itself."

Build upward:

```
Product                          ← data + inventory behaviour
User                             ← data + order history
OrderItem                        ← links Product + quantity
ShoppingCart                     ← manages collection of OrderItems
Payment (interface)              ← core extensibility contract
  └── CreditCardPayment          ← one concrete strategy
Order                            ← snapshot of cart at checkout + status lifecycle
OnlineShoppingService (singleton)← registry + orchestration
```

---

## Phase 3 — Explain Each Class With Its *Responsibility*, Not Just Its Fields

---

### `Product`

> "`Product` is a data entity with two behaviours scoped entirely to itself: `UpdateQuantity` manages inventory, and `IsAvailable` checks whether stock exists. No other class reaches into `Product.quantity` directly — all inventory mutations go through these methods. This is **encapsulation**: the product owns its own state transitions."

```go
type Product struct {
    ID          string
    Name        string
    Description string
    Price       float64
    quantity    int       // unexported — only mutated via methods
    mu          sync.RWMutex
}

func (p *Product) UpdateQuantity(quantity int) {
    p.mu.Lock()
    defer p.mu.Unlock()
    p.quantity += quantity
}

func (p *Product) IsAvailable(quantity int) bool {
    p.mu.RLock()
    defer p.mu.RUnlock()
    return p.quantity >= quantity
}
```

**Key design point — why `RWMutex` on `Product`?**

> "Multiple goroutines might check `IsAvailable` concurrently — one per user adding to cart. These are reads and can be concurrent. `UpdateQuantity` is a write and must be exclusive. Same `RWMutex` reasoning as the Logger and Pub-Sub systems: reads dominate, writes are rare."

---

### `User`

> "`User` holds identity data and an order history slice. `AddOrder` is the only mutation — it appends to the history. The important design decision is: `User` doesn't place orders. `OnlineShoppingService` does. `User` is a passive entity; the service is the orchestrator. Mixing order placement logic into `User` would violate **Single Responsibility**."

```go
type User struct {
    ID     string
    Name   string
    Email  string
    Orders []*Order
    mu     sync.RWMutex
}

func (u *User) AddOrder(order *Order) {
    u.mu.Lock()
    defer u.mu.Unlock()
    u.Orders = append(u.Orders, order)
}
```

---

### `OrderItem`

> "`OrderItem` is a pure value object — it links a `Product` pointer to a quantity. It has no behaviour and no identity. It exists because the relationship between a product and how many of it are in a cart or order is a first-class concept. If we stored products as a `map[*Product]int`, we'd lose the ability to add metadata later — notes, customisations, discounts per line. `OrderItem` gives us that extension point for free."

```go
type OrderItem struct {
    Product  *Product
    Quantity int
}
```

---

### `ShoppingCart`

> "`ShoppingCart` manages the pre-checkout collection. Its internal store is `map[string]*OrderItem` keyed by product ID — this gives us set semantics. Adding the same product twice updates quantity rather than creating a duplicate entry. `GetItems` returns a copy of the map's values — callers can't mutate the cart's internal state. `ShoppingCart` has no knowledge of users, orders, or payment — it is purely a collection manager."

```go
type ShoppingCart struct {
    cart map[string]*OrderItem  // productID → OrderItem
    mu   sync.RWMutex
}

func (c *ShoppingCart) AddItem(product *Product, quantity int) { ... }
func (c *ShoppingCart) RemoveItem(productID string) { ... }
func (c *ShoppingCart) GetItems() []*OrderItem { ... }
```

**Key design point — cart is separate from order:**

> "A common mistake is to make `Order` mutable and use it as the cart. Don't. The cart is ephemeral — items get added, removed, changed. An order is a **snapshot** created at checkout — immutable after placement. Keeping them separate means the cart can be discarded, persisted, or merged without touching order logic."

---

### `Payment` (Interface — Strategy + Dependency Inversion)

> "`Payment` is the **core extensibility interface**. One method: `ProcessPayment(amount float64) bool`. `OnlineShoppingService.PlaceOrder` depends on this interface, never on `CreditCardPayment` directly. Adding `UPIPayment`, `WalletPayment`, `EMIPayment`, or `CryptoPayment` means writing one struct with one method. The service never changes. This is **Dependency Inversion** enabling **Open/Closed**."

```go
type Payment interface {
    ProcessPayment(amount float64) bool
}

type CreditCardPayment struct {
    cardNumber string
}

func (c *CreditCardPayment) ProcessPayment(amount float64) bool {
    // charge the card
    return true
}
```

**Why does it return `bool` and not `error`?**

> "Returning `bool` is simple but loses information — you can't tell *why* a payment failed (insufficient funds vs network error vs card expired). In production I'd return `(PaymentResult, error)` where `PaymentResult` carries a transaction ID, gateway response code, and status. That's a deliberate upgrade I'd call out here without changing the interface shape shown in the diagram."

**Why one method, not more?**

> "A single-method interface is the smallest possible contract — **Interface Segregation**. Refund, void, partial-charge are separate concerns. If we add refunds, a `Refundable` interface with `RefundPayment(txnID string, amount float64) bool` can be composed separately. Not every payment method supports refunds — splitting interfaces prevents forced implementation of irrelevant methods."

---

### `Order`

> "`Order` is a **snapshot** of a cart at checkout. It captures the customer, the items, the total amount, and the payment method used — all frozen at the moment of placement. After creation, only `Status` changes. The status lifecycle is a **State Machine**: Pending → Confirmed → Shipped → Delivered, or Pending → Cancelled. `SetOrderStatus` is the only mutation point — it enforces valid transitions."

```go
type Order struct {
    ID            string
    User          *User
    Items         []*OrderItem
    TotalAmount   float64
    Status        OrderStatus
    PaymentMethod Payment
    mu            sync.RWMutex
}

func (o *Order) CalculateAmount() float64 { ... }
func (o *Order) SetOrderStatus(status OrderStatus) { ... }
```

**Key design point — `CalculateAmount` belongs on `Order`, not the service:**

> "Some candidates put total calculation in `PlaceOrder` inside the service. That's wrong — the service shouldn't know how line items are priced. `Order.CalculateAmount` iterates its own items and computes the total. If we add discounts, coupons, or tax later, we modify `Order` — not the service. This is **Single Responsibility**."

---

### `OrderStatus` (State Machine)

> "`OrderStatus` is an enum that defines the order lifecycle. Using `iota` gives integer ordering for free. The interesting question is: who enforces valid transitions? `SetOrderStatus` on `Order` should validate that you can't go from Delivered back to Pending. In production I'd add an explicit transition table — `map[OrderStatus][]OrderStatus` of allowed next states. That's a one-file change, nothing else breaks."

```go
type OrderStatus int

const (
    OrderStatusPending OrderStatus = iota
    OrderStatusConfirmed
    OrderStatusShipped
    OrderStatusDelivered
    OrderStatusCancelled
)
```

---

### `OnlineShoppingService` (Singleton — Registry + Orchestrator)

> "`OnlineShoppingService` is the **top-level orchestrator**. It owns three registries: users, products, orders. It exposes four core operations: register user, add product, search product, place order. It holds a `sync.RWMutex` for its own maps. Reads (search, lookup) hold `RLock`; writes (register, place order) hold `Lock`. The service is a singleton via `sync.Once` — one global registry, lazily initialised, goroutine-safe."

```go
type OnlineShoppingService struct {
    users    map[string]*User
    products map[string]*Product
    orders   map[string]*Order
    mu       sync.RWMutex
}

func (s *OnlineShoppingService) PlaceOrder(
    user *User,
    cart *ShoppingCart,
    paymentMethod Payment,
) (*Order, error) {
    // 1. validate cart items are available
    // 2. process payment
    // 3. deduct inventory
    // 4. create Order snapshot
    // 5. add to user history
    // 6. store in orders map
}
```

**Key design point — `PlaceOrder` is a transaction:**

> "`PlaceOrder` must be atomic from the caller's perspective. The sequence is: check inventory → charge payment → deduct stock → create order. If payment fails, stock must not be deducted. If stock deduction fails after payment, we need a refund. This is the classic **saga pattern** problem. In this LLD we hold the write lock for the full duration as a simple solution. In a distributed system, you'd use compensating transactions — I'd call that out explicitly."

---

## Phase 4 — Walk Through the Two Core Flows

### Placing an order

```
caller: service.PlaceOrder(user, cart, creditCardPayment)
  │
  ├── s.mu.Lock()
  │
  ├── for each item in cart.GetItems():
  │       if !item.Product.IsAvailable(item.Quantity) → return error "out of stock"
  │
  ├── totalAmount := order.CalculateAmount()
  │
  ├── paymentMethod.ProcessPayment(totalAmount)
  │       → CreditCardPayment charges card → returns true
  │
  ├── for each item in cart:
  │       item.Product.UpdateQuantity(-item.Quantity)  ← deduct stock
  │
  ├── orderID := generateID()
  │   order  := NewOrder(orderID, user, cart.GetItems(), totalAmount, paymentMethod)
  │   order.Status = OrderStatusPending
  │
  ├── s.orders[orderID] = order
  ├── user.AddOrder(order)
  │
  └── s.mu.Unlock()
      return order, nil
```

---

### Concurrent users buying the last unit

```
goroutine 1: user A → PlaceOrder → acquires s.mu.Lock()
                    → IsAvailable(1) → true
                    → ProcessPayment → success
                    → UpdateQuantity(-1) → quantity = 0
                    → releases lock

goroutine 2: user B → PlaceOrder → was blocked on s.mu.Lock()
                    → now acquires lock
                    → IsAvailable(1) → false → returns error "out of stock" ✓

Result:
  No overselling. No double-charge. ✓
```

> "This is why `PlaceOrder` holds the service-level write lock for the full duration. The check-then-act sequence (IsAvailable → UpdateQuantity) must be atomic. If you release the lock between them, two goroutines can both pass the availability check and both deduct stock — classic TOCTOU (Time-Of-Check-Time-Of-Use) race condition."

---

## Phase 5 — Patterns Used

| Pattern | Where | What to say |
|---|---|---|
| **Singleton** | `OnlineShoppingService` via `sync.Once` | "One global service registry, lazily initialised, goroutine-safe" |
| **Strategy** | `Payment` interface | "Payment method is a pluggable strategy — swap CreditCard for UPI at call time, service never changes" |
| **Dependency Inversion** | `PlaceOrder` takes `Payment` interface | "High-level orchestration depends on abstraction, not `CreditCardPayment` directly" |
| **Snapshot / Memento** | `Order` created from `ShoppingCart` | "Order freezes cart state at checkout — cart is mutable, order is immutable after creation" |
| **State Machine** | `OrderStatus` + `SetOrderStatus` | "Lifecycle transitions are explicit — Pending → Confirmed → Shipped → Delivered or Cancelled" |


---

## Phase 6 — Proactively Mention Extension Points

| Extension | Pattern / Mechanism | What you'd say |
|---|---|---|
| **Discount / Coupons** | Decorator on `Payment` or field on `Order` | "Add a `DiscountStrategy` interface. `PlaceOrder` applies discount before charging. Zero changes to `Payment` implementations." |
| **Multiple payment methods** | Slice of `Payment` | "Allow `[]Payment` at checkout — charge each until one succeeds. Fallback chain pattern." |
| **Inventory reservation** | Two-phase commit | "On cart add, soft-reserve the item. On checkout, convert to hard deduction. On cart abandon via timeout, release reservation." |
| **Product search** | Search index / Trie | "Current implementation is O(n) scan. Add a Trie or inverted index for prefix search. `SearchProduct` calls the index, not the map." |
| **Order history pagination** | Cursor-based | "`User.Orders` as a slice is O(n) to load. Add `GetOrders(limit, cursor int)` — returns a page." |
| **Notifications** | Observer / Pub-Sub | "On order status change, emit an event to a `NotificationService`. Customer gets SMS/email. Zero coupling to order logic." |
| **Cart persistence** | Repository pattern | "Current `ShoppingCart` is in-memory — lost on restart. Add `CartRepository` interface with `Save`/`Load`. Redis implementation satisfies it." |
| **Refunds** | Extend via separate interface | "Add `Refundable` interface with `RefundPayment(txnID string, amount float64) bool`. Called by `CancelOrder`. Not every payment type needs to implement it." |

---

## Phase 7 — Trade-offs to Call Out

### Why is `ShoppingCart` not tied to a `User`?

> "The current design passes `cart` as a parameter to `PlaceOrder` — the service doesn't own carts, users don't own carts. This is intentional. A cart is a session-level concept. If we tie `Cart` to `User`, we can't support guest checkout, shared carts, or multiple device sessions. Keeping `ShoppingCart` as a standalone object passed in is more flexible."

### Why does `PlaceOrder` hold the write lock for the full operation?

> "Holding the lock through payment processing is a problem in production — a slow payment gateway response blocks all other writes. The correct production pattern is: reserve inventory under lock, release lock, call payment gateway, then either confirm or rollback reservation. That's a saga. For this LLD, the simple lock-for-all is correct and I'd call out the upgrade path explicitly."

### Why `map[string]*OrderItem` in `ShoppingCart` instead of `[]*OrderItem`?

> "A slice allows duplicate products — add the same item twice and you get two entries, both charged. A map keyed by product ID gives set semantics: adding the same product updates quantity. Removal is O(1) vs O(n) scan. Same reasoning as the subscriber map in the Pub-Sub system."

### Why does `Product` have its own `RWMutex` when the service has one too?

> "The service mutex protects the service's maps — adding/removing products from the registry. The product mutex protects the product's own fields — quantity updates. These are different scopes. If we relied only on the service mutex, two goroutines updating quantities of *different* products would block each other unnecessarily. Fine-grained locking per product allows concurrent inventory updates across different products."

### Limitations to call out honestly:

> "This design has no persistence, no payment rollback on failure, no inventory reservation during cart session, and no search indexing. For production, these are critical. I'd position this as the clean in-memory LLD foundation — the architecture that real e-commerce platforms build on top of with persistence layers, event sourcing, and distributed transactions."

---


---

## The One Sentence to Open With

> *"Before I start, let me confirm scope — an e-commerce system is one of those problems that can be a 5-class LLD or a distributed system like Amazon. The interesting design decisions are around separating cart from order, making payment pluggable, handling inventory atomically, and keeping the service as a thin orchestrator rather than a god class. I'll design the clean in-memory core and call out exactly where inventory reservation, payment rollback, and search indexing would hook in."*

---

## Quick Reference — Component Interaction

```
                ┌──────────────────────────────────┐
                │     OnlineShoppingService         │  ← singleton, sync.Once
                │  users:    map[string]*User       │
                │  products: map[string]*Product    │
                │  orders:   map[string]*Order      │
                │  mu:       sync.RWMutex           │
                └────┬───────────────┬──────────────┘
                     │               │
          RegisterUser/              PlaceOrder(user, cart, payment)
          AddProduct                      │
                     │               ┌────▼────────────────────────────────┐
              ┌──────▼──────┐        │  1. validate inventory               │
              │    User     │        │  2. payment.ProcessPayment(amount)   │
              │  Orders []  │◄───────│  3. product.UpdateQuantity(-qty)     │
              └─────────────┘        │  4. create Order snapshot            │
                                     │  5. user.AddOrder(order)             │
              ┌───────────────┐      └────────────────┬────────────────────┘
              │ ShoppingCart  │                        │
              │ map[id]Item   │─── GetItems() ─────────┘
              └───────────────┘
                      │
              ┌───────▼──────┐       ┌────────────────────┐
              │  OrderItem   │──────►│      Product        │
              │  qty int     │       │  quantity (locked)  │
              └──────────────┘       │  IsAvailable()      │
                                     │  UpdateQuantity()   │
              ┌───────────────┐      └────────────────────┘
              │  «interface»  │
              │   Payment     │◄── CreditCardPayment
              │  Process()    │◄── UPIPayment       (extension)
              └───────────────┘◄── WalletPayment    (extension)
```

---


**The pattern that unifies all three:**

> *"Depend on a one-method interface, never on concrete types. Everything else — singleton, state machine, concurrency model — follows from the specific problem constraints."*

---

*Good luck with your LLD interviews!*
