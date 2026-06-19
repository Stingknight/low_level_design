package digitalwallet

import (
	"fmt"
	"sync"
	"time"
)

// User represents a wallet user
type User struct {
	ID       string
	Name     string
	Phone    string
	Email    string
	accounts []*Account
}

func NewUser(id, name, phone, email string) *User {
	return &User{
		ID:       id,
		Name:     name,
		Phone:    phone,
		Email:    email,
		accounts: make([]*Account, 0),
	}
}

func (u *User) AddAccount(account *Account) {
	u.accounts = append(u.accounts, account)
}

func (u *User) GetAccounts() []*Account {
	return append([]*Account{}, u.accounts...)
}

// Account represents a wallet account
type Account struct {
	ID             string
	User           *User
	balance        float64
	transactions   []*Transaction
	paymentMethods []PaymentMethod
}

func NewAccount(id string, user *User) *Account {
	return &Account{
		ID:             id,
		User:           user,
		balance:        0,
		transactions:   make([]*Transaction, 0),
		paymentMethods: make([]PaymentMethod, 0),
	}
}

func (a *Account) Deposit(amount float64) {
	a.balance += amount
}

func (a *Account) Withdraw(amount float64) error {
	if a.balance >= amount {
		a.balance -= amount
		return nil
	}
	return NewInsufficientFundsError("Insufficient balance")
}

func (a *Account) GetBalance() float64 {
	return a.balance
}

func (a *Account) AddTransaction(transaction *Transaction) {
	a.transactions = append(a.transactions, transaction)
}

func (a *Account) GetTransactions() []*Transaction {
	return append([]*Transaction{}, a.transactions...)
}

// Payment method management in account
func (a *Account) AddPaymentMethod(method PaymentMethod) {
	a.paymentMethods = append(a.paymentMethods, method)
}

func (a *Account) GetPaymentMethods() []PaymentMethod {
	return append([]PaymentMethod{}, a.paymentMethods...)
}

func (a *Account) RemovePaymentMethod(methodID string) {
	for i, method := range a.paymentMethods {
		if method.GetID() == methodID {
			a.paymentMethods = append(a.paymentMethods[:i], a.paymentMethods[i+1:]...)
			break
		}
	}
}

// Transaction represents a money transfer
type Transaction struct {
	ID          string
	FromAccount *Account
	ToAccount   *Account
	Amount      float64
	Type        TransactionType
	Timestamp   time.Time
}

type TransactionType string

const (
	TransactionTypeTransfer TransactionType = "TRANSFER"
	TransactionTypeDeposit  TransactionType = "DEPOSIT"
	TransactionTypeWithdraw TransactionType = "WITHDRAW"
)

func NewTransaction(id string, fromAccount, toAccount *Account, amount float64, txnType TransactionType) *Transaction {
	return &Transaction{
		ID:          id,
		FromAccount: fromAccount,
		ToAccount:   toAccount,
		Amount:      amount,
		Type:        txnType,
		Timestamp:   time.Now(),
	}
}

// PaymentMethod interface for different payment sources
type PaymentMethod interface {
	ProcessPayment(amount float64) bool
	GetID() string
	GetUser() *User
}

// UPI represents UPI payment method
type UPI struct {
	ID    string
	User  *User
	UPIID string // user@bank
}

func NewUPI(id string, user *User, upiID string) *UPI {
	return &UPI{
		ID:    id,
		User:  user,
		UPIID: upiID,
	}
}

func (u *UPI) ProcessPayment(amount float64) bool {
	fmt.Printf("Processing UPI payment of ₹%.2f via %s\n", amount, u.UPIID)
	return true
}

func (u *UPI) GetID() string {
	return u.ID
}

func (u *UPI) GetUser() *User {
	return u.User
}

// BankAccount represents linked bank account
type BankAccount struct {
	ID            string
	User          *User
	AccountNumber string
	IFSCCode      string
	BankName      string
}

func NewBankAccount(id string, user *User, accountNumber, ifscCode, bankName string) *BankAccount {
	return &BankAccount{
		ID:            id,
		User:          user,
		AccountNumber: accountNumber,
		IFSCCode:      ifscCode,
		BankName:      bankName,
	}
}

func (b *BankAccount) ProcessPayment(amount float64) bool {
	fmt.Printf("Processing bank transfer of ₹%.2f from %s\n", amount, b.BankName)
	return true
}

func (b *BankAccount) GetID() string {
	return b.ID
}

func (b *BankAccount) GetUser() *User {
	return b.User
}

// DigitalWallet - main wallet service (Singleton)
type DigitalWallet struct {
	users         map[string]*User
	accounts      map[string]*Account
	transactionID int64
	mu            sync.RWMutex // ✅ Only mutex needed - protects maps
}

var (
	instance *DigitalWallet
	once     sync.Once
)

func GetDigitalWallet() *DigitalWallet {
	once.Do(func() {
		instance = &DigitalWallet{
			users:         make(map[string]*User),
			accounts:      make(map[string]*Account),
			transactionID: 0,
		}
	})
	return instance
}

func (dw *DigitalWallet) CreateUser(user *User) {
	dw.mu.Lock()
	defer dw.mu.Unlock()
	dw.users[user.ID] = user
}

func (dw *DigitalWallet) GetUser(userID string) *User {
	dw.mu.RLock()
	defer dw.mu.RUnlock()
	return dw.users[userID]
}

func (dw *DigitalWallet) CreateAccount(account *Account) {
	dw.mu.Lock()
	defer dw.mu.Unlock()
	dw.accounts[account.ID] = account
	account.User.AddAccount(account)
}

func (dw *DigitalWallet) GetAccount(accountID string) *Account {
	dw.mu.RLock()
	defer dw.mu.RUnlock()
	return dw.accounts[accountID]
}

func (dw *DigitalWallet) TransferMoney(fromAccount, toAccount *Account, amount float64) error {
	dw.mu.Lock()
	defer dw.mu.Unlock()

	// Withdraw from sender
	if err := fromAccount.Withdraw(amount); err != nil {
		return err
	}

	// Deposit to receiver
	toAccount.Deposit(amount)

	// Create transaction record
	dw.transactionID++
	transactionID := fmt.Sprintf("TXN%d", dw.transactionID)
	transaction := NewTransaction(transactionID, fromAccount, toAccount, amount, TransactionTypeTransfer)

	// Add to both accounts' history
	fromAccount.AddTransaction(transaction)
	toAccount.AddTransaction(transaction)

	return nil
}

func (dw *DigitalWallet) AddMoneyToWallet(account *Account, amount float64, paymentMethod PaymentMethod) error {
	dw.mu.Lock()
	defer dw.mu.Unlock()

	// Process payment through payment method
	if !paymentMethod.ProcessPayment(amount) {
		return fmt.Errorf("payment processing failed")
	}

	// Add money to wallet
	account.Deposit(amount)

	// Create transaction record
	dw.transactionID++
	transactionID := fmt.Sprintf("TXN%d", dw.transactionID)
	transaction := NewTransaction(transactionID, nil, account, amount, TransactionTypeDeposit)
	account.AddTransaction(transaction)

	return nil
}

// Custom error
type InsufficientFundsError struct {
	message string
}

func NewInsufficientFundsError(message string) *InsufficientFundsError {
	return &InsufficientFundsError{message: message}
}

func (e *InsufficientFundsError) Error() string {
	return e.message
}

// Demo function
func Run() {
	wallet := GetDigitalWallet()

	// Create users
	user1 := NewUser("U001", "Rahul Sharma", "9876543210", "rahul@example.com")
	user2 := NewUser("U002", "Priya Patel", "9123456789", "priya@example.com")
	wallet.CreateUser(user1)
	wallet.CreateUser(user2)

	// Create wallet accounts
	account1 := NewAccount("ACC001", user1)
	account2 := NewAccount("ACC002", user2)
	wallet.CreateAccount(account1)
	wallet.CreateAccount(account2)

	fmt.Println("=== Digital Wallet Demo ===\n")

	// Rahul adds payment methods to his account
	upi1 := NewUPI("UPI001", user1, "rahul@paytm")
	upi2 := NewUPI("UPI002", user1, "rahul@phonepe")
	bank1 := NewBankAccount("BANK001", user1, "1234567890", "SBIN0001234", "State Bank of India")

	account1.AddPaymentMethod(upi1)
	account1.AddPaymentMethod(upi2)
	account1.AddPaymentMethod(bank1)

	fmt.Printf("Rahul saved %d payment methods to account\n\n", len(account1.GetPaymentMethods()))

	// Add money using saved payment method
	savedMethods := account1.GetPaymentMethods()
	fmt.Println("Rahul adding ₹1000 using saved UPI method...")
	if err := wallet.AddMoneyToWallet(account1, 1000.00, savedMethods[0]); err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}
	fmt.Printf("✓ Balance: ₹%.2f\n\n", account1.GetBalance())

	// Add money using another saved method
	fmt.Println("Rahul adding ₹500 using saved Bank Account...")
	if err := wallet.AddMoneyToWallet(account1, 500.00, savedMethods[2]); err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}
	fmt.Printf("✓ Balance: ₹%.2f\n\n", account1.GetBalance())

	// Priya adds payment method
	upi3 := NewUPI("UPI003", user2, "priya@phonepe")
	account2.AddPaymentMethod(upi3)

	fmt.Println("Priya adding ₹800 to wallet via UPI...")
	if err := wallet.AddMoneyToWallet(account2, 800.00, upi3); err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}
	fmt.Printf("✓ Balance: ₹%.2f\n\n", account2.GetBalance())

	// Transfer money between users
	fmt.Println("Rahul transferring ₹300 to Priya...")
	if err := wallet.TransferMoney(account1, account2, 300.00); err != nil {
		fmt.Printf("Transfer failed: %v\n", err)
		return
	}
	fmt.Printf("✓ Rahul's balance: ₹%.2f\n", account1.GetBalance())
	fmt.Printf("✓ Priya's balance: ₹%.2f\n\n", account2.GetBalance())

	// Try insufficient funds
	fmt.Println("Rahul trying to transfer ₹2000 (insufficient funds)...")
	if err := wallet.TransferMoney(account1, account2, 2000.00); err != nil {
		fmt.Printf("✗ Transfer failed: %v\n\n", err)
	}

	// Display saved payment methods
	fmt.Println("=== Rahul's Saved Payment Methods ===")
	for i, method := range account1.GetPaymentMethods() {
		switch m := method.(type) {
		case *UPI:
			fmt.Printf("%d. UPI: %s\n", i+1, m.UPIID)
		case *BankAccount:
			fmt.Printf("%d. Bank: %s (%s)\n", i+1, m.BankName, m.AccountNumber)
		}
	}
	fmt.Println()

	// Remove a payment method
	fmt.Println("Rahul removing UPI payment method...")
	account1.RemovePaymentMethod("UPI001")
	fmt.Printf("Remaining payment methods: %d\n\n", len(account1.GetPaymentMethods()))

	// Print transaction history
	fmt.Println("=== Rahul's Transaction History ===")
	for _, txn := range account1.GetTransactions() {
		if txn.Type == TransactionTypeTransfer {
			if txn.FromAccount == account1 {
				fmt.Printf("- Sent ₹%.2f to %s [%s]\n", txn.Amount, txn.ToAccount.User.Name, txn.Timestamp.Format("15:04:05"))
			} else {
				fmt.Printf("+ Received ₹%.2f from %s [%s]\n", txn.Amount, txn.FromAccount.User.Name, txn.Timestamp.Format("15:04:05"))
			}
		} else if txn.Type == TransactionTypeDeposit {
			fmt.Printf("+ Added ₹%.2f to wallet [%s]\n", txn.Amount, txn.Timestamp.Format("15:04:05"))
		}
	}

	fmt.Println("\n===  Transaction History ===")
	for _, txn := range account2.GetTransactions() {
		if txn.Type == TransactionTypeTransfer {
			if txn.FromAccount == account2 {
				fmt.Printf("- Sent ₹%.2f to %s [%s]\n", txn.Amount, txn.ToAccount.User.Name, txn.Timestamp.Format("15:04:05"))
			} else {
				fmt.Printf("+ Received ₹%.2f from %s [%s]\n", txn.Amount, txn.FromAccount.User.Name, txn.Timestamp.Format("15:04:05"))
			}
		} else if txn.Type == TransactionTypeDeposit {
			fmt.Printf("+ Added ₹%.2f to wallet [%s]\n", txn.Amount, txn.Timestamp.Format("15:04:05"))
		}
	}
}