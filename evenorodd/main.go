package main

import "fmt"

func main() {
	var number int

	// Ask user for input
	fmt.Print("Enter a number: ")
	fmt.Scan(&number)

	// Check even or odd
	if number%2 == 0 {
		fmt.Println("The number is Even")
	} else {
		fmt.Println("The number is Odd")
	}
}
