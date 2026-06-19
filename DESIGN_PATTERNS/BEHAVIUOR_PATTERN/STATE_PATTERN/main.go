package main

import "fmt"

// State is a behavioral design pattern that lets an object alter its behavior when its internal state changes. It appears as if the object changed its class

// ---- State interface ----
type State interface {
	insertCoin(v *VendingMachine)
	pressButton(v *VendingMachine)
}

// ---- Concrete States ----

type NoCoinState struct{}

func (s *NoCoinState) insertCoin(v *VendingMachine) {
	fmt.Println("Coin inserted")
	v.state = &HasCoinState{}
}

func (s *NoCoinState) pressButton(v *VendingMachine) {
	fmt.Println("Insert coin first")
}

type HasCoinState struct{}

func (s *HasCoinState) insertCoin(v *VendingMachine) {
	fmt.Println("Coin already inserted")
}

func (s *HasCoinState) pressButton(v *VendingMachine) {
	fmt.Println("Item dispensed")
	v.items--
	if v.items == 0 {
		v.state = &SoldOutState{}
	} else {
		v.state = &NoCoinState{}
	}
}

type SoldOutState struct{}

func (s *SoldOutState) insertCoin(v *VendingMachine) {
	fmt.Println("Machine sold out")
}

func (s *SoldOutState) pressButton(v *VendingMachine) {
	fmt.Println("Machine sold out")
}

// ---- Context ----

type VendingMachine struct {
	state State
	items int
}

func newMachine(count int) *VendingMachine {
	vm := &VendingMachine{items: count}
	if count == 0 {
		vm.state = &SoldOutState{}
	} else {
		vm.state = &NoCoinState{}
	}
	return vm
}

func (v *VendingMachine) insertCoin() {
	v.state.insertCoin(v)
}

func (v *VendingMachine) pressButton() {
	v.state.pressButton(v)
}

// ---- Demo ----

func main() {
	vm := newMachine(1)

	vm.insertCoin()
	vm.pressButton()

	vm.insertCoin() // now sold out
	vm.pressButton()
}

