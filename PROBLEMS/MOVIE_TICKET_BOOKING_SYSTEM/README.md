# Movie Ticket Booking System - Design Overview

## System Components

**User** - Customer who books tickets  
**Movie** - Film with title, description, and duration  
**Theater** - Cinema hall that manages its shows  
**Show** - Movie screening with specific time and seats  
**Seat** - Individual seat with type (Normal/Premium), price, and status  
**Booking** - Ticket reservation with selected seats and payment  
**MovieTicketBookingSystem** - Central service managing movies, theaters, and bookings

---

## Architecture Hierarchy

```
MovieTicketBookingSystem (Singleton)
├── Movies (map[string]*Movie)
├── Theaters (map[string]*Theater)
│   └── Shows (map[string]*Show)
│       └── Seats (map[string]*Seat)
└── Bookings (map[string]*Booking)
```

**Key Relationships:**
- One Theater → Multiple Shows
- One Show → Multiple Seats (100-200 seats typically)
- One Booking → Multiple Seats (user's selected seats)

---

## Design Patterns

### 1. Singleton Pattern
**MovieTicketBookingSystem** - Single instance using `sync.Once` ensures centralized ticket booking platform

### 2. Aggregate Pattern
**Theater aggregates Shows** - Theater owns and manages its show schedule

### 3. Composite Pattern
**Show contains Seats** - Show is composed of individual seat objects

---

## SOLID Principles

### Single Responsibility Principle (SRP)
Each class has one job:
- `User` - user information
- `Movie` - movie details
- `Theater` - manages shows
- `Show` - screening with seats
- `Seat` - individual seat with status
- `Booking` - reservation details
- `MovieTicketBookingSystem` - orchestrates all operations

### Open/Closed Principle (OCP)
Easy to extend with new seat types (Recliner, VIP) or booking statuses without modifying existing code

---

## Concurrency & Thread Safety

### Critical Race Condition: Double Booking Prevention

**Problem Scenario:**
```
User 1 and User 2 both try to book seat "5-7" simultaneously
Without mutex → Both see "Available" → Both book same seat ❌
```

**Solution: Two-Level Mutex Protection**

### 1. System-Level Mutex (MovieTicketBookingSystem.mu)
```
Protects:
- Movies map
- Theaters map
- Bookings map
- Entire booking transaction (check + book seats atomically)
```

**Why needed:**
- Go maps are NOT thread-safe
- Booking must be atomic: check availability → mark booked → create booking
- Prevents race condition where multiple users book same seat

**Example:**
```
User 1: Lock → Check seats → Book → Unlock ✓
User 2: [Waits] → Lock → Check seats → Error (already booked) ✗
```

### 2. Seat-Level Mutex (Seat.mu)
```
Protects:
- Seat status (Available ↔ Booked)
```

**Why needed:**
- Multiple goroutines reading/writing seat status
- Ensures atomic status checks and updates

### 3. Theater-Level Mutex (Theater.mu)
```
Protects:
- Shows map
```

**Why needed:**
- Theater adds/removes shows dynamically
- Concurrent access to theater's show schedule

---

## Data Structure Decisions

### Maps vs Slices

**Maps Used For:**
- `Movies` - Fast lookup by movie ID
- `Theaters` - Fast lookup by theater ID
- `Shows` - Fast lookup by show ID
- `Seats` - **Critical:** Fast lookup by seat ID ("5-7")
- `Bookings` - Fast lookup by booking ID

**Slices Used For:**
- `Booking.Seats` - Just a list of selected seats (no lookup needed)

**Why Show.Seats is `map[string]*Seat`:**
```
User selects: "5-7", "5-8", "5-9"
System needs: show.Seats["5-7"] → O(1) lookup
With slice: Must loop through 100+ seats → O(n) for each!
```

### Pointers vs Values

**Why `map[string]*Seat` not `map[string]Seat`:**
1. **Mutability** - Seat status changes (Available → Booked)
2. **Shared references** - Booking and Show reference same seat object
3. **Memory** - Avoid duplicating seat objects
4. **Mutex** - sync.RWMutex only works with pointers

---

## Key Features

**Movie Catalog** - Browse available movies  
**Theater Management** - Multiple theaters with different locations  
**Show Scheduling** - Time-based movie screenings  
**Seat Selection** - Visual seat layout with premium/normal pricing  
**Concurrent Booking** - Thread-safe ticket reservation  
**Booking Lifecycle** - Pending → Confirmed → Cancelled states  
**Double Booking Prevention** - Mutex ensures seat booked only once  
**Atomic ID Generation** - Thread-safe booking ID using `atomic.AddInt64`

---

## Booking Flow

```
User → Browse Movies → Select Theater → Choose Show → 
Select Seats → Book (with mutex lock) → Confirm Payment → 
Get Booking ID
```

---

## Seat Pricing

**Premium Seats** (First 2 rows) - ₹150  
**Normal Seats** (Row 3 onwards) - ₹100

Seat ID Format: `"row-column"` (e.g., "5-7" = Row 5, Column 7)

---

## Concurrency Example

**Scenario: 2 users book seat "5-7" simultaneously**

```
Time 0ms:  User1 calls BookTickets  |  User2 calls BookTickets
Time 1ms:  User1 acquires lock ✓    |  User2 waits for lock...
Time 2ms:  User1 checks seat status  |  [Waiting...]
Time 3ms:  Status == Available ✓     |  [Waiting...]
Time 4ms:  User1 books seat          |  [Waiting...]
Time 5ms:  User1 releases lock       |  [Waiting...]
Time 6ms:  Booking successful ✓      |  User2 acquires lock ✓
Time 7ms:                            |  User2 checks seat status
Time 8ms:                            |  Status == Booked ✗
Time 9ms:                            |  Return error: "seat not available"
Time 10ms:                           |  User2 releases lock

Result: Only User1 gets the seat! ✓
```

---

## Error Handling

**Validation Checks:**
- Seat existence verification
- Seat availability check before booking
- Booking status validation (can't cancel confirmed bookings)
- Prevents double cancellation

---

## Extensibility Points

**Dynamic Pricing** - Add time-based or demand-based pricing  
**Seat Types** - Add Recliner, VIP, Wheelchair seats  
**Payment Integration** - Add payment gateway  
**Notifications** - Email/SMS booking confirmations  
**Loyalty Program** - Track user bookings for rewards  
**Multi-language Support** - Different movie languages  
**Food & Beverage** - Add combo offers with seats  
**Show Cancellation** - Handle theater-side cancellations  
**Refund System** - Automated refund processing

---

## Why This Design is Thread-Safe

1. **System-level lock** prevents concurrent booking conflicts
2. **Seat-level lock** protects individual seat status
3. **Theater-level lock** protects show schedule
4. **Atomic operations** for ID generation
5. **Pointer-based seats** ensure shared state consistency
6. **Map lookups** are O(1) even under concurrent load

The mutex-based design ensures **no double bookings** even with thousands of concurrent users! 🎯