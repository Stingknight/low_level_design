# Parking Lot — LLD Interview Explanation Guide

---

## Problem Statement

Design an extensible parking lot system that supports multiple levels, multiple vehicle types, and dynamic parking spot allocation.

---

## The Mental Model: Think Out Loud, Not Just Present

> Interviewers don't just want to hear **what** you designed — they want to see **how** you think.
> The best candidates narrate their reasoning, not just their conclusions.

Structure your walkthrough in these phases:

---

## Phase 1 — Clarify Requirements First *(2–3 minutes)*

Before drawing anything, ask clarifying questions. This signals seniority. Good ones for this problem:

- "Are we designing just the backend logic, or also an entry/exit ticketing system?"
- "Should pricing/billing be in scope?"
- "Do we need real-time availability display, or just park/unpark operations?"
- "Is this a single building or a chain of parking lots?"

Then explicitly say:

> *"I'll scope this to: multi-level lot, multiple vehicle types, spot allocation, and a singleton manager. I'll note extension points as I go."*

This shows you can scope ambiguity rather than just diving in.

---

## Phase 2 — Start With the Core Entity, Not the Top-Level Manager

Most candidates start with `ParkingLot`. Don't. Start with what actually *does the work* — the `ParkingSpot`. This shows bottom-up thinking.

**Say something like:**

> "The atomic unit of this system is a `ParkingSpot`. It knows its own type, whether it's occupied, and what vehicle it holds. Critically, it owns its own park/unpark logic — not a central manager. This is **Single Responsibility**."

Then build upward:

```
ParkingSpot → Level → ParkingLot
```

---

## Phase 3 — Explain Each Class With Its *Responsibility*, Not Just Its Fields

Don't just list fields. Frame each class around what **decision** it owns.

---

### `Vehicle` (Interface)

> "I made `Vehicle` an interface, not an abstract class, because vehicles don't share behavior — they only share identity. Any class that can tell me its license plate and type is a valid vehicle. This keeps the design **open to extension** — a `Bus` or `Van` can be added without touching existing code."

```
<<interface>> Vehicle
+ GetLicense() string
+ GetVehicleType() enum
```

---

### `BaseVehicle`

> "This is a convenience class that implements the common fields so concrete types like `Car` or `Truck` don't duplicate code. But the contract is still the interface — internal code always references `Vehicle`, never `BaseVehicle` directly."

```
BaseVehicle
+ license: string
+ vehicleType: enum
implements Vehicle
```

---

### `ParkingSpot`

> "Each spot knows its type (compact, large, motorcycle) and whether it's available. The `parkVehicle` method should validate that the vehicle type matches the spot type — this is a **guard, not an assumption**. This means the spot is self-governing."

```
ParkingSpot
+ spotNumber: int
+ vehicleType: enum
+ vehicle: Vehicle

+ IsAvailable() bool
+ parkVehicle(Vehicle)
+ UnparkVehicle(Vehicle)
+ GetSpotNumber() int
+ GetVehicleType() enum
+ GetParkedVehicle() Vehicle
```

---

### `Level`

> "A Level aggregates spots and implements a simple allocation strategy: iterate spots, find the first available matching type. The key design decision here is — *who is responsible for finding a spot?* I put it in `Level`, not `ParkingLot`, because `Level` has direct access to its spots. `ParkingLot` shouldn't know about spot internals."

```
Level
+ floor: int
+ ParkingSpots: []*ParkingSpot

+ IsAvailable() bool
+ parkVehicle(Vehicle)
+ UnparkVehicle(Vehicle)
```

---

### `ParkingLot` (Singleton)

> "`ParkingLot` is the entry point and is a **Singleton** because there's exactly one physical lot. It delegates entirely to Levels — it doesn't manage spots directly. This is **Composition over Inheritance** and keeps `ParkingLot` thin."

```
ParkingLot
+ levels: []*Levels

+ IsAvailable() bool
+ parkVehicle(Vehicle)
+ UnparkVehicle(Vehicle)
```

---

## Phase 4 — Walk Through the Two Core Flows

Always narrate the **happy path** + one **failure case**.

### Parking a Vehicle

```
ParkingLot.parkVehicle(vehicle)
    └── for each Level:
            └── for each ParkingSpot:
                    └── if spot.IsAvailable() && spot.type == vehicle.type
                            → spot.parkVehicle(vehicle)
                            → return true
    └── no spot found → throw ParkingFullException
```

> "I'd prefer an exception here because it's an **exceptional state**, not a normal return."

---

### Unparking a Vehicle

> "The tricky part is: how do you find *which spot* holds a given vehicle? You either scan all spots by license plate, or you maintain a `Map<String, ParkingSpot>` in `ParkingLot` for O(1) lookup. In an interview I'd mention both and say I'd add the map as an **optimization**."

```
// Option A — Linear scan (simple)
for each level → for each spot → if spot.vehicle.license == targetLicense

// Option B — HashMap (optimized)
Map<String, ParkingSpot> vehicleMap  →  O(1) lookup
```

---

## Phase 5 — Proactively Mention Extension Points

This is what separates good candidates from great ones. Without being asked, say:

| Extension | Pattern | What you'd say |
|---|---|---|
| Pricing (hourly, flat, weekend) | Strategy Pattern | "Inject a `PricingStrategy` interface — swap rates without changing core classes." |
| Spot allocation (first-fit vs best-fit) | Strategy Pattern | "Inject an `AllocationStrategy` into `Level` for pluggable logic." |
| Entry/Exit tickets | New `Ticket` class | "Add timestamp on park, close on unpark. Enables billing." |
| Concurrency | Lock per Level | "Lock at Level granularity, not globally — allows parallel parking on different floors." |

---

## Phase 6 — The Trade-Off Most Candidates Miss

**Why `Vehicle` is an interface and not just an enum:**

> "I could have modeled `VehicleType` as just an enum and skipped the Vehicle hierarchy entirely. That would be simpler. But then `ParkingSpot` compatibility logic becomes a big switch statement that **breaks Open/Closed** every time a new type is added. With the interface, adding a `Bus` type means writing one new class — nothing else changes."

---

## Design Principles Applied

| Principle | Where Applied |
|---|---|
| **Single Responsibility** | `ParkingSpot` owns park/unpark; `Level` owns allocation |
| **Open/Closed** | New vehicle types extend `Vehicle` without modifying existing code |
| **Interface Segregation** | `Vehicle` exposes only what callers need |
| **Composition over Inheritance** | `ParkingLot` holds `Level[]`; `Level` holds `ParkingSpot[]` |
| **Singleton** |    `ParkingLot` instance manages the whole system |

---


## The One Sentence to Open With

> *"Before I jump into classes, let me make sure I understand the scope — because a parking lot can be anywhere from a 20-line script to a full ticketing and billing platform, and I want to make sure I'm solving the right problem."*

That single sentence signals **confidence**, **experience**, and **communication skills** all at once. Everything else flows from there.

---

*Good luck with your LLD interviews!*
