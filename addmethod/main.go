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

// Method to update student marks
func (s *Student) UpdateMarks(newMarks float64) {
	s.Marks = newMarks
}

func main() {
	// Create a student
	student := Student{Name: "Harika", Age: 23, Marks: 92.5}

	// Display original details
	fmt.Println("Original Student Details:")
	student.Display()

	// Update marks
	student.UpdateMarks(97.0)

	// Display updated details
	fmt.Println("Updated Student Details:")
	student.Display()
}
