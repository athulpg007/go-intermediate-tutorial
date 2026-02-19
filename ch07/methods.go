package main

import "fmt"

type Person struct {
	name string
	age int
}

func (p Person) print() {
	fmt.Println("Name:", p.name, "Age:", p.age)
}

func (p *Person) update(name string, age int) {
	p.name = name
	p.age = age
}

func main() {
	p1 := Person{"Mike", 21}
	p2 := Person{name: "John", age: 22}
	p1.print()
	p2.print()
	p2.update("Jim", 22)
	p2.print()
}