# Stock Broker System - Design Overview

## System Components

**User** - Trader with basic information  
**Account** - Trading account with cash balance and portfolio  
**Portfolio** - Collection of stocks owned by an account  
**Stock** - Company shares with symbol, name, and price  
**Order** - Buy/sell request (interface)  
**BuyOrder** - Purchase stocks using cash  
**SellOrder** - Sell stocks to get cash  
**StockBroker** - Central service managing all trading operations

---

## Design Patterns

### 1. Singleton Pattern
**StockBroker** - Single instance using `sync.Once` ensures centralized trading platform

### 2. Strategy Pattern
**Order Interface** - BuyOrder and SellOrder implement different execution strategies

### 3. Command Pattern
**Order as Command** - Orders are commands queued for sequential execution

### 4. Producer-Consumer Pattern
**Order Queue** - Users produce orders, background goroutine consumes and executes them

---

## SOLID Principles

### Single Responsibility Principle (SRP)
Each class has one job:
- `User` - user information
- `Account` - manages balance
- `Portfolio` - tracks stock holdings
- `Stock` - stock information and pricing
- `Order` - order execution logic
- `StockBroker` - orchestrates all operations

### Open/Closed Principle (OCP)
Order interface allows adding new order types (LimitOrder, StopLossOrder) without modifying existing code

### Liskov Substitution Principle (LSP)
BuyOrder and SellOrder are interchangeable through Order interface

### Dependency Inversion Principle (DIP)
StockBroker depends on Order abstraction, not concrete order types

---

## Concurrency Design

### Thread Safety

**StockBroker.mu (RWMutex)** - Protects accounts and stocks maps
- Go maps are NOT thread-safe
- Required for concurrent map access

**Why Other Components Don't Need Mutexes:**
- Orders processed **sequentially** through channel queue
- One order executes at a time (no concurrent access to Account/Portfolio)
- Channel itself provides synchronization

### Sequential Processing Pattern
```
User 1 → PlaceOrder → Queue
User 2 → PlaceOrder → Queue  
User 3 → PlaceOrder → Queue
                ↓
        processOrders() goroutine
                ↓
        Execute one at a time
```

---

## Key Features

**Account Management** - Create accounts with initial balance  
**Stock Trading** - Buy and sell stocks  
**Portfolio Tracking** - Track owned stocks per account  
**Order Validation** - Check sufficient funds for buy, sufficient stocks for sell  
**Asynchronous Processing** - Orders queued and processed in background  
**Atomic ID Generation** - Thread-safe account ID creation using `atomic.AddInt64`

---

## Trading Flow

```
User Creates Account → Deposit Money → Browse Stocks → Place Buy Order → 
Execute (Withdraw Cash + Add Stocks) → Place Sell Order → Execute (Remove Stocks + Deposit Cash)
```

---

## Error Handling

**Custom Error Types:**
- `InsufficientFundsError` - Not enough cash to buy
- `InsufficientStockError` - Not enough stocks to sell

Provides specific error handling for different failure scenarios

---

## Order Lifecycle

**Pending** → Order placed in queue  
**Executed** → Order successfully processed  
**Rejected** → Order failed (insufficient funds/stocks)

---

## Extensibility Points

**New Order Types** - Implement Order interface for LimitOrder, MarketOrder, StopLoss  
**Real-time Pricing** - Add background goroutine for live price updates  
**Transaction History** - Track all executed orders  
**Multi-account Management** - Link multiple accounts to one user  
**Commission System** - Add broker fees on trades  
**Notifications** - Alert users on order execution/rejection