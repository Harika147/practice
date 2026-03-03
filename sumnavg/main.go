package main

import (
	"fmt"
)

func main() {
	var numbers [5]int
	var sum int

	// Input 5 integers
	for i := 0; i < 5; i++ {
		fmt.Printf("Enter integer %d: ", i+1)
		fmt.Scan(&numbers[i])
	}

	// Calculate sum
	for i := 0; i < 5; i++ {
		sum += numbers[i]
	}

	// Calculate average
	avg := float64(sum) / float64(len(numbers))

	// Print array, sum, and average
	fmt.Println("The array is:", numbers)
	fmt.Println("Sum of array elements:", sum)
	fmt.Printf("Average of array elements: %.2f\n", avg)
}
