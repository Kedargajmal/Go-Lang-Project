package main

import "strings"

func check(firstName string, lastName string, email string, userTickets int, remainingseats int) (bool, bool, bool) {

	isValidName := len(firstName) >= 2 && len(lastName) >= 2
	isValidEmail := strings.Contains(email, "@") && len(email) >= 5
	isValidTicketNumber := userTickets > 0 && userTickets <= remainingseats

	return isValidName, isValidEmail, isValidTicketNumber
}
