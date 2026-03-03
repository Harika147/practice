package main

import "fmt"

func main() {
	var num, factorial int = 0, 1

	// Take input
	fmt.Print("Enter a number: ")
	fmt.Scan(&num)

	// Calculate factorial
	for i := 1; i <= num; i++ {
		factorial = factorial * i
	}

	// Print result
	fmt.Println("Factorial is:", factorial)
}
