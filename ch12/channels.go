package main

import "fmt"

// channels

// make channel
// ch := make(chan int)

// read from a channel
// a := <-ch

// write to a channel
// ch <- b

// buffered channel
// ch := make(chan int, 10)

// using for-range and channels
// for v := range ch {
//    fmt.Println(v)
// }

// closing channels
// close(ch)

func main() {
	myChannel := make(chan string)

	go func() {
		myChannel <- "data" // send data to this channel
	}()

	msg := <-myChannel // reading data from the channel
	fmt.Println(msg)
}
