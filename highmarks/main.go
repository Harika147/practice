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
		{Name: "Harika", Age: 23, Marks: 95.5},
		{Name: "Hazel", Age: 22, Marks: 85.0},
		{Name: "Ellesia", Age: 20, Marks: 78.5},
	}

	// Assume the first student has the highest marks initially
	topStudent := students[0]

	// Loop to find the student with highest marks
	for _, student := range students {
		if student.Marks > topStudent.Marks {
			topStudent = student
		}
	}

	// Print the result
	fmt.Println("Student with highest marks:")
	fmt.Printf("Name: %s, Age: %d, Marks: %.2f\n",
		topStudent.Name, topStudent.Age, topStudent.Marks)
}
