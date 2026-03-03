package main

import "fmt"

// Define the Student structure
type Student struct {
	Name  string
	Age   int
	Marks float64
}

func main() {
	// Create a slice of students
	students := []Student{
		{Name: "Harika", Age: 21, Marks: 92.5},
		{Name: "Hazel", Age: 22, Marks: 85.0},
		{Name: "Ellesia", Age: 20, Marks: 78.5},
	}

	// Student name to update
	nameToUpdate := "Harika"
	newMarks := 90.0

	// Update marks
	for i := range students {
		if students[i].Name == nameToUpdate {
			students[i].Marks = newMarks
			break
		}
	}

	// Print updated student list
	fmt.Println("Updated Student List:")
	for _, student := range students {
		fmt.Printf("Name: %s, Age: %d, Marks: %.2f\n",
			student.Name, student.Age, student.Marks)
	}
}
