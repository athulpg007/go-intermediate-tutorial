package main

import (
	"fmt"
	"sync"
)

func someFunc(num string) {
	fmt.Println(num)
}

func main() {
	// goroutines
	var wg sync.WaitGroup
	wg.Add(3)
	go func() {
		defer wg.Done()
		someFunc("1")
	}()
	go func() {
		defer wg.Done()
		someFunc("2")
	}()
	go func() {
		defer wg.Done()
		someFunc("3")
	}()
	wg.Wait()
	fmt.Println("Hi")
}
