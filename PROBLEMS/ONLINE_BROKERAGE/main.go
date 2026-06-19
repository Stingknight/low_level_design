package practise

import (
	"fmt"
	"sync"
	"sync/atomic"
)

// Account - REMOVED mutex (sequential processing protects it)
type Account struct {
	AccountID string
	User      *User
	balance   float64
	Portfolio *Portfolio
}

func NewAccount(accountID string, user *User, initialBalance float64) *Account {
	account := &Account{
		AccountID: accountID,
		User:      user,
		balance:   initialBalance,
	}
	account.Portfolio = NewPortfolio()
	return account
}

func (a *Account) Deposit(amount float64) {
	a.balance += amount
}

func (a *Account) Withdraw(amount float64) error {
	if a.balance < amount {
		return NewInsufficientFundsError("insufficient funds in account")
	}
	a.balance -= amount
	return nil
}

func (a *Account) GetBalance() float64 {
	return a.balance
}

// BuyOrder
type BuyOrder struct {
	BaseOrder
}

func NewBuyOrder(orderID string, account *Account, stock *Stock, quantity int, price float64) *BuyOrder {
	return &BuyOrder{
		BaseOrder: BaseOrder{
			OrderID:  orderID,
			Account:  account,
			Stock:    stock,
			Quantity: quantity,
			Price:    price,
			Status:   OrderStatusPending,
		},
	}
}

func (o *BuyOrder) Execute() error {
	totalCost := float64(o.Quantity) * o.Price

	if err := o.Account.Withdraw(totalCost); err != nil {
		o.Status = OrderStatusRejected
		return err
	}

	o.Account.Portfolio.AddStock(o.Stock, o.Quantity)
	o.Status = OrderStatusExecuted
	return nil
}

// Custom errors
type InsufficientFundsError struct {
	message string
}

func NewInsufficientFundsError(message string) *InsufficientFundsError {
	return &InsufficientFundsError{message: message}
}

func (e *InsufficientFundsError) Error() string {
	return e.message
}

type InsufficientStockError struct {
	message string
}

func NewInsufficientStockError(message string) *InsufficientStockError {
	return &InsufficientStockError{message: message}
}

func (e *InsufficientStockError) Error() string {
	return e.message
}

// Order interface
type Order interface {
	Execute() error
	GetStatus() OrderStatus
	SetStatus(status OrderStatus)
}

type BaseOrder struct {
	OrderID  string
	Account  *Account
	Stock    *Stock
	Quantity int
	Price    float64
	Status   OrderStatus
}

func (o *BaseOrder) GetStatus() OrderStatus {
	return o.Status
}

func (o *BaseOrder) SetStatus(status OrderStatus) {
	o.Status = status
}

// Portfolio - REMOVED mutex AND account reference
type Portfolio struct {
	holdings map[string]int
}

func NewPortfolio() *Portfolio {
	return &Portfolio{
		holdings: make(map[string]int),
	}
}

func (p *Portfolio) AddStock(stock *Stock, quantity int) {
	p.holdings[stock.Symbol] += quantity
}

func (p *Portfolio) RemoveStock(stock *Stock, quantity int) error {
	currentQuantity, exists := p.holdings[stock.Symbol]
	if !exists {
		return NewInsufficientStockError("stock not found in portfolio")
	}

	if currentQuantity < quantity {
		return NewInsufficientStockError("insufficient stock quantity in portfolio")
	}

	p.holdings[stock.Symbol] -= quantity
	if p.holdings[stock.Symbol] == 0 {
		delete(p.holdings, stock.Symbol)
	}
	return nil
}

func (p *Portfolio) GetHoldings() map[string]int {
	holdings := make(map[string]int)
	for symbol, quantity := range p.holdings {
		holdings[symbol] = quantity
	}
	return holdings
}

// SellOrder
type SellOrder struct {
	BaseOrder
}

func NewSellOrder(orderID string, account *Account, stock *Stock, quantity int, price float64) *SellOrder {
	return &SellOrder{
		BaseOrder: BaseOrder{
			OrderID:  orderID,
			Account:  account,
			Stock:    stock,
			Quantity: quantity,
			Price:    price,
			Status:   OrderStatusPending,
		},
	}
}

func (o *SellOrder) Execute() error {
	if err := o.Account.Portfolio.RemoveStock(o.Stock, o.Quantity); err != nil {
		o.Status = OrderStatusRejected
		return err
	}

	totalProceeds := float64(o.Quantity) * o.Price
	o.Account.Deposit(totalProceeds)
	o.Status = OrderStatusExecuted
	return nil
}

// Stock - REMOVED mutex (no concurrent updates in this design)
type Stock struct {
	Symbol string
	Name   string
	price  float64
}

func NewStock(symbol, name string, price float64) *Stock {
	return &Stock{
		Symbol: symbol,
		Name:   name,
		price:  price,
	}
}

func (s *Stock) UpdatePrice(newPrice float64) {
	s.price = newPrice
}

func (s *Stock) GetPrice() float64 {
	return s.price
}

// StockBroker - ONLY this needs mutex (protects maps)
type StockBroker struct {
	accounts       map[string]*Account
	stocks         map[string]*Stock
	orderQueue     chan Order
	accountIDCount int64
	mu             sync.RWMutex // ✅ ONLY mutex needed
}

var (
	instance *StockBroker
	once     sync.Once
)

func GetStockBroker() *StockBroker {
	once.Do(func() {
		instance = &StockBroker{
			accounts:   make(map[string]*Account),
			stocks:     make(map[string]*Stock),
			orderQueue: make(chan Order, 100),
		}
		go instance.processOrders()
	})
	return instance
}

func (sb *StockBroker) CreateAccount(user *User, initialBalance float64) {
	sb.mu.Lock()
	defer sb.mu.Unlock()

	accountID := sb.generateAccountID()
	account := NewAccount(accountID, user, initialBalance)
	sb.accounts[accountID] = account
}

func (sb *StockBroker) GetAccount(accountID string) *Account {
	sb.mu.RLock()
	defer sb.mu.RUnlock()
	return sb.accounts[accountID]
}

func (sb *StockBroker) AddStock(stock *Stock) {
	sb.mu.Lock()
	defer sb.mu.Unlock()
	sb.stocks[stock.Symbol] = stock
}

func (sb *StockBroker) GetStock(symbol string) *Stock {
	sb.mu.RLock()
	defer sb.mu.RUnlock()
	return sb.stocks[symbol]
}

func (sb *StockBroker) PlaceOrder(order Order) {
	sb.orderQueue <- order
}

// Orders processed sequentially - this provides synchronization
func (sb *StockBroker) processOrders() {
	for order := range sb.orderQueue {
		if err := order.Execute(); err != nil {
			fmt.Printf("Order failed: %v\n", err)
		}
	}
}

func (sb *StockBroker) generateAccountID() string {
	id := atomic.AddInt64(&sb.accountIDCount, 1)
	return fmt.Sprintf("A%03d", id)
}

// OrderStatus enum
type OrderStatus int

const (
	OrderStatusPending OrderStatus = iota
	OrderStatusExecuted
	OrderStatusRejected
)

// User
type User struct {
	UserID string
	Name   string
	Email  string
}

func NewUser(userID, name, email string) *User {
	return &User{
		UserID: userID,
		Name:   name,
		Email:  email,
	}
}

func Run() {
	broker := GetStockBroker()

	// Create user and account
	user := NewUser("U001", "John Doe", "john@example.com")
	broker.CreateAccount(user, 10000.0)
	account := broker.GetAccount("A001")

	// Add stocks
	apple := NewStock("AAPL", "Apple Inc.", 150.0)
	google := NewStock("GOOGL", "Alphabet Inc.", 2000.0)
	broker.AddStock(apple)
	broker.AddStock(google)

	// Place buy orders
	buyOrder1 := NewBuyOrder("O001", account, apple, 10, 150.0)
	buyOrder2 := NewBuyOrder("O002", account, google, 5, 2000.0)

	broker.PlaceOrder(buyOrder1)
	broker.PlaceOrder(buyOrder2)

	fmt.Println("Processing buy orders...")

	// Place sell order
	sellOrder := NewSellOrder("O003", account, apple, 5, 160.0)
	broker.PlaceOrder(sellOrder)

	fmt.Println("Processing sell order...")

	// Print account details
	fmt.Printf("Account Balance: $%.2f\n", account.GetBalance())
	fmt.Println("Portfolio Holdings:")
	for symbol, quantity := range account.Portfolio.GetHoldings() {
		fmt.Printf("%s: %d shares\n", symbol, quantity)
	}
}