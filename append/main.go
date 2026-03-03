package main

import (
	"fmt"
)

func main() {
	// Create an empty slice
	var numbers []int

	// Add elements using append
	numbers = append(numbers, 10)
	numbers = append(numbers, 20)
	numbers = append(numbers, 30)

	// Append multiple elements at once
	numbers = append(numbers, 40, 50)

	// Print the slice
	fmt.Println("Slice after appending elements:", numbers)
}
