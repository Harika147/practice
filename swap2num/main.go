package main

import "fmt"

// Function to swap two numbers using pointers
func swap(a, b *int) {
	*a, *b = *b, *a
}

func main() {
	num1 := 65
	num2 := 44

	fmt.Println("Before swap:")
	fmt.Println("num1 =", num1, "num2 =", num2)

	// Call swap function with addresses
	swap(&num1, &num2)

	fmt.Println("After swap:")
	fmt.Println("num1 =", num1, "num2 =", num2)
}
