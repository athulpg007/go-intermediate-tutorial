package main

import "fmt"
import "time"

type Counter struct {
	total int
	lastUpdated time.Time
}

func (c *Counter) increment() {
	c.total++
	c.lastUpdated = time.Now()
}

func (c Counter) display() {
	fmt.Println("Total:", c.total, "Last Updated:", c.lastUpdated)
}

func main() {
	c1 := Counter{}
	c1.display()
	c1.increment()
	c1.display()
	c1.increment()
	c1.display()
}