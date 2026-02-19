package main

import (
	"fmt"
)

func main() {
	mychannel1 := make(chan string)
	mychannel2 := make(chan string)

	go func() {
		mychannel1 <- "dat"
	}()

	go func() {
		mychannel2 <- "cow"
	}()

	select {
	case msgFromChannel1 := <-mychannel1:
		fmt.Println(msgFromChannel1)
	case msgeFromChannel2 := <-mychannel2:
		fmt.Println(msgeFromChannel2)
	}
}
