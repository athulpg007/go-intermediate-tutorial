package main

import (
	"errors"
	"fmt"
)

func calcRemainderMod(a int, b int) (int, int, error) {
	if b == 0 {
		return 0, 0, errors.New("division by zero")
	}
	return a / b, a % b, nil
}

func calcRemainderMod2(a int, b int) (int, int, error) {
	if b == 0 {
		return 0, 0, fmt.Errorf("division by zero, b = %d", b)
	}
	return a / b, a % b, nil
}

func main() {
	a, b, err := calcRemainderMod2(1, 0)
	fmt.Println(a, b, err)
}
