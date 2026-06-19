package main

// Abstract Factory is a creational design pattern that lets you produce families of related objects without specifying their concrete classes.
type Chair interface {
	SitOn()
}

type Table interface {
	Use()
}

// Concrete products (Modern family)
type ModernChair struct{}

func (m *ModernChair) SitOn() {
	println("Sitting on a modern chair")
}

type ModernTable struct{}

func (m *ModernTable) Use() {
	println("Using a modern table")
}

// Concrete products (Old family)
type OldChair struct{}

func (o *OldChair) SitOn() {
	println("Sitting on an old chair")
}

type OldTable struct{}

func (o *OldTable) Use() {
	println("Using an old table")
}

type FurnitureFactory interface {
	CreateChair() Chair
	CreateTable() Table
}

type ModernFactory struct{}

func (m *ModernFactory) CreateChair() Chair {
	return &ModernChair{}
}

func (m *ModernFactory) CreateTable() Table {
	return &ModernTable{}
}

type OldFactory struct{}

func (o *OldFactory) CreateChair() Chair {
	return &OldChair{}
}

func (o *OldFactory) CreateTable() Table {
	return &OldTable{}
}

func main() {

	var factory FurnitureFactory

	// switch family at runtime
	factory = &ModernFactory{}
	chair := factory.CreateChair()
	table := factory.CreateTable()

	chair.SitOn()
	table.Use()

	println("-----")

	factory = &OldFactory{}
	chair = factory.CreateChair()
	table = factory.CreateTable()

	chair.SitOn()
	table.Use()
}


// # Abstract Factory Pattern (Golang Example)

// Abstract Factory is a **creational design pattern** that allows you to create **families of related objects without specifying their concrete classes**.

// In this example we create **furniture families**.

// ---

// # Key Idea

// Instead of creating objects like:

// ```go
// chair := &ModernChair{}
// table := &ModernTable{}
// ```

// we create them through a **factory**:

// ```go
// factory := &ModernFactory{}
// chair := factory.CreateChair()
// table := factory.CreateTable()
// ```

// This allows us to **switch entire product families easily**.

// ---

// # Product Interfaces (Abstract Products)

// These define **what the product can do**, but not **how it works**.

// ```go
// type Chair interface {
// 	SitOn()
// }

// type Table interface {
// 	Use()
// }
// ```

// ### Important Points

// - These are **abstract interfaces**
// - They represent **product types**
// - They hide concrete implementations

// ---

// # Concrete Products

// Concrete structs implement the product interfaces.

// ## Modern Furniture Family

// ```go
// type ModernChair struct{}
// func (m *ModernChair) SitOn() {}
// ```

// ```go
// type ModernTable struct{}
// func (m *ModernTable) Use() {}
// ```

// ## Old Furniture Family

// ```go
// type OldChair struct{}
// func (o *OldChair) SitOn() {}
// ```

// ```go
// type OldTable struct{}
// func (o *OldTable) Use() {}
// ```

// ### Important Points

// - Concrete products implement **abstract product interfaces**
// - Each product belongs to a **specific family**

// Example:

// | Family | Chair | Table |
// |------|------|------|
// Modern | ModernChair | ModernTable |
// Old | OldChair | OldTable |

// ---

// # Abstract Factory Interface

// This factory defines **methods for creating products**.

// ```go
// type FurnitureFactory interface {
// 	CreateChair() Chair
// 	CreateTable() Table
// }
// ```

// ### Important Points

// - Factory returns **interfaces**, not concrete types
// - Client code depends only on **abstractions**

// ---

// # Concrete Factories

// Each factory creates **a specific product family**.

// ## Modern Factory

// ```go
// type ModernFactory struct{}
// ```

// Creates:

// - ModernChair
// - ModernTable

// ---

// ## Old Factory

// ```go
// type OldFactory struct{}
// ```

// Creates:

// - OldChair
// - OldTable

// ---

// # Client Code

// Client works only with **interfaces**.

// ```go
// var factory FurnitureFactory

// factory = &ModernFactory{}
// chair := factory.CreateChair()
// table := factory.CreateTable()
// ```

// Client does not know the actual implementation.

// It only knows:

// ```
// Chair
// Table
// ```

// ---

// # Switching Product Families

// We can change the entire object family by changing the factory.

// ```
// factory = &ModernFactory{}
// ```

// Creates:

// - ModernChair
// - ModernTable

// ```
// factory = &OldFactory{}
// ```

// Creates:

// - OldChair
// - OldTable

// Client code **remains unchanged**.

// ---

// # Benefits of Abstract Factory

// - Ensures **products belong to the same family**
// - Client code works with **interfaces**
// - Easy to **switch product families**
// - Reduces **tight coupling**

// ---

// # Simple Visualization

// ```
//         FurnitureFactory
//         /              \
//    ModernFactory     OldFactory
//       /      \        /      \
// ModernChair ModernTable OldChair OldTable

//         Chair           Table
//       (interfaces)   (interfaces)
// ```

// ---

// # Summary

// Abstract Factory pattern helps to:

// - Create **families of related objects**
// - Use **interfaces instead of concrete classes**
// - Switch implementations **without modifying client code**