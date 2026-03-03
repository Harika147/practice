package main

import "fmt"

// Define the Student structure
type Student struct {
	Name  string
	Age   int
	Marks float64
}

func main() {
	// Create a slice of Student structs
	students := []Student{
		{Name: "Harika", Age: 23, Marks: 95.5},
		{Name: "hazel", Age: 22, Marks: 85.0},
		{Name: "Ellesia", Age: 20, Marks: 78.5},
	}

	// Print all students
	fmt.Println("Student List:")
	for _, student := range students {
		fmt.Printf("Name: %s, Age: %d, Marks: %.2f\n",
			student.Name, student.Age, student.Marks)
	}
}
