package main

import (
	"fmt"
	"strings"
)

func main() {
	conferenceName := "Go Conference"
	const conferenceTickets int = 50
	var remainingTickets uint = 50

	fmt.Printf("Welcome to %s booking application\n", conferenceName)
	fmt.Printf("We have total of %d tickets. Available: %d\n", conferenceTickets, remainingTickets)
	fmt.Println("Get your tickets here to attend.")

	for {
		var firstName string
		var lastName string
		var email string
		var userTickets uint

		fmt.Printf("Enter your first name: ")
		fmt.Scan(&firstName)

		fmt.Printf("Enter your last name: ")
		fmt.Scan(&lastName)

		isValidName := len(firstName) >= 2 && len(lastName) >= 2
		if !isValidName {
			fmt.Printf("Invalid first and/or last name. At least 2 characters required.\n")
			continue
		}

		fmt.Printf("Enter your email: ")
		fmt.Scan(&email)

		isValidEmail := strings.Contains(email, "@")
		if !isValidEmail {
			fmt.Printf("Invalid email. Must contain @\n")
			continue
		}

		fmt.Printf("Enter number of tickets: ")
		fmt.Scan(&userTickets)

		isValidUserTickets := userTickets > 0 && userTickets < remainingTickets
		if !isValidUserTickets {
			fmt.Printf("Invalid tickets requested. Please re-start booking.\n")
			continue
		}

		remainingTickets = remainingTickets - userTickets

		fmt.Printf("User %s %s booked %d tickets\n", firstName, lastName, userTickets)
		fmt.Printf("Thank you. You will receive a confirmation email at %s\n", email)
		fmt.Printf("%d tickets remaining for %s\n", remainingTickets, conferenceName)

		if remainingTickets == 0 {
			break
		}
	}

}
