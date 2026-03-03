package main

import "fmt"

// Define the Student structure
type Student struct {
	Name  string
	Age   int
	Marks float64
}

func main() {
	// Create a student variable
	student1 := Student{
		Name:  "Harika",
		Age:   23,
		Marks: 95.5,
	}

	// Print the student details
	fmt.Println("Student Details:")
	fmt.Println("Name:", student1.Name)
	fmt.Println("Age:", student1.Age)
	fmt.Println("Marks:", student1.Marks)
}
