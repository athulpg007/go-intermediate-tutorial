package main

import (
	"fmt"
	"time"
)

func processVal(val int) {
	time.Sleep(3 * time.Second)
	fmt.Println(2 * val)
}

func main() {
	vals := []int{1, 2, 3}

	for _, v := range vals {
		go processVal(v)
	}

	time.Sleep(4 * time.Second) // Give goroutines time to finish
}
