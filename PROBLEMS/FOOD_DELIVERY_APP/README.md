# Food Delivery System - Design Overview

## System Components

**Customer** - User placing orders  
**Restaurant** - Has menu items available for ordering  
**MenuItem** - Individual food items with price and availability  
**Order** - Customer's order with items and status tracking  
**DeliveryAgent** - Delivers orders to customers  
**FoodDeliveryService** - Central service managing all operations  
**OrderStatus** - Enum for order lifecycle (Pending → Confirmed → Preparing → Out for Delivery → Delivered)

---

## Design Patterns

### 1. Singleton Pattern
**FoodDeliveryService** - Single instance using `sync.Once` ensures centralized order management

### 2. State Pattern
**OrderStatus** - Order transitions through different states (Pending, Confirmed, Preparing, etc.)

### 3. Service Layer Pattern
**FoodDeliveryService** - Encapsulates business logic for ordering, notifications, and agent assignment

---

## SOLID Principles

### Single Responsibility Principle (SRP)
Each class has one job:
- `Customer` - customer information
- `Restaurant` - restaurant and menu management
- `Order` - order details and items
- `DeliveryAgent` - agent availability and assignment
- `FoodDeliveryService` - orchestrates all operations

### Open/Closed Principle (OCP)
Easy to extend order statuses without modifying existing code

---

## Concurrency Design

### Thread Safety with RWMutex

**FoodDeliveryService.mu** - Protects maps (customers, restaurants, orders, agents)
- Go maps are NOT thread-safe
- Prevents concurrent read/write crashes

**DeliveryAgent.mu** - Protects availability flag
- Prevents double-assignment race condition
- Multiple orders cannot assign same agent simultaneously

### Why RWMutex?
- **Read operations** (RLock) - Multiple concurrent reads allowed
- **Write operations** (Lock) - Exclusive access required
- Better performance for read-heavy workloads

---

## Key Features

**Customer & Restaurant Registration** - Register users and restaurants  
**Menu Management** - Add/remove menu items, check availability  
**Order Placement** - Create orders with multiple items  
**Order Status Tracking** - Update and track order lifecycle  
**Order Cancellation** - Cancel orders in pending state  
**Automatic Agent Assignment** - Assigns available agent when order confirmed  
**Notifications** - Notify customers, restaurants, and agents (placeholder implementation)

---

## Order Flow

```
Customer → Browse Restaurant → Select Items → Place Order → Restaurant Confirms → 
Agent Assigned → Order Prepared → Out for Delivery → Delivered
```

---

## Concurrency Pattern

**Producer-Consumer** - Service produces orders, agents consume (deliver) them  
**Mutex Guards** - Protects shared state from race conditions  
**Goroutine-Safe** - Designed for concurrent customer/restaurant operations

---

## Extensibility Points

**Payment Integration** - Add payment processing before order confirmation  
**Real Notifications** - Implement email/SMS/push notifications  
**Rating System** - Add customer ratings for restaurants and agents  
**Location-Based Matching** - Assign nearest available agent  
**Order Tracking** - Real-time GPS tracking for delivery  
**Advanced Status** - Add more granular statuses (Picked Up, Near Destination, etc.)