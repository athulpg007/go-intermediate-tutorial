package main

import "fmt"

const PI float64 = 3.1416

type Shape interface {
	area() float64
}

type Circle struct {
	radius float64
}

func (c *Circle) area() float64 {
	return PI * c.radius * c.radius
}

type Rectangle struct {
	length float64
	width float64
}

func (r *Rectangle) area() float64 {
	return r.length * r.width
}

func totalArea(shapes ...Shape) float64 {
	total := 0.0
	for _, s := range shapes {
		total += s.area()
	}
	return total
}


func main() {
	c1 := Circle{radius: 1}
	fmt.Println(c1.area())
	r1 := Rectangle{length: 1, width: 1}
	fmt.Println(r1.area())
	fmt.Println("Total area:", totalArea(&c1, &r1))
}