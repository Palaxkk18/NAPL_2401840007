package main

import "fmt"

func main() {
	for {
		var choice int

		fmt.Println("\nChoose an option:")
		fmt.Println("1. Integer operations")
		fmt.Println("2. Floating-point operations")
		fmt.Println("3. Exit")
		fmt.Print("Enter your choice: ")

		fmt.Scan(&choice)

		if choice == 1 {
			var a, b int

			fmt.Print("Enter first integer: ")
			fmt.Scan(&a)

			fmt.Print("Enter second integer: ")
			fmt.Scan(&b)

			fmt.Println("Addition:", a+b)
			fmt.Println("Subtraction:", a-b)
			fmt.Println("Multiplication:", a*b)

		} else if choice == 2 {
			var a, b float64

			fmt.Print("Enter first number: ")
			fmt.Scan(&a)

			fmt.Print("Enter second number: ")
			fmt.Scan(&b)

			fmt.Println("Addition:", a+b)
			fmt.Println("Subtraction:", a-b)
			fmt.Println("Multiplication:", a*b)

		} else if choice == 3 {
			fmt.Println("Program ended.")
			break

		} else {
			fmt.Println("Wrong choice! Please enter 1, 2, or 3.")
		}
	}
}
