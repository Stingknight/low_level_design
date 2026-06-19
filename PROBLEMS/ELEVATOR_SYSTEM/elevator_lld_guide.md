# Elevator System — LLD Interview Explanation Guide

---

## Problem Statement

Design an elevator system that manages multiple elevators, accepts floor requests, assigns the optimal elevator to each request, and processes requests concurrently — with each elevator running independently in its own goroutine.

---

## Phase 1 — Clarify Requirements First *(2–3 minutes)*

- "How many elevators and floors does the building have?"
- "Should we assign the nearest elevator, or factor in direction too?"
- "Can an elevator carry multiple requests at once, or one at a time?"
- "Should we support priority requests — emergency, VIP floor?"
- "Do we need to handle elevator capacity — max people per elevator?"
- "Should the elevator stop at intermediate floors on the way up/down, or go directly?"

Then scope it:

> *"I'll design: multiple elevators each running in their own goroutine, a controller that accepts requests and assigns the nearest elevator, and each elevator processing one request at a time from its own buffered channel. I'll call out where direction-aware scheduling, capacity limits, and intermediate stops would hook in."*

---

## Phase 2 — Build Bottom-Up

```
Request              ← pure data: source floor + destination floor
Elevator             ← owns its floor state, direction, and request channel
ElevatorController   ← owns all elevators, handles assignment
```

This is the simplest class hierarchy across all the systems we've designed — three classes, no interface, no singleton. The complexity here is entirely in the concurrency model, not the object model.

---

## Phase 3 — Explain Each Class With Its Responsibility

---

### `Request`

> "`Request` is a pure value object — source floor and destination floor. No behaviour, no mutex. Created by the controller and pushed into an elevator's channel. It travels through the system as a message."

```go
type Request struct {
    SourceFloor      int
    DestinationFloor int
}
```

---

### `Direction`

> "`Direction` is a simple enum — Up or Down. Each elevator tracks its current direction so the controller can later use it for smarter assignment. The `String()` method makes it human-readable in logs. Currently the direction is set inside `processRequest` based on which way the elevator needs to move — it's derived state, not input."

```go
type Direction int

const (
    DirectionUp Direction = iota
    DirectionDown
)
```

---

### `Elevator` — the heart of the design

> "`Elevator` is the most interesting class. It owns: its current floor, its direction, a **buffered channel** for incoming requests, and a stop channel for shutdown. Each elevator runs in its own goroutine via `Run()`. The channel is both the queue and the synchronisation mechanism — the goroutine blocks on the channel waiting for the next request, then processes it, then waits again."

```go
type Elevator struct {
    id               int
    capacity         int
    currentFloor     int
    currentDirection Direction
    requests         chan *Request    // buffered — capacity = elevator capacity
    stopChan         chan struct{}    // signals shutdown
    mu               sync.RWMutex   // protects currentFloor
}
```

**`Run()` — the elevator's event loop:**

```go
func (e *Elevator) Run() {
    go func() {
        for {
            select {
            case request := <-e.requests:
                e.processRequest(request)
            case <-e.stopChan:
                return
            }
        }
    }()
}
```

> "This `select` loop is the core concurrency model. The goroutine waits for either a new request or a stop signal. When a request arrives, it processes it synchronously — moves floor by floor with a simulated delay. When done, it loops back and waits again. The elevator is always doing exactly one thing: waiting, or moving."

**`AddRequest()` — non-blocking push:**

```go
func (e *Elevator) AddRequest(request *Request) bool {
    select {
    case e.requests <- request:
        return true
    default:
        return false  // channel full — elevator is at capacity
    }
}
```

> "The `select` with a `default` case makes this non-blocking. If the channel is full, it returns false immediately instead of blocking the caller. The controller can then try another elevator. This is the right pattern — callers should never block waiting for an elevator's queue to drain."

**`processRequest()` — floor by floor movement:**

```go
func (e *Elevator) processRequest(request *Request) {
    startFloor := e.getCurrentFloor()
    endFloor := request.DestinationFloor

    if startFloor < endFloor {
        e.currentDirection = DirectionUp
        for i := startFloor; i <= endFloor; i++ {
            e.setCurrentFloor(i)
            time.Sleep(time.Second)
        }
    } else if startFloor > endFloor {
        e.currentDirection = DirectionDown
        for i := startFloor; i >= endFloor; i-- {
            e.setCurrentFloor(i)
            time.Sleep(time.Second)
        }
    }
}
```

> "The elevator moves one floor at a time with a 1-second delay — simulating real movement. `setCurrentFloor` updates under a write lock so `getCurrentFloor` reads from other goroutines always see a consistent value. Notice the source floor is ignored — the elevator starts from wherever it currently is, not from `request.SourceFloor`. This is a simplification worth calling out."

**Why does `Elevator` have its own `RWMutex`?**

> "`currentFloor` is read by `findOptimalElevator` in the controller goroutine and written by `processRequest` in the elevator's own goroutine — two different goroutines. That's a data race without a lock. `getCurrentFloor` holds `RLock`; `setCurrentFloor` holds `Lock`. This is the only field that needs protection — `direction` is only written inside `processRequest` which runs in the elevator's goroutine, so no race there."

---

### `ElevatorController`

> "`ElevatorController` owns the slice of all elevators. It creates them, starts them, and routes incoming requests to the right one. It has one `RWMutex` protecting the `elevators` slice — in case elevators are added or removed at runtime. `RequestElevator` is the public API: find the optimal elevator, create a request, push it."

```go
type ElevatorController struct {
    elevators []*Elevator
    mu        sync.RWMutex
}
```

**`NewElevatorController` — creates and starts all elevators:**

```go
func NewElevatorController(numElevators, capacity int) *ElevatorController {
    controller := &ElevatorController{
        elevators: make([]*Elevator, numElevators),
    }
    for i := 0; i < numElevators; i++ {
        elevator := NewElevator(i+1, capacity)
        controller.elevators[i] = elevator
        elevator.Run()   // starts goroutine immediately
    }
    return controller
}
```

> "Each elevator's goroutine is started right here at creation time — not lazily on first request. This means all elevators are ready and waiting before any request comes in. The goroutines are cheap — they block on the channel doing nothing until a request arrives."

**`findOptimalElevator` — nearest elevator wins:**

```go
func (ec *ElevatorController) findOptimalElevator(sourceFloor, destinationFloor int) *Elevator {
    ec.mu.RLock()
    defer ec.mu.RUnlock()

    var optimalElevator *Elevator
    minDistance := math.MaxInt32

    for _, elevator := range ec.elevators {
        distance := int(math.Abs(float64(sourceFloor - elevator.getCurrentFloor())))
        if distance < minDistance {
            minDistance = distance
            optimalElevator = elevator
        }
    }
    return optimalElevator
}
```

> "The current strategy is pure distance — whichever elevator's current floor is closest to the source floor wins. It ignores direction, load, and whether the elevator is already moving toward the source. This is the simplest correct algorithm. The production upgrade is SCAN or LOOK scheduling — factor in direction so an elevator already moving toward your floor gets priority over a closer one moving away."

**`Stop()` — graceful shutdown:**

```go
func (ec *ElevatorController) Stop() {
    for _, elevator := range ec.elevators {
        elevator.Stop()   // closes stopChan → goroutine exits on next select
    }
}
```

> "Closing `stopChan` is Go's idiomatic broadcast signal — all goroutines reading from that channel receive the zero value and the `case <-e.stopChan` fires. It's better than sending N signals to N goroutines because close is received by all readers simultaneously."

---

## Phase 4 — Walk Through the Core Flow

### A request comes in

```
caller: controller.RequestElevator(5, 10)
  │
  ├── findOptimalElevator(5, 10)
  │       ├── ec.mu.RLock()
  │       ├── elevator1.getCurrentFloor() → 1  distance = |5-1| = 4
  │       ├── elevator2.getCurrentFloor() → 3  distance = |5-3| = 2  ← nearest
  │       ├── elevator3.getCurrentFloor() → 8  distance = |5-8| = 3
  │       └── returns elevator2
  │
  ├── request := NewRequest(5, 10)
  └── elevator2.AddRequest(request)
              └── requests <- request   ← pushed to elevator2's channel

elevator2 goroutine (running independently):
  ├── receives request from channel
  └── processRequest(request)
          ├── startFloor = 3 (current floor)
          ├── endFloor = 10
          ├── direction = UP
          └── moves: 3→4→5→6→7→8→9→10  (1 second per floor)
```

---

### Three requests processed concurrently

```
controller.RequestElevator(5, 10)  → assigned to elevator2
controller.RequestElevator(3, 7)   → assigned to elevator1
controller.RequestElevator(8, 2)   → assigned to elevator3

All three elevators process their requests simultaneously in separate goroutines.
No elevator blocks another. ✓

controller.RequestElevator(1, 9)   → assigned to nearest elevator at that moment
                                     (whichever finished first or is closest)
```

---

## Phase 5 — What Makes This System Unique

### No singleton, no service registry

> "Every other system we've designed has a singleton service that owns registries. This system doesn't need one — `ElevatorController` is created directly and passed around. There's no global state. This is appropriate because an elevator system is typically embedded in a larger building management system — making it a singleton would limit reuse."

### Channel per elevator, not one shared queue

> "Each elevator has its own `chan *Request`. The controller pushes requests to individual elevators — not to a shared queue that elevators compete on. This means assignment happens at dispatch time (controller decides), not at pick-up time (elevator decides). The trade-off: if elevator2's channel fills up, the request is rejected — the controller should try another elevator. The current code doesn't handle this retry — worth calling out."

### Two levels of concurrency

> "This system has two distinct concurrency concerns. First: the controller's `elevators` slice could be read by `findOptimalElevator` while being modified (if we add/remove elevators) — protected by `ec.mu`. Second: each elevator's `currentFloor` is read by the controller and written by the elevator's goroutine — protected by `e.mu`. Two separate mutexes for two separate scopes."

---

## Phase 6 — Extension Points

| Extension | How you'd add it |
|---|---|
| **Direction-aware scheduling** | In `findOptimalElevator`, if elevator is moving UP and source is above it, prefer it over a closer elevator moving away. LOOK/SCAN algorithm. |
| **Capacity tracking** | Add `currentLoad int` to `Elevator`. `AddRequest` rejects if `currentLoad >= capacity`. Decrement on delivery. |
| **Intermediate stops** | Instead of going directly to destination, collect all pending requests going in the same direction and stop at each floor along the way. Priority queue ordered by floor. |
| **Retry on full queue** | In `RequestElevator`, if `AddRequest` returns false, try the next nearest elevator instead of dropping the request. |

---

## Phase 7 — Trade-offs to Call Out

### The source floor is ignored in `processRequest`

> "The elevator moves from its `currentFloor` to `request.DestinationFloor` — it never explicitly goes to `request.SourceFloor` first to pick up the passenger. This means the simulation skips the pickup step. In production, `processRequest` would first move to `SourceFloor`, open doors, wait, then move to `DestinationFloor`. Worth flagging as a deliberate simplification."

### What if `AddRequest` returns false?

> "`RequestElevator` calls `elevator.AddRequest(request)` but ignores the return value. If the channel is full, the request is silently dropped. In production, the controller should retry with the next best elevator, or queue the request itself and retry when an elevator becomes available. This is the biggest correctness gap in the current design."

### `findOptimalElevator` reads `currentFloor` under `ec.RLock` but not atomically with `AddRequest`

> "There's a TOCTOU gap: the controller finds the nearest elevator, then releases `ec.RLock`, then calls `AddRequest`. In between, the elevator might move to a different floor. This is acceptable — the assignment was optimal at decision time, and by the time the elevator receives the request, it will naturally move to the right floor anyway. For pure proximity-based scheduling, this gap doesn't cause correctness issues."

---

## The One Sentence to Open With

> *"Before I start, let me confirm scope — an elevator system looks simple but the interesting design decision is the concurrency model: each elevator should run independently without blocking others. I'll use a goroutine per elevator with a buffered channel as its request queue, and a controller that assigns requests to the nearest elevator. I'll call out where direction-aware scheduling and intermediate stops would upgrade the algorithm."*

---

## Quick Reference — Component Interaction

```
           ┌──────────────────────────────────────┐
           │          ElevatorController           │
           │  elevators: []*Elevator               │
           │  mu:        sync.RWMutex              │
           │                                       │
           │  RequestElevator(src, dst)            │
           │    └── findOptimalElevator(src, dst)  │
           │          └── nearest by currentFloor  │
           └──────────────┬───────────────────────┘
                          │ AddRequest(request)
             ┌────────────┼────────────┐
             │            │            │
      ┌──────▼───┐ ┌──────▼───┐ ┌─────▼────┐
      │Elevator 1│ │Elevator 2│ │Elevator 3│   ← each owns a goroutine
      │chan(cap5)│ │chan(cap5)│ │chan(cap5)│   ← buffered channel queue
      │floor: 1  │ │floor: 3  │ │floor: 8  │   ← currentFloor (RWMutex)
      └──────────┘ └──────────┘ └──────────┘
           │              │            │
      goroutine      goroutine    goroutine
      processReq()  processReq() processReq()
      (sequential    (sequential  (sequential
       per elevator)  per elevator) per elevator)
```

---

## Concurrency Model at a Glance

```
ElevatorController.mu (sync.RWMutex)

  findOptimalElevator()  →  mu.RLock()   (reads elevators slice)
  Stop()                 →  mu.Lock()    (iterates to stop all)

Elevator.mu (sync.RWMutex) — per elevator, protects currentFloor

  setCurrentFloor()      →  mu.Lock()    (written by elevator goroutine)
  getCurrentFloor()      →  mu.RLock()   (read by controller goroutine)

Elevator.requests (chan *Request, buffered)

  AddRequest()           →  non-blocking send (select + default)
  processRequest()       →  blocking receive (select + stopChan)

Result:
  ✓ All elevators move concurrently (separate goroutines)
  ✓ Controller reads floors safely while elevators update them (RWMutex)
  ✓ Full channel rejects request immediately (non-blocking select)
  ✓ Graceful shutdown via closed stopChan (broadcast to all goroutines)
```

---

## Patterns & Principles

### Patterns Used

| Pattern | Where |
|---|---|
| **Producer-Consumer** | Controller pushes requests; each elevator goroutine consumes from its channel |
| **Strategy (implicit)** | `findOptimalElevator` is a pluggable algorithm — swap nearest-first for SCAN without changing Elevator |

### Principles Applied

| Principle | Where |
|---|---|
| **Single Responsibility** | `Elevator` moves; `ElevatorController` assigns; `Request` carries data |
| **Encapsulation** | `currentFloor` unexported — read/write only via locked methods |
| **Separation of Concerns** | Assignment logic in controller; movement logic in elevator — neither knows the other's internals |
| **Fail Fast** | `AddRequest` returns false immediately if channel full — never blocks the caller |
