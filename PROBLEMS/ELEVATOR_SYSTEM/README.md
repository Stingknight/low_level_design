# Elevator System - Design Overview

## System Components

**Elevator** - Individual elevator with queue-based request processing  
**ElevatorController** - Manages multiple elevators and dispatches requests  
**Request** - Represents floor request (source → destination)  
**Direction** - Enum for UP/DOWN movement

---

## Design Patterns

### 1. Producer-Consumer Pattern
Controller (producer) sends requests → Elevators (consumers) process them via channels

### 2. Goroutines + Channels
Each elevator runs in its own goroutine, communicating through buffered channels

### 3. Singleton Service
ElevatorController acts as central dispatch system

---

## Concurrency Mechanisms

**Channels** - Thread-safe queue for requests (`chan *Request`)  
**RWMutex** - Protects `currentFloor` from race conditions  
**Graceful Shutdown** - `stopChan` for clean termination

---

## Key Features

**Optimal Elevator Selection** - Picks closest elevator based on distance  
**Buffered Request Queue** - Each elevator handles up to capacity requests  
**Thread-Safe State** - Multiple goroutines safely read/write elevator state  
**Simulated Movement** - 1 second per floor with visual output

---

## Request Flow

```
User Request → Controller → Find Closest Elevator → Add to Queue → Process Request → Move Elevator
```

---

## Known Limitations

**No Pickup Logic** - Elevator goes directly to destination, ignoring source floor  
**Sequential Processing** - One request at a time, no batching  
**No Direction Optimization** - Doesn't optimize for elevator's current direction  
**Simple Distance Algorithm** - Only considers current floor, not direction/load