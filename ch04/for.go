package main

import "fmt"

func main() {
	for i := 1; i < 16; i++ {
		if i%3 == 0 && i%5 ==0 {
			fmt.Println(i, "FizzBuzz")
			continue
		}
		if i%3 == 0 {
			fmt.Println(i, "Fizz")
			continue
		}
		if i%5 == 0 {
			fmt.Println(i, "Buzz")
			continue
		}
	}

	nums := []int{2, 4, 6, 8, 10}
	for i, v := range nums {
		fmt.Println(i, v)
	}
}