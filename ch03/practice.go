package main

import "fmt"

func main() {
	fmt.Println("Hello, World!")

	var x int = 10
	var y int = 20
	var z int = x + y
	fmt.Println("x + y =", z)

	x1 := 10
	x2 := 2.0
	x3 := float64(x1) + x2
	fmt.Println("x1 + x2 = ", x3)

	arr1 := [5]int{1, 2, 3, 4, 5}
	fmt.Println(arr1)

	slice1 := []int{1, 2, 3, 4, 5}
	fmt.Println(slice1)

	slice1 = append(slice1, 6)
	fmt.Println(slice1)

	map1 := map[string]int{"A": 1, "B": 2}
	fmt.Println(map1)

	v, ok := map1["A"]
	fmt.Println(v, ok)

	type person struct {
		name string
		age int
	}

	p1 := person{"A", 1}
	p2 := person{name: "B", age: 5}
	fmt.Println(p1)
	fmt.Println(p2)

}