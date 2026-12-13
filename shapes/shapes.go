package shapes

import (
	"fmt"
	"math"
)

// Shape is anything that has an area and a perimeter (S1).
type Shape interface {
	Area() float64
	Perimeter() float64
}

// Rectangle has a width and a height (S2).
type Rectangle struct {
	Width  float64
	Height float64
}

// Circle has a radius (S2).
type Circle struct {
	Radius float64
}

// Square has one side length (S2).
type Square struct {
	Side float64
}

// Triangle has three side lengths (S2).
type Triangle struct {
	SideA float64
	SideB float64
	SideC float64
}

func (r Rectangle) Area() float64      { return r.Width * r.Height }
func (r Rectangle) Perimeter() float64 { return 2 * (r.Width + r.Height) }

func (c Circle) Area() float64      { return math.Pi * c.Radius * c.Radius }
func (c Circle) Perimeter() float64 { return 2 * math.Pi * c.Radius }

func (s Square) Area() float64      { return s.Side * s.Side }
func (s Square) Perimeter() float64 { return 4 * s.Side }

// If the sides cannot form a triangle, the product is not positive and Area returns 0
func (t Triangle) Area() float64 {
	p := t.Perimeter() / 2
	product := p * (p - t.SideA) * (p - t.SideB) * (p - t.SideC)
	if product <= 0 {
		return 0
	}
	return math.Sqrt(product)
}

func (t Triangle) Perimeter() float64 { return t.SideA + t.SideB + t.SideC }

// shapeName returns the name of the concrete type behind a Shape.
func shapeName(s Shape) string {
	switch s.(type) {
	case Rectangle:
		return "Rectangle"
	case Circle:
		return "Circle"
	case Square:
		return "Square"
	case Triangle:
		return "Triangle"
	default:
		return "Unknown"
	}
}

// Run prints the type, area and perimeter of one shape of each kind (S3).
func Run() {
	all := []Shape{
		Rectangle{Width: 3, Height: 4},
		Circle{Radius: 1},
		Square{Side: 2},
		Triangle{SideA: 3, SideB: 4, SideC: 5},
	}

	fmt.Println()
	fmt.Println("=== Shapes ===")
	for _, s := range all {
		fmt.Printf("%-10s area: %-8.2f perimeter: %.2f\n", shapeName(s), s.Area(), s.Perimeter())
	}
}
