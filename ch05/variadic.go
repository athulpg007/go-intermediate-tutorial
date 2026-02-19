package main

import "fmt"

func add(xs ...int) int {
	result := 0
	for _, v := range xs {
		result += v
	}
	return result
}

func main() {
	fmt.Println(add(1))
	fmt.Println(add(1, 2, 3))
	fmt.Println(add([]int{1, 2, 3, 4}...))
}