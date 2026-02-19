package main

import "fmt"
import "errors"

func divAndRemainder(num int, denom int) (int, int, error) {
	if denom == 0 {
		return 0, 0, errors.New("division by zero.")
	}
	return num / denom, num % denom, nil
}

func main() {
	fmt.Println(divAndRemainder(4, 2))
	fmt.Println(divAndRemainder(1, 0))
	fmt.Println(divAndRemainder(1, 2))
	a, b, err := divAndRemainder(4, 2)
	fmt.Println(a, b, err)
}