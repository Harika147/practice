package main

import (
	"fmt"
	"sort"
)

func main() {
	// Create a slice
	numbers := []int{67, 25, 49, 30, 78}

	// Sort in ascending order
	sort.Ints(numbers)

	// Print sorted slice
	fmt.Println("Sorted slice (ascending):", numbers)
}
