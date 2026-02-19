package calculator

import (
	"errors"
	"time"
)

func DoMath(x, y int, op string) (int, error) {
	time.Sleep(2 * time.Second)
	switch op {
	case "+":
		return x + y, nil
	case "-":
		return x - y, nil
	case "*":
		return x * y, nil
	case "/":
		if y == 0 {
			return 0, errors.New("division by zero")
		}
		return x / y, nil
	default:
		return 0, errors.New("unknown operator")
	}
}
