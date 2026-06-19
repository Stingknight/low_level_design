package main

import (
	"fmt"
)



// Decorator is a structural pattern that allows adding new behaviors to objects dynamically by placing them inside special wrapper objects, called decorators.

// Using decorators you can wrap objects countless number of times since both target objects and decorators follow the same interface. The resulting object will get a stacking behavior of all wrappers.


// Milk is a concrete decorator that adds milk to the coffee
// Coffee defines the interface for all coffee types
type Coffee interface {
	GetDescription() string
	GetCost() float64
}

type SimpleCoffee struct {
}

func (s *SimpleCoffee) GetDescription() string {
	return "Simple coffee"
}

func (s *SimpleCoffee) GetCost() float64 {
	return 12.0
}

// CoffeeDecorator is an abstract struct that wraps another Coffee object
type CoffeeDecorator struct {
	Coffee Coffee
}

func (c *CoffeeDecorator) GetDescription() string {
	return c.Coffee.GetDescription()
}

func (c *CoffeeDecorator) GetCost() float64 {
	return c.Coffee.GetCost()
}

type Milk struct {
	CoffeeDecorator
}

func NewMilk(coffee Coffee) *Milk {
	return &Milk{CoffeeDecorator{coffee}}
}

func (n *Milk) GetDescription() string {
	return n.Coffee.GetDescription() + ",Milk"
}

func (n *Milk) GetCost() float64 {
	return n.Coffee.GetCost() + 2.0
}

type Sugar struct {
	CoffeeDecorator
}

func NewSugar(coffee Coffee) *Sugar {
	return &Sugar{CoffeeDecorator{coffee}}
}

func (s *Sugar) GetDescription() string {
	return s.Coffee.GetDescription() + ",Sugar"
}

func (s *Sugar) GetCost() float64 {
	return s.Coffee.GetCost() + 5.0
}

func main() {

	var coffeeOrder Coffee = &SimpleCoffee{}
	fmt.Printf("%s - $%.2f\n", coffeeOrder.GetDescription(), coffeeOrder.GetCost())

	coffeeOrder = NewMilk(coffeeOrder)
	fmt.Printf("%s - $%.2f\n", coffeeOrder.GetDescription(), coffeeOrder.GetCost())
}
