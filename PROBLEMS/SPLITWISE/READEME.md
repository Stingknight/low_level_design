Classes, Interfaces and Enumerations

    The User class represents a user in the Splitwise system, with properties such as ID, name, email, and a map to store balances with other users.
    The Group class represents a group in Splitwise, containing a list of member users and a list of expenses.
    The Expense class represents an expense within a group, with properties such as ID, amount, description, the user who paid, and a list of splits.
    The Split class is an abstract class representing the split of an expense. It is extended by EqualSplit, PercentSplit, and ExactSplit classes to handle different split methods.
    The Transaction class represents a transaction between two users, with properties such as ID, sender, receiver, and amount.
    The SplitwiseService class is the main class that manages the Splitwise system. It follows the Singleton pattern to ensure only one instance of the service exists.
    The SplitwiseService class provides methods for adding users, groups, and expenses, splitting expenses, updating balances, settling balances, and creating transactions.
    Multi-threading is achieved using concurrent data structures such as ConcurrentHashMap and CopyOnWriteArrayList to handle concurrent access to shared resources.
    The SplitwiseDemo class demonstrates the usage of the Splitwise system by creating users, a group, adding an expense, settling balances, and printing user balances.


# Splitwise - Design Patterns & Principles

## Design Patterns

### 1. Singleton Pattern
**SplitwiseService** - Single instance using `sync.Once` for thread-safe initialization. Ensures centralized state management.

### 2. Strategy Pattern  
**Split Interface** with `EqualSplit` and `PercentSplit` implementations. Makes split algorithms interchangeable and extensible.

### 3. Service Layer Pattern
**SplitwiseService** encapsulates business logic - expense processing, balance tracking, and settlements.

---

## SOLID Principles

### Single Responsibility Principle (SRP)
Each class has one job:
- `User` - user data and balances
- `Expense` - expense details
- `Group` - group management  
- `Split` - individual share calculation
- `SplitwiseService` - business operations

### Open/Closed Principle (OCP)
`Split` interface allows adding new split types (ExactSplit, RatioSplit) without modifying existing code.

### Liskov Substitution Principle (LSP)
Any `Split` implementation is interchangeable - `EqualSplit` and `PercentSplit` work seamlessly.

### Interface Segregation Principle (ISP)
Minimal `Split` interface with only 3 methods: `GetAmount()`, `SetAmount()`, `GetUser()`.

### Dependency Inversion Principle (DIP)
High-level code depends on `Split` abstraction, not concrete implementations.

---

## Key Design Principles

- **Encapsulation** - Internal data hidden, controlled access
- **Separation of Concerns** - Data structures separate from business logic
- **DRY** - Reusable methods like `updateBalance()`
- **Program to Interfaces** - `Expense.Splits` uses interface slice

---

## Architecture

```
Presentation Layer (main)
    ↓
Service Layer (SplitwiseService)  
    ↓
Domain Layer (User, Expense, Group, Split)
```

---

## Extensibility Points

**New Split Types**: Implement `Split` interface for ExactSplit, RatioSplit, ShareSplit

**Settlement Algorithm**: Replace simple pairwise with debt simplification

**Observers**: Add notifications for expense/balance updates

**Validation**: Add percentage validation, amount constraints

**Persistence**: Add repository pattern for database storage