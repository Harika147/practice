package main

import "fmt"

// add returns the sum of two integers
func add(a int, b int) int {
	return a + b
}

func main() {
	num1 := 6
	num2 := 8

	sum := add(num1, num2)
	fmt.Println("Sum:", sum)
}
