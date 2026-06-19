package main

import (
	"errors"
	"fmt"
	"strings"
)

type CreditCardPayment struct{}

func (c *CreditCardPayment) ProcessPayment(amount float64) bool {
	return true
}

type OnlineShoppingService struct {
	Users    map[string]*User
	Products map[string]*Product
	Orders   map[string]*Order
}

var instance *OnlineShoppingService

func GetInstance() *OnlineShoppingService {
	if instance == nil {
		instance = &OnlineShoppingService{
			Users:    make(map[string]*User),
			Products: make(map[string]*Product),
			Orders:   make(map[string]*Order),
		}
	}
	return instance
}

func (s *OnlineShoppingService) RegisterUser(user *User) {
	s.Users[user.ID] = user
}

func (s *OnlineShoppingService) AddProduct(product *Product) {
	s.Products[product.ID] = product
}

func (s *OnlineShoppingService) SearchProducts(keyword string) []*Product {
	var results []*Product
	for _, product := range s.Products {
		if strings.Contains(strings.ToLower(product.Name), strings.ToLower(keyword)) {
			results = append(results, product)
		}
	}
	return results
}

func (s *OnlineShoppingService) PlaceOrder(user *User, cart *ShoppingCart, paymentMethod Payment) (*Order, error) {
	var orderItems []OrderItem
	for _, item := range cart.GetItems() {
		product := item.Product
		quantity := item.Quantity
		if product.IsAvailable(quantity) {
			product.UpdateQuantity(-quantity)
			orderItems = append(orderItems, item)
		}
	}

	if len(orderItems) == 0 {
		return nil, errors.New("no available products in the cart")
	}

	order := NewOrder(fmt.Sprintf("ORDER-%s", user.ID), user, orderItems)
	s.Orders[order.ID] = order
	user.AddOrder(*order)
	cart.Clear()

	if paymentMethod.ProcessPayment(order.TotalAmount) {
		order.SetStatus(Processing)
	} else {
		order.SetStatus(Cancelled)
		for _, item := range orderItems {
			item.Product.UpdateQuantity(item.Quantity)
		}
	}

	return order, nil
}

type Order struct {
	ID          string
	User        *User
	Items       []OrderItem
	TotalAmount float64
	Status      OrderStatus
}

func NewOrder(id string, user *User, items []OrderItem) *Order {
	order := &Order{
		ID:     id,
		User:   user,
		Items:  items,
		Status: Pending,
	}
	order.TotalAmount = order.calculateTotalAmount()
	return order
}

func (o *Order) calculateTotalAmount() float64 {
	total := 0.0
	for _, item := range o.Items {
		total += item.Product.Price * float64(item.Quantity)
	}
	return total
}

func (o *Order) SetStatus(status OrderStatus) {
	o.Status = status
}

type OrderItem struct {
	Product  *Product
	Quantity int
}

func NewOrderItem(product *Product, quantity int) OrderItem {
	return OrderItem{Product: product, Quantity: quantity}
}

type OrderStatus int

const (
	Pending OrderStatus = iota
	Processing
	Shipped
	Delivered
	Cancelled
)

type Payment interface {
	ProcessPayment(amount float64) bool
}

type Product struct {
	ID          string
	Name        string
	Description string
	Price       float64
	Quantity    int
}

func NewProduct(id, name, description string, price float64, quantity int) *Product {
	return &Product{
		ID:          id,
		Name:        name,
		Description: description,
		Price:       price,
		Quantity:    quantity,
	}
}

func (p *Product) UpdateQuantity(quantity int) {
	p.Quantity += quantity
}

func (p *Product) IsAvailable(quantity int) bool {
	return p.Quantity >= quantity
}

type ShoppingCart struct {
	items map[string]OrderItem
}

func NewShoppingCart() *ShoppingCart {
	return &ShoppingCart{items: make(map[string]OrderItem)}
}

func (c *ShoppingCart) AddItem(product *Product, quantity int) {
	item := c.items[product.ID]
	item.Quantity += quantity
	c.items[product.ID] = OrderItem{Product: product, Quantity: item.Quantity}
}

func (c *ShoppingCart) RemoveItem(productId string) {
	delete(c.items, productId)
}

func (c *ShoppingCart) GetItems() []OrderItem {
	items := []OrderItem{}
	for _, item := range c.items {
		items = append(items, item)
	}
	return items
}

func (c *ShoppingCart) Clear() {
	c.items = make(map[string]OrderItem)
}

type User struct {
	ID       string
	Name     string
	Email    string
	Password string
	Orders   []Order
}

func NewUser(id, name, email, password string) *User {
	return &User{
		ID:       id,
		Name:     name,
		Email:    email,
		Password: password,
		Orders:   []Order{},
	}
}

func (u *User) AddOrder(order Order) {
	u.Orders = append(u.Orders, order)
}

func Run() {
	shoppingService := GetInstance()

	user1 := NewUser("U001", "John Doe", "john@example.com", "password123")
	user2 := NewUser("U002", "Jane Smith", "jane@example.com", "password456")
	shoppingService.RegisterUser(user1)
	shoppingService.RegisterUser(user2)

	product1 := NewProduct("P001", "Smartphone", "High-end smartphone", 999.99, 10)
	product2 := NewProduct("P002", "Laptop", "Powerful gaming laptop", 1999.99, 5)
	shoppingService.AddProduct(product1)
	shoppingService.AddProduct(product2)

	cart1 := NewShoppingCart()
	cart1.AddItem(product1, 2)
	cart1.AddItem(product2, 1)
	payment1 := &CreditCardPayment{}
	order1, err := shoppingService.PlaceOrder(user1, cart1, payment1)
	if err == nil {
		fmt.Println("Order placed:", order1.ID)
	} else {
		fmt.Println("Failed to place order:", err)
	}

	searchResults := shoppingService.SearchProducts("laptop")
	fmt.Println("Search Results:")
	for _, product := range searchResults {
		fmt.Println(product.Name)
	}

	cart2 := NewShoppingCart()
	cart2.AddItem(searchResults[0], 1)
	payment2 := &CreditCardPayment{}
	order2, err := shoppingService.PlaceOrder(user2, cart2, payment2)
	if err == nil {
		fmt.Println("Order placed:", order2.ID)
	} else {
		fmt.Println("Failed to place order:", err)
	}

	fmt.Println("User 1 Order History:")
	for _, order := range user1.Orders {
		fmt.Printf("Order ID: %s, Total Amount: $%.2f, Status: %v\n", order.ID, order.TotalAmount, order.Status)
	}
}
