package main

import (
	"fmt"
	"math"
)

type Areas interface {
	Area() float64
}

type Square struct {
	side float64
}

func (s Square) Area() float64 {
	return s.side * s.side
}

type Rectangle struct {
	sideA float64
	sideB float64
}

func (r Rectangle) Area() float64 {
	return r.sideA * r.sideB
}

type Circle struct {
	radius float64
}

func (c Circle) Area() float64 {
	return math.Pi * math.Pow(c.radius, 2)
}

func returnArea(a Areas) float64 {
	return a.Area()
}

func main() {
	s := Square{
		side: 2,
	}
	c := Circle{
		radius: 2,
	}
	r := Rectangle{
		sideA: 2,
		sideB: 3,
	}
	fmt.Printf("Площадь квадрата со стороной %.2f: %.2f\n", s.side, returnArea(s))
	fmt.Printf("Площадь круга с радиусом %.2f: %.2f\n", c.radius, returnArea(c))
	fmt.Printf("Площадь прямоугльника со сторонами %.2f и %.2f: %.2f\n", r.sideA, r.sideB, returnArea(r))
}
