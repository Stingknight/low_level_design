package main
// Builder is a creational design pattern that lets you construct complex objects step by step. 
// The pattern allows you to produce different types and representations of an object using the same construction code

import "fmt"

// Product
type House struct {
	WindowType string
	DoorType   string
	HasPool    bool
	HasGarden  bool
}

// Builder interface
type HouseBuilder interface {
	SetWindows()
	SetDoors()
	SetPool()
	SetGarden()
	GetHouse() House
}

// Concrete Builder for Wooden House
type WoodenHouseBuilder struct {
	house House
}

func (w *WoodenHouseBuilder) SetWindows() {
	w.house.WindowType = "Wooden Windows"
}

func (w *WoodenHouseBuilder) SetDoors() {
	w.house.DoorType = "Wooden Doors"
}
func (w *WoodenHouseBuilder) SetPool() {
	w.house.HasPool = false
}
func (w *WoodenHouseBuilder) SetGarden() {
	w.house.HasGarden = true
}
func (w *WoodenHouseBuilder) GetHouse() House {
	return w.house
}

// Concrete Builder for Glass House
type GlassHouseBuilder struct {
	house House
}

func (g *GlassHouseBuilder) SetWindows() {
	g.house.WindowType = "Glass Windows"
}
func (g *GlassHouseBuilder) SetDoors() {
	g.house.DoorType = "Glass Doors"
}
func (g *GlassHouseBuilder) SetPool() {
	g.house.HasPool = true
}
func (g *GlassHouseBuilder) SetGarden() {
	g.house.HasGarden = false
}
func (g *GlassHouseBuilder) GetHouse() House {
	return g.house
}

// Director
type HouseDirector struct {
	builder HouseBuilder
}

func (d *HouseDirector) SetBuilder(b HouseBuilder) {
	d.builder = b
}

func (d *HouseDirector) BuildHouse() House {
	d.builder.SetWindows()
	d.builder.SetDoors()
	d.builder.SetPool()
	d.builder.SetGarden()
	return d.builder.GetHouse()
}

// Client
func main() {
	director := &HouseDirector{}

	// Wooden House
	woodBuilder := &WoodenHouseBuilder{}
	director.SetBuilder(woodBuilder)
	woodHouse := director.BuildHouse()
	fmt.Println("Wooden House:", woodHouse)

	// Glass House
	glassBuilder := &GlassHouseBuilder{}
	director.SetBuilder(glassBuilder)
	glassHouse := director.BuildHouse()
	fmt.Println("Glass House:", glassHouse)
}
