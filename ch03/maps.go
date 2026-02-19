package main

import "fmt"

func main() {
	num_map := map[string]int{"A": 1, "B": 2} 
	fmt.Println(num_map)

	m := map[string]int{"hello": 1, "world": 2}
	v, ok := m["hello"]
	fmt.Println(v, ok)

	delete(m, "world")
	fmt.Println(m)

	clear(m)
	fmt.Println(m)

}