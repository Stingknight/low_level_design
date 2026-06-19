package main

import (
	"fmt"
	"sync"
	"time"
)

type Customer struct {
	ID    string
	Name  string
	Email string
	Phone string
}

func NewCustomer(id, name, email, phone string) *Customer {
	return &Customer{
		ID:    id,
		Name:  name,
		Email: email,
		Phone: phone,
	}
}

type DeliveryAgent struct {
	ID        string
	Name      string
	Phone     string
	available bool
	mu        sync.RWMutex
}

func NewDeliveryAgent(id, name, phone string) *DeliveryAgent {
	return &DeliveryAgent{
		ID:        id,
		Name:      name,
		Phone:     phone,
		available: true,
	}
}

func (d *DeliveryAgent) SetAvailable(available bool) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.available = available
}

func (d *DeliveryAgent) IsAvailable() bool {
	d.mu.RLock()
	defer d.mu.RUnlock()
	return d.available
}

type FoodDeliveryService struct {
	customers      map[string]*Customer
	restaurants    map[string]*Restaurant
	orders         map[string]*Order
	deliveryAgents map[string]*DeliveryAgent
	mu             sync.RWMutex
}

var (
	instance *FoodDeliveryService
	once     sync.Once
)

func GetFoodDeliveryService() *FoodDeliveryService {
	once.Do(func() {
		instance = &FoodDeliveryService{
			customers:      make(map[string]*Customer),
			restaurants:    make(map[string]*Restaurant),
			orders:         make(map[string]*Order),
			deliveryAgents: make(map[string]*DeliveryAgent),
		}
	})
	return instance
}

func (s *FoodDeliveryService) RegisterCustomer(customer *Customer) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.customers[customer.ID] = customer
}

func (s *FoodDeliveryService) RegisterRestaurant(restaurant *Restaurant) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.restaurants[restaurant.ID] = restaurant
}

func (s *FoodDeliveryService) RegisterDeliveryAgent(agent *DeliveryAgent) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.deliveryAgents[agent.ID] = agent
}

func (s *FoodDeliveryService) GetAvailableRestaurants() []*Restaurant {
	s.mu.RLock()
	defer s.mu.RUnlock()
	restaurants := make([]*Restaurant, 0, len(s.restaurants))
	for _, restaurant := range s.restaurants {
		restaurants = append(restaurants, restaurant)
	}
	return restaurants
}

func (s *FoodDeliveryService) GetRestaurantMenu(restaurantID string) []*MenuItem {
	s.mu.RLock()
	restaurant := s.restaurants[restaurantID]
	s.mu.RUnlock()

	if restaurant != nil {
		return restaurant.GetMenu()
	}
	return nil
}

func (s *FoodDeliveryService) PlaceOrder(customerID, restaurantID string, items []*OrderItem) (*Order, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	customer := s.customers[customerID]
	restaurant := s.restaurants[restaurantID]

	if customer == nil {
		return nil, fmt.Errorf("customer not found")
	}
	if restaurant == nil {
		return nil, fmt.Errorf("restaurant not found")
	}

	orderID := fmt.Sprintf("ORD%d", time.Now().UnixNano())
	order := NewOrder(orderID, customer, restaurant)

	for _, item := range items {
		order.AddItem(item)
	}

	s.orders[order.ID] = order
	s.notifyRestaurant(order)
	fmt.Printf("Order placed: %s\n", order.ID)
	return order, nil
}

func (s *FoodDeliveryService) UpdateOrderStatus(orderID string, status OrderStatus) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	order := s.orders[orderID]
	if order == nil {
		return fmt.Errorf("order not found")
	}

	order.SetStatus(status)
	s.notifyCustomer(order)

	if status == OrderStatusConfirmed {
		s.assignDeliveryAgent(order)
	}
	return nil
}

func (s *FoodDeliveryService) CancelOrder(orderID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	order := s.orders[orderID]
	if order == nil {
		return fmt.Errorf("order not found")
	}

	if order.GetStatus() != OrderStatusPending {
		return fmt.Errorf("cannot cancel order in current status")
	}

	order.SetStatus(OrderStatusCancelled)
	s.notifyCustomer(order)
	s.notifyRestaurant(order)
	fmt.Printf("Order cancelled: %s\n", order.ID)
	return nil
}

func (s *FoodDeliveryService) notifyCustomer(order *Order) {
	// TODO: Implement customer notification
	fmt.Printf("Notifying customer about order %s status: %s\n",
		order.ID, order.GetStatus())
}

func (s *FoodDeliveryService) notifyRestaurant(order *Order) {
	// TODO: Implement restaurant notification
	fmt.Printf("Notifying restaurant about order %s\n", order.ID)
}

func (s *FoodDeliveryService) notifyDeliveryAgent(order *Order) {
	// TODO: Implement delivery agent notification
	fmt.Printf("Notifying delivery agent about order %s\n", order.ID)
}

func (s *FoodDeliveryService) assignDeliveryAgent(order *Order) {
	for _, agent := range s.deliveryAgents {
		if agent.IsAvailable() {
			agent.SetAvailable(false)
			order.AssignDeliveryAgent(agent)
			s.notifyDeliveryAgent(order)
			break
		}
	}
}

type MenuItem struct {
	ID          string
	Name        string
	Description string
	Price       float64
	available   bool
	mu          sync.RWMutex
}

func NewMenuItem(id, name, description string, price float64) *MenuItem {
	return &MenuItem{
		ID:          id,
		Name:        name,
		Description: description,
		Price:       price,
		available:   true,
	}
}

func (m *MenuItem) SetAvailable(available bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.available = available
}

func (m *MenuItem) IsAvailable() bool {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.available
}

type OrderItem struct {
	MenuItem *MenuItem
	Quantity int
}

func NewOrderItem(menuItem *MenuItem, quantity int) *OrderItem {
	return &OrderItem{
		MenuItem: menuItem,
		Quantity: quantity,
	}
}

type Order struct {
	ID            string
	Customer      *Customer
	Restaurant    *Restaurant
	Items         []*OrderItem
	Status        OrderStatus
	DeliveryAgent *DeliveryAgent
	mu            sync.RWMutex
}

func NewOrder(id string, customer *Customer, restaurant *Restaurant) *Order {
	return &Order{
		ID:         id,
		Customer:   customer,
		Restaurant: restaurant,
		Items:      make([]*OrderItem, 0),
		Status:     OrderStatusPending,
	}
}

func (o *Order) AddItem(item *OrderItem) {
	o.mu.Lock()
	defer o.mu.Unlock()
	o.Items = append(o.Items, item)
}

func (o *Order) RemoveItem(item *OrderItem) {
	o.mu.Lock()
	defer o.mu.Unlock()
	for i, orderItem := range o.Items {
		if orderItem == item {
			o.Items = append(o.Items[:i], o.Items[i+1:]...)
			break
		}
	}
}

func (o *Order) SetStatus(status OrderStatus) {
	o.mu.Lock()
	defer o.mu.Unlock()
	o.Status = status
}

func (o *Order) GetStatus() OrderStatus {
	o.mu.RLock()
	defer o.mu.RUnlock()
	return o.Status
}

func (o *Order) AssignDeliveryAgent(agent *DeliveryAgent) {
	o.mu.Lock()
	defer o.mu.Unlock()
	o.DeliveryAgent = agent
}

type Restaurant struct {
	ID      string
	Name    string
	Address string
	Menu    []*MenuItem
	mu      sync.RWMutex
}

func NewRestaurant(id, name, address string, menu []*MenuItem) *Restaurant {
	return &Restaurant{
		ID:      id,
		Name:    name,
		Address: address,
		Menu:    menu,
	}
}

func (r *Restaurant) AddMenuItem(item *MenuItem) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.Menu = append(r.Menu, item)
}

func (r *Restaurant) RemoveMenuItem(item *MenuItem) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for i, menuItem := range r.Menu {
		if menuItem == item {
			r.Menu = append(r.Menu[:i], r.Menu[i+1:]...)
			break
		}
	}
}

func (r *Restaurant) GetMenu() []*MenuItem {
	r.mu.RLock()
	defer r.mu.RUnlock()
	menuCopy := make([]*MenuItem, len(r.Menu))
	copy(menuCopy, r.Menu)
	return menuCopy
}

type OrderStatus int

const (
	OrderStatusPending OrderStatus = iota
	OrderStatusConfirmed
	OrderStatusPreparing
	OrderStatusOutForDelivery
	OrderStatusDelivered
	OrderStatusCancelled
)

func (s OrderStatus) String() string {
	return [...]string{
		"PENDING",
		"CONFIRMED",
		"PREPARING",
		"OUT_FOR_DELIVERY",
		"DELIVERED",
		"CANCELLED",
	}[s]
}

func Run() {
	service := GetFoodDeliveryService()

	// Register customers
	customer1 := NewCustomer("C001", "John Doe", "john@example.com", "1234567890")
	customer2 := NewCustomer("C002", "Jane Smith", "jane@example.com", "9876543210")
	service.RegisterCustomer(customer1)
	service.RegisterCustomer(customer2)

	// Create restaurant menus
	restaurant1Menu := []*MenuItem{
		NewMenuItem("M001", "Burger", "Delicious burger", 9.99),
		NewMenuItem("M002", "Pizza", "Cheesy pizza", 12.99),
	}
	restaurant2Menu := []*MenuItem{
		NewMenuItem("M003", "Sushi", "Fresh sushi", 15.99),
		NewMenuItem("M004", "Ramen", "Delicious ramen", 10.99),
	}

	// Register restaurants
	restaurant1 := NewRestaurant("R001", "Restaurant 1", "Address 1", restaurant1Menu)
	restaurant2 := NewRestaurant("R002", "Restaurant 2", "Address 2", restaurant2Menu)
	service.RegisterRestaurant(restaurant1)
	service.RegisterRestaurant(restaurant2)

	// Register delivery agents
	agent1 := NewDeliveryAgent("D001", "Agent 1", "9999999999")
	agent2 := NewDeliveryAgent("D002", "Agent 2", "8888888888")
	service.RegisterDeliveryAgent(agent1)
	service.RegisterDeliveryAgent(agent2)

	// Place orders
	orderItems := []*OrderItem{
		NewOrderItem(restaurant1Menu[0], 2),
		NewOrderItem(restaurant1Menu[1], 1),
	}

	order1, err := service.PlaceOrder(customer1.ID, restaurant1.ID, orderItems)
	if err != nil {
		fmt.Printf("Error placing order: %v\n", err)
		return
	}

	// Update order status
	err = service.UpdateOrderStatus(order1.ID, OrderStatusConfirmed)
	if err != nil {
		fmt.Printf("Error updating order status: %v\n", err)
		return
	}
	fmt.Printf("Order status updated: %s\n", order1.GetStatus())

	// Place and cancel another order
	order2Items := []*OrderItem{
		NewOrderItem(restaurant2Menu[0], 1),
	}
	order2, err := service.PlaceOrder(customer2.ID, restaurant2.ID, order2Items)
	if err != nil {
		fmt.Printf("Error placing order: %v\n", err)
		return
	}

	err = service.CancelOrder(order2.ID)
	if err != nil {
		fmt.Printf("Error cancelling order: %v\n", err)
	}
}
