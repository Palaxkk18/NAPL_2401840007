package main

import "fmt"

func main() {

	students := []string{"Palak", "Sneha", "Hrishit"}

	fmt.Println("Initial Slice:", students)

	students = append(students, "Naman")
	fmt.Println("After Adding:", students)

	students = append(students[:1], students[2:]...)
	fmt.Println("After Removing Index 1:", students)

	students[1] = "Nishant"
	fmt.Println("After Updating Index 1:", students)

	marks := map[string]int{
		"Math":    85,
		"Finance": 90,
		"COA":     88,
	}

	fmt.Println("\nInitial Map:", marks)

	marks["Finance"] = 95
	fmt.Println("After Inserting Finance:", marks)

	delete(marks, "COA")
	fmt.Println("After Deleting COA:", marks)

	subject := "Math"
	mark, exists := marks[subject]

	if exists {
		fmt.Println("Lookup", subject+":", mark)
	} else {
		fmt.Println(subject, "not found")
	}

	fmt.Println("Final Map:", marks)
}
