package main

import (
	"fmt"
	"time"
)

func main() {
	charChannel := make(chan string, 3)
	chars := []string{"a", "b", "c"}

	for _, s := range chars {
		select {
		case charChannel <- s:
		}
	}

	close(charChannel)

	for result := range charChannel {
		fmt.Println(result)
	}

	go func() {
		for {
			select {
			default:
				fmt.Println("DOING WORK...")
			}
		}
	}()

	time.Sleep(2 * time.Second)

}
