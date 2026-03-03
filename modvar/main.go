package main

import "fmt"

// Function that modifies the value of a variable using a pointer
func modifyValue(num *int) {
	*num = *num + 50 // Add 50 to the value
}

func main() {
	value := 100
	fmt.Println("Original value:", value)

	// Pass the address of value to the function
	modifyValue(&value)

	fmt.Println("Value after modification:", value)
}
