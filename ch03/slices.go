package main

import "fmt"
import "slices"

func main() {
	var x = []int{1, 2, 3}
	fmt.Println(x[0], x[1], x[2], len(x))

	y := []int{1, 2, 3}
	fmt.Println(slices.Equal(x, y))

	x = append(x, 10)
	fmt.Println(x[0], x[1], x[2], x[3])

	y = append(y, x...)
	fmt.Println(y)

	z := make([]int, 5)
	fmt.Println(z)

	s := []string{"a", "b", "c"}
	fmt.Println(s)
	clear(s)
	fmt.Println(s)

	u := []string{"a", "b", "c", "d"}
	fmt.Println(u[1:3])

	a := []int{1, 2, 3, 4}
	b := make([]int, 4)
	num := copy(b, a)
	fmt.Println(b, num)

}