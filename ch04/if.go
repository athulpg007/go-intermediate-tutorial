package main

import "fmt"

func main() {
	error := false

	if error {
		fmt.Println("Has Error")
	} else {
		fmt.Println("No error")
	}

	num := 3

	if num < 5 {
		fmt.Println("Too Low")
	} else if num >= 5 {
		fmt.Println("OK")
	}

}