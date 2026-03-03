package main

import (
	"fmt"
	"math"
)

type shape interface {
	Area() float64 // they said this is "a contract method in our interface"
}

// Defining a struct : Rectangle
type Rectangle struct {
	width, height float64
}

// Now we are "declaring a struct method for the Rectangle struct"
func (r Rectangle) Area() float64 {
	return r.height * r.width
}

// Defining a struct : Circle
type Circle struct {
	radius float64
}

// Declaring a struct method (Area) for the Circle struct
func (c Circle) Area() float64 {
	return math.Pi * c.radius * c.radius
}

// Declaring a function that takes the shape interface and calculates Area of it
func calculateArea(s shape) float64 {
	return s.Area()
}

func main() {
	rect := Rectangle{width: 5, height: 4}
	circle := Circle{radius: 2}

	fmt.Println("Rectangle Area: ", calculateArea(rect))
	fmt.Println("Circle Area: ", calculateArea(circle))
}
