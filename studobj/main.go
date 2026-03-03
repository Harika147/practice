package main

import "fmt"

// Define the Student structure
type Student struct {
	Name  string
	Age   int
	Marks float64
}

func main() {
	// Create a Student object
	student1 := Student{
		Name:  "Harika",
		Age:   23,
		Marks: 92.5,
	}

	// Print the Student object
	fmt.Println("Student Object:", student1)
}
