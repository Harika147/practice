package main

import (
	"fmt"
)

func main() {
	// Create a slice
	numbers := []int{10, 20, 30, 40, 50}

	index := 2 // Remove element at index 2 (value 30)

	// Remove the element at the given index
	numbers = append(numbers[:index], numbers[index+1:]...)

	// Print updated slice
	fmt.Println("Updated slice:", numbers)
}
