package main

import "fmt"

func main() {
	var num int

	// Take input from user
	fmt.Print("Enter a number: ")
	fmt.Scan(&num)

	// Print multiplication table
	for i := 1; i <= 12; i++ {
		fmt.Println(num, "x", i, "=", num*i)
	}
}
