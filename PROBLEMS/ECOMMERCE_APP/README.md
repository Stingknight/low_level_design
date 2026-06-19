# E-commerce Shopping System - Design Overview

## System Components

**User** - Customer with order history  
**Product** - Items available for purchase with inventory  
**ShoppingCart** - Temporary storage for items before checkout  
**Order** - Placed order with items, status, and payment  
**Payment** - Payment processing interface  
**ShoppingService** - Central service managing all operations

---

## Design Patterns

### 1. Singleton Pattern
**ShoppingService** - Single instance manages products, users, and orders globally

### 2. Strategy Pattern
**Payment Interface** - Different payment methods (CreditCard, PayPal, etc.) are interchangeable

### 2. State Pattern
**OrderStatus** - Order transitions through different states (Pending, Confirmed, Preparing, etc.)

### 3. Repository Pattern
**ShoppingService** - Acts as central repository for products, users, and orders

---

## SOLID Principles

### Single Responsibility Principle (SRP)
Each class has one job:
- `User` - user data and order history
- `ShoppingCart` - cart operations (add/remove/clear)
- `Product` - product information and inventory
- `Order` - order details and status
- `ShoppingService` - orchestrates business operations

### Open/Closed Principle (OCP)
Payment interface allows adding new payment methods without modifying existing code

### Dependency Inversion Principle (DIP)
Order depends on Payment abstraction, not concrete payment implementations

---

## Key Features

**Product Management** - Add products with inventory tracking  
**User Registration** - Register users and maintain order history  
**Shopping Cart** - Add/remove items, calculate totals  
**Search Functionality** - Search products by name/keyword  
**Order Processing** - Place orders with inventory validation  
**Multiple Payment Methods** - Extensible payment system  
**Order History** - Track user's past orders

---

## Data Flow

```
User → Add to Cart → Search/Browse Products → Checkout → Select Payment → Place Order → Update Inventory
```

---

## Extensibility Points

**Payment Methods** - Implement Payment interface for new payment types  
**Order Status** - Add new statuses (Shipped, Delivered, Cancelled)  
**Product Categories** - Add category-based filtering  
**Discounts/Coupons** - Add pricing strategies  
**Notifications** - Add observer pattern for order updates