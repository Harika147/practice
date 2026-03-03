package main

import (
	"fmt"
)

func main() {
	// Create a slice
	numbers := []int{10, 20, 30, 40, 50}

	sum := 0

	// Calculate sum
	for _, value := range numbers {
		sum += value
	}

	// Calculate average
	average := float64(sum) / float64(len(numbers))

	// Print results
	fmt.Println("Slice elements:", numbers)
	fmt.Println("Sum:", sum)
	fmt.Printf("Average: %.2f\n", average)
}
