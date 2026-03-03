package main

import (
	"fmt"
)

func main() {
	// Declare an array of 5 integers
	var numbers [5]int

	// Ask the user to enter 5 integers
	for i := 0; i < 5; i++ {
		fmt.Printf("Enter integer %d: ", i+1)
		fmt.Scan(&numbers[i])
	}

	// Print the array
	fmt.Println("The array is:", numbers)
}
