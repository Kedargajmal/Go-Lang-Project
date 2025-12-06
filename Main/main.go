package main

import (
	"fmt"
	"sync"
	"time"
)

var totalseats int = 50
var remainingseats int = 50
var conferenceName string = "Go Conference"
var bookings = make([]UserData, 0)

var wg = sync.WaitGroup{}

type UserData struct {
	firstName       string
	lastName        string
	email           string
	numberOfTickets int
}

func main() {
	greetUsers()

	for {
		firstName, lastName, email, userTickets := getInput()

		isNameValid, isEmailValid, isTicketValid := check(firstName, lastName, email, userTickets, remainingseats)

		if isNameValid && isEmailValid && isTicketValid {
			booking(firstName, lastName, email, userTickets)
			wg.Add(1)
			go sendTicket(firstName, lastName, email, userTickets)

			if remainingseats == 0 {
				fmt.Println("Our conference is booked out. Come back next year.")
				break
			}
		} else {
			if !isNameValid {
				fmt.Println("First name or last name is too short")
			}
			if !isEmailValid {
				fmt.Println("Email must contain @ and be valid")
			}
			if !isTicketValid {
				fmt.Println("Invalid number of tickets")
			}
			fmt.Println("Please try again.")
		}
	}
	wg.Wait()
}

func greetUsers() {
	fmt.Printf("Welcome to %v booking application\n", conferenceName)
	fmt.Printf("We have total of %v seats and %v are still available\n", totalseats, remainingseats)
	fmt.Println("Get your tickets here to attend")
}

func getInput() (string, string, string, int) {
	var user UserData

	fmt.Println("Enter your first name:")
	fmt.Scan(&user.firstName)

	fmt.Println("Enter your last name:")
	fmt.Scan(&user.lastName)

	fmt.Println("Enter your email address:")
	fmt.Scan(&user.email)

	fmt.Println("Enter number of tickets:")
	fmt.Scan(&user.numberOfTickets)

	return user.firstName, user.lastName, user.email, user.numberOfTickets
}

func booking(firstName string, lastName string, email string, userTickets int) {
	remainingseats = remainingseats - userTickets
	var userData = UserData{
		firstName:       firstName,
		lastName:        lastName,
		email:           email,
		numberOfTickets: userTickets,
	}

	bookings = append(bookings, userData)
	fmt.Printf("Thank you %v %v for booking %v tickets. You will receive a confirmation email at %v\n", firstName, lastName, userTickets, email)
	fmt.Printf("%v tickets are remaining for %v\n", remainingseats, conferenceName)
}

func sendTicket(firstName string, lastName string, email string, userTickets int) {
	time.Sleep(10 * time.Second)
	fmt.Println("#################")
	fmt.Printf("Sending ticket:\n %v tickets for %v %v\n", userTickets, firstName, lastName)
	fmt.Printf("to email address %v\n", email)
	fmt.Println("#################")
}
