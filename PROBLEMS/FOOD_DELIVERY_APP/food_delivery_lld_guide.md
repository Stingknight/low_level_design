# Food Delivery System — LLD Interview Explanation Guide

---

## Problem Statement

Design an extensible Food Delivery system that supports customer registration, restaurant and menu management, order placement and lifecycle, delivery agent assignment, and real-time status notifications — with clean decoupling between components and thread-safe concurrent access.

---

## The Mental Model: Think Out Loud, Not Just Present

> Interviewers don't just want to hear **what** you designed — they want to see **how** you think.
> The best candidates narrate their reasoning, not just their conclusions.

---

## Phase 1 — Clarify Requirements First *(2–3 minutes)*

Before drawing anything, ask clarifying questions. This signals seniority. Good ones for this problem:


- "Can a customer cancel an order after it's been confirmed or is only Pending cancellable?"
- "Should we support multiple items from different restaurants in one order, or one restaurant per order?"
- "Do we need real-time location tracking for delivery agents?"
- "Do we need payment processing as part of this system, or is it out of scope?"
- "How should we handle the case where no delivery agent is available at order confirmation?"

Then explicitly scope it:

> *"I'll design: customer and restaurant registration, menu management, order placement with a full status lifecycle, automatic delivery agent assignment on confirmation, and stub notifications. I'll call out where payment, real-time tracking"*

---

## Phase 2 — Build Bottom-Up, Not From the Service Down

Most candidates jump straight to `FoodDeliveryService`. Don't. Start with the **smallest meaningful units**.

**Say something like:**

> "The atomic units are `Menu` (formerly `MenuItem`) and `Customer` — pure data. `OrderItem` links a menu item to a quantity. `Restaurant` owns its menu. `DeliveryAgent` owns its availability state. `Order` is the central entity that ties customer, restaurant, items, status, and agent together. `FoodDeliveryService` is the singleton orchestrator on top."

Build upward:

```
Menu (MenuItem)                  ← data + availability behaviour
Customer                         ← pure data, no behaviour
DeliveryAgent                    ← data + availability state machine
OrderItem                        ← links Menu item + quantity
Restaurant                       ← owns menu collection
Order                            ← central entity: customer + restaurant + items + status + agent
FoodDeliveryService (singleton)  ← registry + orchestration + assignment
```

---

## Phase 3 — Explain Each Class With Its *Responsibility*, Not Just Its Fields

---

### `Menu` (MenuItem)

> "`Menu` is a data entity with two behaviours scoped entirely to itself: `SetAvailable` toggles whether the item can be ordered, and `IsAvailable` reads that state. No other class reaches into `Menu.available` directly. This is **encapsulation** — the item owns its own availability transitions. The `RWMutex` here allows concurrent availability checks from many goroutines while ensuring exclusive access during updates."

```go
type MenuItem struct {
    ID          string
    Name        string
    Description string
    Price       float64
    available   bool      // unexported — only mutated via methods
    mu          sync.RWMutex
}

func (m *MenuItem) SetAvailable(available bool) {
    m.mu.Lock()
    defer m.mu.Unlock()
    m.available = available
}

func (m *MenuItem) IsAvailable() bool {
    m.mu.RLock()
    defer m.mu.RUnlock()
    return m.available
}
```

**Key design point — why per-item mutex?**

> "Multiple goroutines might concurrently check `IsAvailable` — one per customer browsing the menu. These are reads and can be concurrent. `SetAvailable` is a write (restaurant marks item as sold out) and must be exclusive. Fine-grained per-item locking means toggling one item's availability doesn't block reads on other items."

---

### `Customer`

> "`Customer` is a pure data entity — ID, name, email, phone. No behaviour, no mutex. Why? Because `Customer` fields are set at registration and never mutated after that. Immutable after creation = no concurrency concern = no lock needed. If we later add mutable fields like `address` or `preferences`, we'd add a mutex then. Don't add synchronisation primitives you don't need yet."

```go
type Customer struct {
    ID    string
    Name  string
    Email string
    Phone string
}
```

**Key design point — Customer doesn't place orders:**

> "`Customer` has no `PlaceOrder` method. `FoodDeliveryService` orchestrates order placement. `Customer` is a passive data entity — the service is the actor. Mixing order logic into `Customer` would violate **Single Responsibility** and make `Customer` aware of `Restaurant`, `Order`, and `DeliveryAgent` — a dependency web it shouldn't have."

---

### `DeliveryAgent`

> "`DeliveryAgent` manages one piece of critical mutable state: `available`. This boolean is the heart of agent assignment — the service queries it to find a free agent and flips it when assigning. Because this field can be read by many goroutines (browsing availability) and written by the assignment logic, it gets its own `RWMutex`. `SetAvailable` takes a write lock; `IsAvailable` takes a read lock."

```go
type DeliveryAgent struct {
    ID        string
    Name      string
    Phone     string
    available bool
    mu        sync.RWMutex
}

func (d *DeliveryAgent) SetAvailable(available bool) {
    d.mu.Lock()
    defer d.mu.Unlock()
    d.available = available
}

func (d *DeliveryAgent) IsAvailable() bool {
    d.mu.RLock()
    defer d.mu.RUnlock()
    return d.available
}
```

**Key design point — IsAvailable + SetAvailable is a TOCTOU risk:**

> "In `assignDeliveryAgent`, the service calls `agent.IsAvailable()` and then `agent.SetAvailable(false)` — two separate operations. If the service mutex is held during this entire sequence, it's safe. But if it weren't, two goroutines could both see `IsAvailable() = true` and both assign the same agent to different orders. The service-level write lock during `UpdateOrderStatus` prevents this — I'd call that out explicitly."

---

### `OrderItem`

> "`OrderItem` is a pure value object — it links a `*MenuItem` to a quantity. No behaviour, no identity. It exists because the relationship between a menu item and how many of it are in an order is a first-class concept. Using a `map[*MenuItem]int` would work but loses the ability to add line-level metadata later — special instructions, portion size, modifiers. `OrderItem` gives us that extension point for free."

```go
type OrderItem struct {
    MenuItem *MenuItem
    Quantity int
}
```

---

### `Restaurant`

> "`Restaurant` owns its menu — a slice of `*MenuItem`. Three operations: `AddMenuItem`, `RemoveMenuItem`, and `GetMenu`. `GetMenu` returns a **copy** of the slice, not the original. This is critical — if we returned the raw slice, callers could append to it directly, bypassing the mutex. The copy means external code can iterate safely without holding any lock."

```go
type Restaurant struct {
    ID      string
    Name    string
    Address string
    Menu    []*MenuItem
    mu      sync.RWMutex
}

func (r *Restaurant) GetMenu() []*MenuItem {
    r.mu.RLock()
    defer r.mu.RUnlock()
    menuCopy := make([]*MenuItem, len(r.Menu))
    copy(menuCopy, r.Menu)
    return menuCopy
}
```

**Key design point — Restaurant doesn't manage orders:**

> "`Restaurant` manages its menu and nothing else. It doesn't know about orders placed against it. `FoodDeliveryService.notifyRestaurant` is the notification hook — in production this would call a restaurant-facing API or push notification. Keeping `Restaurant` unaware of orders means the menu domain and the order domain are completely decoupled."

---

### `Order`

> "`Order` is the **central entity** of the entire system — it ties together `Customer`, `Restaurant`, `[]OrderItem`, `OrderStatus`, and `*DeliveryAgent`. It's created by `FoodDeliveryService.PlaceOrder` and from that point on, only its `Status` and `DeliveryAgent` fields change. Every mutation on `Order` goes through a method with a write lock. Every read goes through a method with a read lock."

```go
type Order struct {
    ID            string
    Customer      *Customer
    Restaurant    *Restaurant
    Items         []*OrderItem
    Status        OrderStatus
    DeliveryAgent *DeliveryAgent
    mu            sync.RWMutex
}
```

**Methods and their responsibilities:**

| Method | Responsibility |
|---|---|
| `AddItem(item)` | Appends to items slice under write lock |
| `RemoveItem(item)` | Linear scan + remove under write lock |
| `SetStatus(status)` | Updates status under write lock |
| `GetStatus()` | Returns status under read lock |
| `AssignDeliveryAgent(agent)` | Sets agent pointer under write lock |

**Key design point — Order has its own mutex separate from the service:**

> "The service mutex protects the service's maps. The order mutex protects the order's own fields. Two goroutines updating the status of *different* orders don't need to block each other — per-order locking allows that. If we relied only on the service mutex, all order mutations would serialize unnecessarily."

---

### `OrderStatus` (State Machine)

> "`OrderStatus` defines the delivery lifecycle as an explicit state machine. The transitions are: Pending → Confirmed → Preparing → OutForDelivery → Delivered, with Cancelled as a terminal state reachable only from Pending. `CancelOrder` enforces this — it checks `GetStatus() != Pending` and returns an error if so. In production I'd add a formal transition table: `map[OrderStatus][]OrderStatus` of allowed next states, checked inside `SetStatus`. That's a one-file change, nothing else breaks."

```go
type OrderStatus int

const (
    OrderStatusPending OrderStatus = iota
    OrderStatusConfirmed
    OrderStatusPreparing
    OrderStatusOutForDelivery
    OrderStatusDelivered
    OrderStatusCancelled
)
```



### `FoodDeliveryService` (Singleton — Registry + Orchestrator)

> "`FoodDeliveryService` is the **top-level orchestrator**. It owns four registries: customers, restaurants, delivery agents, orders. It exposes the core operations: register, browse, place order, update status, cancel. It is a singleton via `sync.Once` — one global service, lazily initialised, goroutine-safe. Its `RWMutex` protects the maps; reads (browse restaurants, get menu) hold `RLock`; writes (place order, update status) hold `Lock`."

```go
type FoodDeliveryService struct {
    customers      map[string]*Customer
    restaurants    map[string]*Restaurant
    orders         map[string]*Order
    deliveryAgents map[string]*DeliveryAgent
    mu             sync.RWMutex
}
```

**The four core operations:**

| Method | Lock | What it does |
|---|---|---|
| `PlaceOrder(custID, restID, items)` | Write lock | Validates customer + restaurant, creates order, stores it, notifies restaurant |
| `UpdateOrderStatus(orderID, status)` | Write lock | Updates order status, notifies customer, triggers agent assignment if Confirmed |
| `CancelOrder(orderID)` | Write lock | Validates Pending status, cancels, notifies customer + restaurant |
| `GetAvailableRestaurants()` | Read lock | Returns all registered restaurants |

**Key design point — `assignDeliveryAgent` is called inside the write lock:**

> "`assignDeliveryAgent` is a private method called from within `UpdateOrderStatus` — which already holds the write lock. This means the IsAvailable check and SetAvailable flip happen atomically from the service's perspective. No other goroutine can interleave between checking an agent's availability and claiming them. This prevents two orders from being assigned the same agent."

---

## Phase 4 — Walk Through the Three Core Flows

### Placing an order

```
caller: service.PlaceOrder("C001", "R001", orderItems)
  │
  ├── s.mu.Lock()
  │
  ├── customer := s.customers["C001"]   → John Doe
  ├── restaurant := s.restaurants["R001"] → Restaurant 1
  │
  ├── if customer == nil  → return error
  ├── if restaurant == nil → return error
  │
  ├── orderID := "ORD" + time.Now().UnixNano()
  ├── order := NewOrder(orderID, customer, restaurant)
  │
  ├── for each item in orderItems:
  │       order.AddItem(item)            → appends under order's write lock
  │
  ├── s.orders[orderID] = order
  ├── s.notifyRestaurant(order)          → stub: "Notifying restaurant about order ORD123"
  │
  └── s.mu.Unlock()
      return order, nil
```

---

### Confirming an order + auto-assigning a delivery agent

```
caller: service.UpdateOrderStatus("ORD123", OrderStatusConfirmed)
  │
  ├── s.mu.Lock()
  │
  ├── order := s.orders["ORD123"]
  ├── order.SetStatus(OrderStatusConfirmed)    → order's write lock
  ├── s.notifyCustomer(order)                  → "status: CONFIRMED"
  │
  ├── status == OrderStatusConfirmed → s.assignDeliveryAgent(order)
  │       │
  │       └── for each agent in s.deliveryAgents:
  │               agent.IsAvailable() → true (D001)
  │               agent.SetAvailable(false)        → agent's write lock
  │               order.AssignDeliveryAgent(agent) → order's write lock
  │               s.notifyDeliveryAgent(order)     → stub notification
  │               break
  │
  └── s.mu.Unlock()
```

---

### Cancelling an order

```
caller: service.CancelOrder("ORD456")
  │
  ├── s.mu.Lock()
  │
  ├── order := s.orders["ORD456"]
  ├── if order == nil → return error "order not found"
  │
  ├── order.GetStatus() → OrderStatusPending ✓
  │   (if not Pending → return error "cannot cancel order in current status")
  │
  ├── order.SetStatus(OrderStatusCancelled)
  ├── s.notifyCustomer(order)   → "status: CANCELLED"
  ├── s.notifyRestaurant(order) → "Notifying restaurant about order ORD456"
  │
  └── s.mu.Unlock()
```

**Note — agent is NOT released on cancellation in current code:**

> "If an agent was already assigned before cancellation (which can't happen in this design since agents are only assigned at Confirmed, and cancellation is only allowed at Pending), the agent's `available` flag would need to be reset to `true`. In a more complex flow where cancellation can happen post-confirmation, `CancelOrder` must call `agent.SetAvailable(true)` as a compensating action. Worth calling out as a production gap."

---

## Phase 5 — Patterns Used

| Pattern | Where | What to say |
|---|---|---|
| **Singleton** | `FoodDeliveryService` via `sync.Once` | "One global service registry, lazily initialised, goroutine-safe — no double-checked locking" |
| **State Machine** | `OrderStatus` + `SetStatus` + `CancelOrder` guard | "Order lifecycle is explicit: Pending → Confirmed → Preparing → OutForDelivery → Delivered, with Cancelled only from Pending" |
| **Observer (stub)** | `notifyCustomer`, `notifyRestaurant`, `notifyDeliveryAgent` | "Three notification hooks — currently stubs. In production these call a `NotificationService` — decoupled via interface" |
| **Strategy (implicit)** | Notification and assignment logic | "Assignment strategy is currently first-available. Could be plugged out for nearest-agent, highest-rated, or load-balanced strategy without changing the order flow" |
| **Mediator** | `FoodDeliveryService` | "The service mediates between Customer, Restaurant, Order, and DeliveryAgent. None of these entities reference each other directly — all coordination goes through the service" |
| **Encapsulation** | `MenuItem.available`, `DeliveryAgent.available` | "Both fields unexported, mutated only via locked methods — the entity owns its state transitions" |

---

## Phase 6 — Proactively Mention Extension Points

| Extension | Pattern / Mechanism | What you'd say |
|---|---|---|
| **Payment processing** | Strategy interface | "Add `Payment` interface with `ProcessPayment(amount float64) bool`. `PlaceOrder` takes a `Payment` parameter. CreditCard, UPI, Wallet implement it. Same pattern as the e-commerce system." |
| **Real-time agent tracking** | Observer + WebSocket | "Add `LocationUpdate(lat, lng float64)` to `DeliveryAgent`. On `OutForDelivery`, start a goroutine streaming agent location to customer via WebSocket or SSE." |
| **Smart agent assignment** | Strategy pattern | "Extract `assignDeliveryAgent` into an `AssignmentStrategy` interface. Implementations: `FirstAvailableStrategy`, `NearestAgentStrategy`, `LoadBalancedStrategy`. Swap at config time." |
| **Ratings** | Post-delivery hook | "On `OrderStatusDelivered`, trigger a `RatingService.RequestRating(order)`. Ratings stored per restaurant and per agent. `GetAvailableRestaurants` can sort by rating." |
| **Notifications** | Pub-Sub / Observer | "Replace stub `notifyCustomer` with a real `NotificationService` interface. SMS, push, email are concrete implementations. Decouple by publishing `OrderStatusChanged` events." |
| **Surge pricing** | Decorator on menu | "Wrap `MenuItem.Price` access through a `PricingStrategy`. During surge hours, `SurgePricingStrategy` applies a multiplier. `MenuItem` never changes." |
| **Order history per customer** | Extend `Customer` | "Add `Orders []*Order` to `Customer` and `AddOrder(order)` method with a mutex. Same pattern as `User` in the e-commerce system." |
| **Menu availability by time** | Time-aware wrapper | "Wrap `MenuItem.IsAvailable()` in a `TimeBasedAvailability` decorator that also checks business hours. Open/Closed — no changes to `MenuItem`." |

---

## Phase 7 — Trade-offs to Call Out

### Why does `PlaceOrder` not verify menu item availability?

> "The current `PlaceOrder` takes `[]*OrderItem` without checking whether each `MenuItem.IsAvailable()`. In production this is a critical gap — a customer could order a sold-out item. The fix: iterate items before creating the order, call `item.MenuItem.IsAvailable()`, return an error if any item is unavailable. This check must happen inside the write lock to be atomic — same TOCTOU concern as inventory in the e-commerce system."

### Why is `assignDeliveryAgent` using first-available, not nearest?

> "The current strategy iterates the `deliveryAgents` map and picks the first available one. Map iteration in Go is randomised — so it's not even consistently 'first registered'. For production, you'd want nearest agent (requires location data), or a priority queue ordered by availability time. The right design is to extract assignment into a `AssignmentStrategy` interface so you can swap algorithms without touching order logic."

### Why does `GetMenu` return a copy of the slice?

> "If `GetMenu` returned the raw `r.Menu` slice directly, callers could `append` to it — bypassing the mutex entirely. They could also hold a reference that becomes stale after `AddMenuItem` or `RemoveMenuItem`. Returning a copy under the read lock gives callers a safe snapshot. The trade-off is allocation cost — for large menus, you'd want a smarter approach like copy-on-write or versioned snapshots."

### Why is `CancelOrder` restricted to `OrderStatusPending` only?

> "Once an order is confirmed, a delivery agent has been assigned and the restaurant has started preparing. Cancellation at that point requires compensating actions: release the agent (reset `available = true`), possibly charge a cancellation fee, notify both parties differently. The current design avoids this complexity by only allowing cancellation before confirmation. In production you'd model each cancellation scenario explicitly with its own set of compensating actions."

### Why no `Payment` interface in this system vs. the e-commerce system?

> "The food delivery system has payment as an implicit TODO — there's no `Payment` interface in the diagram. This is a realistic early-stage design choice: get the ordering and delivery flow right first, wire in payment as a pluggable module later. If an interviewer asks, I'd say: `PlaceOrder` should accept a `Payment` interface parameter, identically to how the e-commerce `PlaceOrder` works. The pattern is the same — only the integration point differs."

### Limitations to call out honestly:

> "This design has no payment processing, no agent location tracking, no ratings, no estimated delivery time, and no menu item availability check at order placement. For production, these are critical. I'd position this as the clean in-memory LLD foundation — the architecture that Swiggy, Zomato, and DoorDash build on top of with real-time tracking, ML-based agent assignment, and distributed order state management."



## The One Sentence to Open With

> *"Before I start, let me confirm scope — a food delivery system sits between a simple order manager and a real-time logistics platform like Swiggy or DoorDash. The interesting design decisions are around the order status lifecycle, automatic agent assignment, menu availability, and the notification hooks. I'll design the clean in-memory core and call out exactly where payment, real-time tracking, smart assignment, and ratings would hook in."*

---

## Quick Reference — Component Interaction

```
                  ┌────────────────────────────────────────┐
                  │         FoodDeliveryService             │  ← singleton, sync.Once
                  │  customers:      map[string]*Customer   │
                  │  restaurants:    map[string]*Restaurant  │
                  │  orders:         map[string]*Order       │
                  │  deliveryAgents: map[string]*DeliveryAgent│
                  │  mu: sync.RWMutex                       │
                  └──┬──────────┬──────────────┬────────────┘
                     │          │              │
           Register  │    PlaceOrder      UpdateOrderStatus
                     │          │              │
              ┌──────▼──┐  ┌────▼─────────────▼──────────┐
              │Customer │  │           Order               │
              │(passive)│  │  customer  *Customer          │
              └─────────┘  │  restaurant *Restaurant       │
                           │  items      []*OrderItem      │
              ┌────────────│  status     OrderStatus       │
              │            │  agent      *DeliveryAgent    │
              │            │  mu         sync.RWMutex      │
              │            └──────────────────┬────────────┘
              │                               │
      ┌───────▼────────┐           ┌──────────▼──────────┐
      │  DeliveryAgent │           │      OrderItem       │
      │  available bool│           │  MenuItem *MenuItem  │
      │  mu RWMutex    │           │  Quantity int        │
      │  IsAvailable() │           └──────────┬──────────┘
      │  SetAvailable()│                      │
      └────────────────┘           ┌──────────▼──────────┐
                                   │      Restaurant      │
                                   │  Menu []*MenuItem    │
                                   │  mu   RWMutex        │
                                   │  GetMenu() → copy    │
                                   └──────────┬──────────┘
                                              │
                                   ┌──────────▼──────────┐
                                   │    Menu (MenuItem)   │
                                   │  available bool      │
                                   │  mu RWMutex          │
                                   │  IsAvailable()       │
                                   │  SetAvailable()      │
                                   └─────────────────────┘
```

---

## Order Status Lifecycle

```
                    ┌──────────┐
                    │ PENDING  │ ◄── initial state on PlaceOrder
                    └────┬─────┘
                         │ UpdateOrderStatus(Confirmed)
                         │ + assignDeliveryAgent()
                    ┌────▼──────────┐
                    │  CONFIRMED    │
                    └────┬──────────┘
                         │ UpdateOrderStatus(Preparing)
                    ┌────▼──────────┐
                    │   PREPARING   │
                    └────┬──────────┘
                         │ UpdateOrderStatus(OutForDelivery)
                    ┌────▼────────────────┐
                    │  OUT_FOR_DELIVERY   │
                    └────┬────────────────┘
                         │ UpdateOrderStatus(Delivered)
                    ┌────▼──────────┐
                    │   DELIVERED   │  ◄── terminal state
                    └───────────────┘

    From PENDING only:
                    ┌────▼──────────┐
                    │  CANCELLED    │  ◄── terminal state
                    └───────────────┘
                    (CancelOrder guards: only allowed from PENDING)
```

---

## Concurrency Model at a Glance

```
FoodDeliveryService.mu (sync.RWMutex)

  RegisterCustomer()       →  mu.Lock()    (exclusive write — setup)
  RegisterRestaurant()     →  mu.Lock()    (exclusive write — setup)
  RegisterDeliveryAgent()  →  mu.Lock()    (exclusive write — setup)
  PlaceOrder()             →  mu.Lock()    (exclusive write — full transaction)
  UpdateOrderStatus()      →  mu.Lock()    (exclusive write — includes agent assignment)
  CancelOrder()            →  mu.Lock()    (exclusive write — status guard + notify)
  GetAvailableRestaurants()→  mu.RLock()   (shared read — concurrent browsing)
  GetRestaurantMenu()      →  mu.RLock()   (shared read — concurrent menu fetch)

Per-entity mutexes (fine-grained):

  Order.mu          →  protects Items, Status, DeliveryAgent fields
  DeliveryAgent.mu  →  protects available field
  MenuItem.mu       →  protects available field
  Restaurant.mu     →  protects Menu slice

Result:
  ✓ Multiple customers browsing restaurants simultaneously → concurrent (RLock)
  ✓ Two orders being updated simultaneously → concurrent (different Order.mu)
  ✓ Agent assignment during status update → atomic (inside service WLock)
  ✓ Same agent cannot be double-assigned → prevented by service WLock scope
  ✓ Menu item toggled while customers browse → fine-grained MenuItem.mu
```

---

*Good luck with your LLD interviews!*
