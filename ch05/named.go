package main

import "fmt"
import "errors"

func divAndRemainder(a int, b int) (q int, r int, err error) {
	if b == 0 {
		return q, r, errors.New("cannot divide by 0")
	}
	q, r = a/b, a%b
	return q, r, nil
}

func main() {
	fmt.Println(divAndRemainder(4, 2))
}