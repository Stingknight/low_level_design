# Movie Ticket Booking System — LLD Interview Explanation Guide

---

## Problem Statement

Design an extensible Movie Ticket Booking system that supports movie and theatre management, show scheduling, seat selection, booking lifecycle, and concurrent seat reservation — ensuring no two users can book the same seat for the same show.

---

## Phase 1 — Clarify Requirements First *(2–3 minutes)*

Before drawing anything, ask clarifying questions:

- "Can a user book multiple seats in one booking, or one seat per booking?"
- "Should seat pricing vary by type — normal vs premium?"
- "Is payment processing in scope, or just the booking flow?"
- "Can a confirmed booking be cancelled? Does it release the seats?"
- "Should we support searching shows by movie, by theatre, or both?"
- "Do we need a seat hold / reservation timer — book within 10 minutes or seats release?"

Then scope it explicitly:

> *"I'll design: movie and theatre registration, show scheduling with seat maps, booking with availability check, confirm and cancel lifecycle, and thread-safe concurrent seat reservation. I'll call out where payment, seat hold timers, and search indexing would hook in."*

---

## Phase 2 — Build Bottom-Up, Not From the Service Down

Most candidates start with `MovieBookingService`. Don't. Start with the smallest units.

> "The atomic units are `Movie` and `Seat` — pure data. `Show` ties a movie to a time slot and owns a seat map. `Theatre` owns its shows. `Booking` is a snapshot created at reservation time. `MovieTicketBookingSystem` is the singleton orchestrator on top."

```
Movie                              ← pure data, no behaviour
User                               ← pure data, no behaviour
Seat                               ← data + availability state (Available/Booked)
Show                               ← ties Movie + time window + seat map
Theatre                            ← owns its shows collection
Booking                            ← snapshot: user + show + seats + status
MovieTicketBookingSystem(singleton)← registry + orchestration + booking logic
```

---

## Phase 3 — Explain Each Class With Its Responsibility

---

### `Movie`

> "`Movie` is a pure value object — ID, title, description, duration. No behaviour, no mutex. It's set once at registration and never mutated. Immutable after creation means no concurrency concern — no lock needed. If we add mutable fields like ratings or release status later, we'd add a mutex then. Don't add synchronisation primitives you don't need yet."

```go
type Movie struct {
    ID              string
    Title           string
    Description     string

}
```

---

### `User`

> "`User` is also a pure passive data entity — ID, name, email. It doesn't make bookings; `MovieTicketBookingSystem` does. Keeping `User` as dumb data means it has zero dependencies on `Show`, `Booking`, or `Seat`. If we later add booking history to `User`, we add an `Orders []*Booking` field with a mutex — same pattern as `User` in the e-commerce system."

```go
type User struct {
    ID    string
    Name  string
    Email string
}
```

---

### `Seat` — the most concurrency-sensitive entity

> "`Seat` owns one critical piece of mutable state: `status` — either Available or Booked. This is the field every concurrent booking attempt fights over. `GetStatus` holds a read lock; `SetStatus` holds a write lock. The seat owns its own state transitions — no other class reaches into `seat.status` directly."

```go
type Seat struct {
    ID     string
    Row    int
    Column int
    Type   SeatType    // Normal or Premium
    Price  float64
    status SeatStatus  // unexported — only via methods
    mu     sync.RWMutex
}

func (s *Seat) GetStatus() SeatStatus {
    s.mu.RLock()
    defer s.mu.RUnlock()
    return s.status
}

func (s *Seat) SetStatus(status SeatStatus) {
    s.mu.Lock()
    defer s.mu.Unlock()
    s.status = status
}
```

**Key design point — why does `Seat` have its own mutex AND the service has one?**

> "The service mutex protects the service's maps — the booking registry. The seat mutex protects the seat's own `status` field. These are different scopes. Two goroutines updating seats in *different* shows don't need to block each other — per-seat locking allows that. The service-level write lock during `BookTickets` handles the check-then-mark atomicity; the seat mutex handles isolated field access outside that context — for example, when a theatre admin marks a seat as unavailable for maintenance."

**`SeatType` — why an enum and not a boolean `isPremium`?**

> "A boolean `isPremium` only allows two types. A `SeatType` enum — Normal, Premium — allows VIP, Accessible, Lounge as future additions without changing the `Seat` struct or any pricing logic. Open to extension, closed to modification."

---

### `Show`

> "`Show` ties a `*Movie` to a time window and owns the seat map for that screening. The seat map is `map[string]*Seat` keyed by seat ID — O(1) lookup when a user selects a specific seat. `Show` has no mutex of its own because seat mutations go through each `Seat`'s own mutex, and show-level access (reading the seat map) happens inside the service's write lock during `BookTickets`."

```go
type Show struct {
    ID        string
    Movie     *Movie
    StartTime time.Time
    EndTime   time.Time
    Seats     map[string]*Seat
}
```

**Key design point — `Show` does not own booking logic:**

> "`Show` is a data container. It doesn't know about bookings, users, or payment. All booking logic lives in `MovieTicketBookingSystem`. This keeps `Show` clean and reusable — a show could be displayed, searched, or scheduled without any booking machinery."

**Key design point — `EndTime` is derived, not user input:**

> "In production, `EndTime = StartTime + movie.DurationMinutes`. Storing it explicitly makes queries like 'find shows ending before 10pm' O(1) instead of requiring duration arithmetic on every record. It's a deliberate denormalisation for query performance."

---

### `Theatre`

> "`Theatre` owns its shows. It has its own `sync.RWMutex` protecting the `Shows map[string]*Show`. `AddShow` takes a write lock; `GetShow` and `GetAllShows` take read locks. The key architectural decision: shows are added to theatres directly — `theatre.AddShow(show)` — not registered through the booking system. The booking system only manages the theatre registry, not the show registry. This gives each theatre autonomy over its own schedule."

```go
type Theater struct {
    ID       string
    Name     string
    Location string
    Shows    map[string]*Show
    mu       sync.RWMutex
}

func (t *Theater) AddShow(show *Show) {
    t.mu.Lock()
    defer t.mu.Unlock()
    t.Shows[show.ID] = show
}

func (t *Theater) GetAllShows() []*Show {
    t.mu.RLock()
    defer t.mu.RUnlock()
    shows := make([]*Show, 0, len(t.Shows))
    for _, show := range t.Shows {
        shows = append(shows, show)
    }
    return shows
}
```

**Why does `Theatre` manage its own shows instead of the booking system?**

> "If `MovieTicketBookingSystem` managed shows directly, adding a show would require going through the service. That makes `Theatre` a dumb label and the service a god class. Instead, `Theatre` owns its schedule — you add shows to theatres, and theatres to the system. The service only needs to know which theatres exist; it delegates show queries to each theatre. This is the **Mediator** boundary done right."

---

### `Booking`

> "`Booking` is a snapshot created at reservation time — it freezes the user, show, seats selected, total price, and initial status. After creation, only `Status` changes (Pending → Confirmed or Cancelled). Notice `Booking` has no mutex — status mutations happen inside the service's write lock, so the service mutex provides the protection. No need for a per-booking mutex unless we introduce concurrent booking-level operations."

```go
type Booking struct {
    ID         string
    User       *User
    Show       *Show
    Seats      []*Seat
    TotalPrice float64
    Status     BookingStatus  // Pending, Confirmed, Cancelled
}
```

**`BookingStatus` as a state machine:**

> "Three states: Pending → Confirmed, or Pending/Confirmed → Cancelled. `ConfirmBooking` guards: only Pending bookings can be confirmed. `CancelBooking` guards: already-cancelled bookings return an error. In production I'd add a transition table — `map[BookingStatus][]BookingStatus` — checked inside a `SetStatus` method on `Booking`. That's a one-file change."

---

### `MovieTicketBookingSystem` — Singleton Orchestrator

> "`MovieTicketBookingSystem` is the singleton via `sync.Once`. It owns three registries: movies, theatres, bookings. It does NOT own a shows registry — shows live inside theatres. The service's `RWMutex` protects these maps. Reads (get movie, get all theatres) hold `RLock`. Writes (add movie, book tickets, confirm, cancel) hold `Lock`."

```go
type MovieTicketBookingSystem struct {
    movies       map[string]*Movie
    theaters     map[string]*Theater
    bookings     map[string]*Booking
    mu           sync.RWMutex
    bookingCount int64  // atomic counter for ID generation
}
```

**`atomic.AddInt64` for booking ID — why not just a mutex?**

> "`bookingCount` is incremented every time a booking is created. Using `atomic.AddInt64` means the counter increment is lock-free — it doesn't need to hold the service mutex. This is correct because the service write lock is already held during `BookTickets`, but using atomics here signals awareness that the counter could also be safely incremented outside a lock context if needed. It's the right primitive for a monotonic counter."

---

## Phase 4 — Walk Through the Three Core Flows

### Booking seats

```
caller: system.BookTickets(user1, show1, [seat"1-5", seat"1-6"])
  │
  ├── bs.mu.Lock()
  │
  ├── for each selectedSeat:
  │       showSeat := show.Seats[seat.ID]
  │       if !exists → return error "seat does not exist in this show"
  │       if showSeat.GetStatus() != Available → return error "seat not available"
  │
  ├── for each selectedSeat:
  │       show.Seats[seat.ID].SetStatus(SeatStatusBooked)  ← mark booked
  │
  ├── totalPrice = sum of seat.GetPrice()
  │
  ├── bookingID := generateBookingID()   ← atomic counter + timestamp
  ├── booking := NewBooking(bookingID, user, show, seats, totalPrice, Pending)
  ├── bs.bookings[bookingID] = booking
  │
  └── bs.mu.Unlock()
      return booking, nil
```

---

### Two users racing for the same seat

```
goroutine 1: user1 → BookTickets(show1, ["1-5"])
             acquires bs.mu.Lock()
             GetStatus("1-5") → Available
             SetStatus("1-5", Booked)
             creates booking → releases lock

goroutine 2: user2 → BookTickets(show1, ["1-5"])
             was blocked on bs.mu.Lock()
             now acquires lock
             GetStatus("1-5") → Booked
             returns error "seat 1-5 is not available" ✓

Result:
  No double booking. No torn seat state. ✓
```

> "This is the most critical correctness guarantee in the entire system. The check (`GetStatus`) and the mark (`SetStatus`) must be atomic from the system's perspective. Both happen inside the service write lock — no goroutine can interleave between them. This is the same TOCTOU problem as inventory in the e-commerce system and agent assignment in the food delivery system."

---

### Cancelling a booking and releasing seats

```
caller: system.CancelBooking("BKG20240101120000000001")
  │
  ├── bs.mu.Lock()
  │
  ├── booking := bs.bookings[bookingID]
  ├── if booking == nil → return error "booking not found"
  ├── if booking.Status == Cancelled → return error "already cancelled"
  │
  ├── booking.Status = BookingStatusCancelled
  │
  ├── for each seat in booking.Seats:
  │       booking.Show.Seats[seat.ID].SetStatus(SeatStatusAvailable)  ← release
  │
  └── bs.mu.Unlock()
```

**Key point — seats are released immediately on cancel:**

> "Releasing seats synchronously inside `CancelBooking` means they become available to other users the moment the lock is released. There's no background job, no eventual consistency. In production you might add a refund step before releasing seats — if the refund fails, the cancellation should roll back. That's where the saga pattern would hook in."

---

## Phase 5 — What Makes This System Different From the Others

### Shows live inside Theatres, not the service

> "In the food delivery system, orders live in the service. In this system, shows live in theatres. This is a deliberate ownership boundary — a theatre knows its own schedule. The service doesn't need a `shows map[string]*Show` because it delegates show queries to each theatre. Adding `system.GetShowsByMovie(movieID)` would iterate theatres and call `theatre.GetAllShows()` — the service aggregates, theatres own."

### `atomic.AddInt64` for booking ID generation

> "Most LLD systems use `time.Now().UnixNano()` for IDs — which can collide under high concurrency. This system uses an atomic counter combined with a timestamp: `BKG20240101120000000001`. The atomic counter is the tie-breaker. This is production-grade ID generation — unique, monotonically increasing, no lock required."

### `CreateSeats` as a factory function

> "`CreateSeats(rows, columns int)` generates the full seat map for a show. First two rows are premium at ₹150; rest are normal at ₹100. This is a **Factory Function** — seat creation logic is centralised. If pricing tiers change (add VIP section, add accessible seating), you change one function. The rest of the system never cares how seats are priced."

---

## Phase 6 — Extension Points

| Extension | How you'd add it |
|---|---|
| **Payment processing** | Add `Payment` interface with `ProcessPayment(amount float64) bool`. `BookTickets` takes a `Payment` parameter. Charge before marking seats booked — if payment fails, return error without touching seat status. |
| **Seat hold timer** | On `BookTickets`, start a goroutine with a 10-minute timer. If `ConfirmBooking` isn't called in time, auto-cancel: release seats, set status Expired. Add `BookingStatusExpired` to the state machine. |
| **Search by movie** | Add `GetShowsByMovie(movieID string) []*Show`. Iterate theatres, call `theatre.GetAllShows()`, filter by `show.Movie.ID`. For production, maintain an inverted index `map[movieID][]*Show` — updated on `AddShow`. |
| **Multiple seat types** | Extend `SeatType` enum: `SeatTypeNormal`, `SeatTypePremium`, `SeatTypeVIP`, `SeatTypeAccessible`. Pricing strategy moves to a `PricingStrategy` interface — `GetPrice(seatType SeatType) float64`. Swap pricing without touching `Seat`. |
| **Booking history per user** | Add `Bookings []*Booking` to `User` with a mutex and `AddBooking` method. `BookTickets` calls `user.AddBooking(booking)` after creation. Same pattern as `User.Orders` in the e-commerce system. |
| **Refund on cancel** | `CancelBooking` takes a `Payment` parameter. Call `payment.Refund(booking.TotalPrice)` before releasing seats. If refund fails, return error — seats stay booked. Compensating transaction pattern. |


---

## Phase 7 — Trade-offs to Call Out

### Why does `BookTickets` hold the service write lock for the full operation?

> "The availability check and seat marking must be atomic — same TOCTOU reasoning as every other system we've designed. The trade-off is that all booking attempts serialize under this lock. For a high-traffic show (movie release day), this becomes a bottleneck. The production solution: shard the lock by show ID — `map[showID]*sync.Mutex`. Bookings for different shows proceed concurrently; only bookings for the same show serialize. I'd call this out as a deliberate upgrade path."

### Why does `Booking` have no mutex of its own?

> "`Booking.Status` is only mutated in `ConfirmBooking` and `CancelBooking`, both of which hold the service write lock. So the service mutex is the protection. If we later add concurrent booking-level operations — partial refunds, item-level cancellation — we'd add a per-booking mutex then. Don't add locks you don't need."

### Why two separate loops in `BookTickets` — check all, then mark all?

> "If we checked and marked in one loop, we could partially mark seats before discovering a later seat is unavailable. The caller would get an error, but some seats would already be marked booked — a leaked state. By checking all seats first in a read-only pass, then marking in a second pass only after all checks pass, we ensure all-or-nothing semantics. No partial bookings."

### What happens if `SetStatus(Booked)` is called but the service crashes before storing the booking?

> "In this in-memory design, a crash loses everything anyway. In a production system with persistence, you'd use a database transaction: mark seats booked and insert the booking record in one atomic DB transaction. If the transaction fails, seats are never marked. That's the production answer to this gap — worth calling out."


## Quick Reference — Component Interaction

```
           ┌──────────────────────────────────────────────┐
           │         MovieTicketBookingSystem              │  ← singleton, sync.Once
           │  movies:   map[string]*Movie                  │
           │  theaters: map[string]*Theater                │
           │  bookings: map[string]*Booking                │
           │  mu:       sync.RWMutex                       │
           │  bookingCount: int64 (atomic)                 │
           └──────┬──────────────┬────────────────────────┘
                  │              │
         AddTheater         BookTickets(user, show, seats)
                  │              │
         ┌────────▼──────┐  ┌────▼──────────────────────────────┐
         │    Theater    │  │             Booking                │
         │  Shows map    │  │  user   *User                     │
         │  mu RWMutex   │  │  show   *Show                     │
         │  AddShow()    │  │  seats  []*Seat                   │
         │  GetAllShows()│  │  status BookingStatus             │
         └────────┬──────┘  └───────────────────────────────────┘
                  │
         ┌────────▼──────┐
         │     Show      │
         │  movie *Movie │
         │  seats map    │──────► Seat (per seat mutex)
         │  startTime    │         status: Available/Booked
         │  endTime      │         type:   Normal/Premium
         └───────────────┘         price:  float64
```

---

## Booking Status Lifecycle

```
                  ┌───────────┐
                  │  PENDING  │  ← created by BookTickets
                  └─────┬─────┘
                        │
           ┌────────────┴────────────┐
           │                         │
    ConfirmBooking()           CancelBooking()
           │                         │
    ┌──────▼──────┐          ┌───────▼──────┐
    │  CONFIRMED  │          │  CANCELLED   │  ← seats released
    └─────────────┘          └──────────────┘
           │
    CancelBooking()
           │
    ┌──────▼──────┐
    │  CANCELLED  │  ← seats released
    └─────────────┘
```

---

## Concurrency Model at a Glance

```
MovieTicketBookingSystem.mu (sync.RWMutex)

  AddMovie()        →  mu.Lock()    (exclusive write)
  AddTheater()      →  mu.Lock()    (exclusive write)
  BookTickets()     →  mu.Lock()    (exclusive — check + mark seats + create booking)
  ConfirmBooking()  →  mu.Lock()    (exclusive — status update)
  CancelBooking()   →  mu.Lock()    (exclusive — status update + seat release)
  GetAllMovies()    →  mu.RLock()   (shared read)
  GetAllTheaters()  →  mu.RLock()   (shared read)

Theater.mu (sync.RWMutex) — per-theatre show management

  AddShow()         →  mu.Lock()    (exclusive write)
  GetAllShows()     →  mu.RLock()   (shared read)

Seat.mu (sync.RWMutex) — per-seat status

  SetStatus()       →  mu.Lock()    (exclusive write)
  GetStatus()       →  mu.RLock()   (shared read)

bookingCount       →  atomic.AddInt64 (lock-free counter)

Result:
  ✓ Multiple users browsing movies/theatres simultaneously → concurrent (RLock)
  ✓ Two users booking seats in different shows → concurrent (different show seat maps)
  ✓ Two users booking same seat in same show → serialised (service WLock)
  ✓ No double booking. No torn seat state.
```
