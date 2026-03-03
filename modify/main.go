package main

import "fmt"

// Define a Student struct
type Student struct {
	Name  string
	Age   int
	Marks float64
}

// Function to modify a student's details using a pointer
func updateStudent(s *Student, newName string, newAge int, newMarks float64) {
	s.Name = newName
	s.Age = newAge
	s.Marks = newMarks
}

func main() {
	// Create a Student
	student := Student{Name: "Harika", Age: 23, Marks: 92.5}

	fmt.Println("Before update:")
	fmt.Printf("Name: %s, Age: %d, Marks: %.2f\n", student.Name, student.Age, student.Marks)

	// Pass pointer to the function to modify the student
	updateStudent(&student, "Hazel", 22, 85.0)

	fmt.Println("After update:")
	fmt.Printf("Name: %s, Age: %d, Marks: %.2f\n", student.Name, student.Age, student.Marks)
}
