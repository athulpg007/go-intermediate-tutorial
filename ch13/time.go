package main

import (
	"fmt"
	"time"
)

func main() {
	d := 2*time.Hour + 30*time.Minute
	fmt.Println(d)

	now := time.Now()
	fmt.Println(now)
}
