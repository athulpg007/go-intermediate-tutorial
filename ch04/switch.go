package main

import "fmt"

func main() {
	i := 4

	switch i {
	case 0:
		fmt.Println("Zero")
	case 1:	
		fmt.Println("One")
	case 2:
		fmt.Println("Two")
	default:
		fmt.Println("Invalid")
	}

	// FizzBuzz

	for j := 0; j < 16; j++ {
		switch {
			case j%3==0 && j%5==0:
				fmt.Println("FizzBuzz") 
			case j%3==0:
				fmt.Println("Fizz")
			case j%5==0:
				fmt.Println("Buzz")
			default:
				fmt.Println(j)
		}
	}
}