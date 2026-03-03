package main

import (
	"fmt"
	"math"
)

// isPrime checks if n is a prime number
func isPrime(n int) bool {
	if n <= 1 {
		return false
	}
	if n == 2 {
		return true
	}
	if n%2 == 0 {
		return false
	}
	sqrtN := int(math.Sqrt(float64(n)))
	for i := 3; i <= sqrtN; i += 2 {
		if n%i == 0 {
			return false
		}
	}
	return true
}

func main() {
	var num int
	fmt.Print("Enter a number: ")
	fmt.Scan(&num) // take input from user

	if isPrime(num) {
		fmt.Printf("%d is prime\n", num)
	} else {
		fmt.Printf("%d is not prime\n", num)
	}
}
