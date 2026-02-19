package main

import (
	"os"
)

func doPanic(message string) {
	panic(message)
}

func main() {
	doPanic(os.Args[0])
}
