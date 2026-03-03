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

// Method to check if student has passed
func (s Student) HasPassed() bool {
	return s.Marks >= 40
}

// Method to get grade based on marks
func (s Student) Grade() string {
	switch {
	case s.Marks >= 90:
		return "A"
	case s.Marks >= 80:
		return "B"
	case s.Marks >= 70:
		return "C"
	case s.Marks >= 50:
		return "D"
	case s.Marks >= 40:
		return "E"
	default:
		return "F"
	}
}

func main() {
	// Create a slice of students
	students := []Student{
		{Name: "Harika", Age: 23, Marks: 92.5},
		{Name: "Hazel", Age: 22, Marks: 35.0},
		{Name: "Ellesia", Age: 20, Marks: 78.5},
	}

	// Display student details, pass/fail status, and grade
	for _, student := range students {
		student.Display()
		if student.HasPassed() {
			fmt.Println("Status: Passed")
		} else {
			fmt.Println("Status: Failed")
		}
		fmt.Println("Grade:", student.Grade())
		fmt.Println()
	}
}
