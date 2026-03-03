package main

import "fmt"

// Define the Student structure
type Student struct {
	Name  string
	Age   int
	Marks float64
}

// Method to display student details
func (s Student) Display() {
	fmt.Printf("Name: %s, Age: %d, Marks: %.2f\n", s.Name, s.Age, s.Marks)
}

func main() {
	// Create a slice of students
	students := []Student{
		{Name: "Harika", Age: 21, Marks: 92.5},
		{Name: "Hazel", Age: 22, Marks: 85.0},
		{Name: "Ellesia", Age: 20, Marks: 78.5},
	}

	// Call the Display method for each student
	fmt.Println("Student Details:")
	for _, student := range students {
		student.Display()
	}
}
