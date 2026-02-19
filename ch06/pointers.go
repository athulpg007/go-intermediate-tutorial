package main

import "fmt"

func main() {
	x := 10
	px := &x

	fmt.Println("x =", x, "px =", px, "*px =", *px)

	var py = new(int)
	fmt.Println("py = ", py)
}