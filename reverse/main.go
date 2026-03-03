package main

import (
	"fmt"
)

func reverseNumber(num int) int {
	reversed := 0
	negative := false

	if num < 0 {
		negative = true
		num = -num
	}

	for num > 0 {
		digit := num % 10
		reversed = reversed*10 + digit
		num /= 10
	}

	if negative {
		reversed = -reversed
	}

	return reversed
}

func main() {
	var number int
	fmt.Print("Enter a number to reverse: ")
	_, err := fmt.Scan(&number)
	if err != nil {
		fmt.Println("Invalid input. Please enter an integer.")
		return
	}

	result := reverseNumber(number)
	fmt.Printf("The reverse of %d is %d\n", number, result)
}
