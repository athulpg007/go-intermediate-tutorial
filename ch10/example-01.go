package main

import (
	"ch10/format"
	"ch10/math"
	"fmt"
)

func main() {
	num := math.Double(2)
	output := format.Number(num)
	fmt.Println(output)
}
