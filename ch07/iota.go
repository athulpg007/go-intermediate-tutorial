package main

import "fmt"

type MailCategory int

const (
	Uncategorized MailCategory = iota
	Personal
	Spam
	Social
	Advertisement
)

func main() {
	fmt.Println(Personal, Spam)
}