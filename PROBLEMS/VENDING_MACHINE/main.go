package main

import (
	"errors"
	"fmt"
)

//////////////////////
// Domain Models
//////////////////////

type Product struct {
	ID    string
	Name  string
	Price int
}

type Slot struct {
	Product  *Product
	Quantity int
}

type Inventory struct {
	Slots map[string]*Slot
}

func NewInventory() *Inventory {
	return &Inventory{Slots: make(map[string]*Slot)}
}

func (inv *Inventory) AddSlot(slot *Slot) {
	inv.Slots[slot.Product.ID] = slot
}

func (inv *Inventory) GetProduct(id string) (*Slot, error) {
	slot, ok := inv.Slots[id]
	if !ok || slot.Quantity == 0 {
		return nil, errors.New("product unavailable")
	}
	return slot, nil
}

func (inv *Inventory) ReduceQuantity(id string) {
	inv.Slots[id].Quantity--
}

//////////////////////
// Payment Strategy
//////////////////////

type PaymentMethod interface {
	Pay(amount int) error
}

type CashPayment struct{}

func (c CashPayment) Pay(amount int) error {
	fmt.Println("Cash payment successful:", amount)
	return nil
}

type UPIPayment struct {
	UPIID string
}

func (u UPIPayment) Pay(amount int) error {
	fmt.Println("UPI payment successful via", u.UPIID, "Amount:", amount)
	return nil
}

//////////////////////
// Change Strategy
//////////////////////

type ChangeStrategy interface {
	ComputeChange(paid int, price int) int
}

type SimpleChangeStrategy struct{}

func (s SimpleChangeStrategy) ComputeChange(paid int, price int) int {
	return paid - price
}

//////////////////////
// State Pattern
//////////////////////

type VendingMachineState interface {
	SelectProduct(productID string)
	InsertMoney(amount int)
	ProcessPayment(method PaymentMethod)
	Dispense()
	ReturnChange()
	
}

//////////////////////
// Vending Machine
//////////////////////

type VendingMachine struct {
	inventory      *Inventory
	currentState   VendingMachineState
	idleState      VendingMachineState
	selectionState VendingMachineState
	paymentState   VendingMachineState
	dispenseState  VendingMachineState
	changeState    VendingMachineState

	selectedSlot   *Slot
	paidAmount     int
	changeStrategy ChangeStrategy
}

func NewVendingMachine() *VendingMachine {
	vm := &VendingMachine{
		inventory:      NewInventory(),
		changeStrategy: SimpleChangeStrategy{},
	}

	vm.idleState = &IdleState{vm}
	vm.selectionState = &SelectionState{vm}
	vm.paymentState = &PaymentState{vm}
	vm.dispenseState = &DispenseState{vm}
	vm.changeState = &ChangeReturnState{vm}

	vm.currentState = vm.idleState

	return vm
}

func (vm *VendingMachine) SetState(state VendingMachineState) {
	vm.currentState = state
}

func (vm *VendingMachine) SelectProduct(id string) {
	vm.currentState.SelectProduct(id)
}

func (vm *VendingMachine) InsertMoney(amount int) {
	vm.currentState.InsertMoney(amount)
}

func (vm *VendingMachine) Pay(method PaymentMethod) {
	vm.currentState.ProcessPayment(method)
}

func (vm *VendingMachine) Dispense() {
	vm.currentState.Dispense()
}

func (vm *VendingMachine) ReturnChange() {
	vm.currentState.ReturnChange()
}

//////////////////////
// Concrete States
//////////////////////

// IDLE
type IdleState struct{ vm *VendingMachine }

func (s *IdleState) SelectProduct(id string) {
	slot, err := s.vm.inventory.GetProduct(id)
	if err != nil {
		fmt.Println("Error:", err)
		return
	}
	s.vm.selectedSlot = slot
	fmt.Println("Product selected:", slot.Product.Name)
	s.vm.SetState(s.vm.selectionState)
}

func (*IdleState) InsertMoney(int)                   { fmt.Println("Select a product first") }
func (*IdleState) ProcessPayment(PaymentMethod)      { fmt.Println("Select a product first") }
func (*IdleState) Dispense()                         { fmt.Println("Select a product first") }
func (*IdleState) ReturnChange()                     { fmt.Println("No change") }

// SELECTION
type SelectionState struct{ vm *VendingMachine }

func (s *SelectionState) SelectProduct(string) { fmt.Println("Product already selected") }

func (s *SelectionState) InsertMoney(amount int) {
	s.vm.paidAmount += amount
	fmt.Println("Money inserted:", amount)
	s.vm.SetState(s.vm.paymentState)
}

func (s *SelectionState) ProcessPayment(PaymentMethod) { fmt.Println("Please insert money first") }
func (s *SelectionState) Dispense()                    { fmt.Println("Please pay first") }
func (s *SelectionState) ReturnChange()                { fmt.Println("No change yet") }

// PAYMENT
type PaymentState struct{ vm *VendingMachine }

func (s *PaymentState) SelectProduct(string) { fmt.Println("Product already selected") }

func (s *PaymentState) InsertMoney(amount int) {
	s.vm.paidAmount += amount
	fmt.Println("Additional money inserted:", amount)
}

func (s *PaymentState) ProcessPayment(method PaymentMethod) {
	if s.vm.paidAmount < s.vm.selectedSlot.Product.Price {
		fmt.Println("Insufficient balance")
		return
	}
	method.Pay(s.vm.paidAmount)
	s.vm.SetState(s.vm.dispenseState)
}

func (*PaymentState) Dispense()     { fmt.Println("Process payment first") }
func (*PaymentState) ReturnChange() { fmt.Println("Pay first") }

// DISPENSE
type DispenseState struct{ vm *VendingMachine }

func (s *DispenseState) SelectProduct(string)         { fmt.Println("Already dispensing") }
func (s *DispenseState) InsertMoney(int)              { fmt.Println("Already dispensing") }
func (s *DispenseState) ProcessPayment(PaymentMethod) { fmt.Println("Already paid") }

func (s *DispenseState) Dispense() {
	fmt.Println("Dispensing:", s.vm.selectedSlot.Product.Name)
	s.vm.inventory.ReduceQuantity(s.vm.selectedSlot.Product.ID)
	s.vm.SetState(s.vm.changeState)
}

func (*DispenseState) ReturnChange() { fmt.Println("Dispense first") }

// CHANGE RETURN
type ChangeReturnState struct{ vm *VendingMachine }

func (s *ChangeReturnState) SelectProduct(string)         { fmt.Println("Collect change first") }
func (s *ChangeReturnState) InsertMoney(int)              { fmt.Println("Collect change first") }
func (s *ChangeReturnState) ProcessPayment(PaymentMethod) { fmt.Println("Collect change first") }
func (*ChangeReturnState) Dispense()                      { fmt.Println("Already dispensed") }

func (s *ChangeReturnState) ReturnChange() {
	change := s.vm.changeStrategy.ComputeChange(s.vm.paidAmount, s.vm.selectedSlot.Product.Price)
	fmt.Println("Returning change:", change)

	// reset
	s.vm.paidAmount = 0
	s.vm.selectedSlot = nil

	s.vm.SetState(s.vm.idleState)
}

//////////////////////
// Demo
//////////////////////

func main() {
	vm := NewVendingMachine()

	// setup inventory
	p1 := &Product{"1", "Coke", 50}
	p2 := &Product{"2", "Water", 30}

	vm.inventory.AddSlot(&Slot{p1, 5})
	vm.inventory.AddSlot(&Slot{p2, 3})

	// Flow
	vm.SelectProduct("1")
	vm.InsertMoney(50)
	vm.Pay(CashPayment{})
	vm.Dispense()
	vm.ReturnChange()

	vm.SelectProduct("1")
	vm.InsertMoney(50)
	vm.Pay(CashPayment{})
	vm.Dispense()
	vm.ReturnChange()
}
