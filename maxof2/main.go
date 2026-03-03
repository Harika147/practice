package main

import "fmt"

// max returns the larger of two integers
func max(a int, b int) int {
	if a > b {
		return a
	}
	return b
}

func main() {
	num1 := 10
	num2 := 25

	maximum := max(num1, num2)
	fmt.Printf("The maximum of %d and %d is %d\n", num1, num2, maximum)
}
