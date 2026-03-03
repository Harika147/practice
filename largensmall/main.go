package main

import (
	"fmt"
)

func main() {
	var numbers [5]int

	// Input 5 integers
	for i := 0; i < 5; i++ {
		fmt.Printf("Enter integer %d: ", i+1)
		fmt.Scan(&numbers[i])
	}

	// Initialize largest and smallest with the first element
	largest := numbers[0]
	smallest := numbers[0]

	// Loop through the array to find largest and smallest
	for i := 1; i < len(numbers); i++ {
		if numbers[i] > largest {
			largest = numbers[i]
		}
		if numbers[i] < smallest {
			smallest = numbers[i]
		}
	}

	// Print array, largest, and smallest
	fmt.Println("The array is:", numbers)
	fmt.Println("Largest number is:", largest)
	fmt.Println("Smallest number is:", smallest)
}
