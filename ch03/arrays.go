package main

import "fmt"

func main() {
	var x [3]int;
	fmt.Println(x[0], x[1], x[2], len(x))

	var y = [3]int{1, 2, 3}
	fmt.Println(y[0], y[1], y[2], len(y))
}