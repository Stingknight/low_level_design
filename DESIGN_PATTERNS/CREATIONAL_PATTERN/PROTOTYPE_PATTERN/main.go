package main

import "fmt"

// Prototype is a creational design pattern that allows cloning objects, even complex ones, without coupling to their specific classes.

type HousePrototype interface {
	Clone() HousePrototype
	GetDetails() string
}

type House struct {
	HouseType string
	Floors    int
	Color     string
}

func (h *House) Clone() HousePrototype {
	// Deep copy
	return &House{
		HouseType: h.HouseType,
		Floors:    h.Floors,
		Color:     h.Color,
	}
}

func (h *House) GetDetails() string {
	return h.HouseType + " | Floors: " +
		fmt.Sprint(h.Floors) + " | Color: " + h.Color
}

func main() {

	// Original house (prototype)
	baseHouse := &House{
		HouseType: "Villa",
		Floors:    2,
		Color:     "White",
	}

	// Clone 1
	house1 := baseHouse.Clone().(*House)
	house1.Color = "Blue"

	// Clone 2
	house2 := baseHouse.Clone().(*House)
	house2.Floors = 3

	fmt.Println("Base House :", baseHouse.GetDetails())
	fmt.Println("House 1    :", house1.GetDetails())
	fmt.Println("House 2    :", house2.GetDetails())
}



