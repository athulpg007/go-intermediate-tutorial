package main

import "fmt"

type Employee struct {
	Name   string
	ID     string
}

func (e Employee) print() {
	fmt.Println("Name: ", e.Name, "ID:", e.ID)
}

type Manager struct {
	Employee
	Reports []Employee
}

type Chef struct {}

func (c *Chef) makeChicken() {
	fmt.Println("Chef makes chicken.")
}

type ItalianChef struct {
	Chef
}

func (c *ItalianChef) makeChicken() {
	fmt.Println("Italian Chef makes chicken.")
}

func (c *ItalianChef) makePasta() {
	fmt.Println("Italian chef makes pasta.")
}

func main() {
	m := Manager{
		Employee: Employee{Name: "Bob Bobson", ID: "12345"},
		Reports: []Employee{},
	}

	m.print()

	c := Chef{}
	c.makeChicken()

	it := ItalianChef{}
	it.Chef.makeChicken()
	it.makeChicken()
	it.makePasta()
}