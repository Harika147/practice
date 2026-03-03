package main

import "fmt"

func main() {
	// Declare a variable
	num := 42
	fmt.Println("Original value of num:", num)

	// Declare a pointer to the variable
	ptr := &num
	fmt.Println("Address of num (pointer):", ptr)

	// Access value through the pointer
	fmt.Println("Value via pointer:", *ptr)

	// Modify value through the pointer
	*ptr = 100
	fmt.Println("Modified value of num:", num)

	// Another pointer example
	var anotherPtr *int
	anotherPtr = &num
	*anotherPtr += 50
	fmt.Println("Value after adding 50 via another pointer:", num)
}
