package main

import "fmt"

func main() {
	var a, b, c int

	// Take input from user
	fmt.Print("Enter first number: ")
	fmt.Scan(&a)

	fmt.Print("Enter second number: ")
	fmt.Scan(&b)

	fmt.Print("Enter third number: ")
	fmt.Scan(&c)

	// Check largest number
	if a >= b && a >= c {
		fmt.Println("Largest number is:", a)
	} else if b >= a && b >= c {
		fmt.Println("Largest number is:", b)
	} else {
		fmt.Println("Largest number is:", c)
	}
}
