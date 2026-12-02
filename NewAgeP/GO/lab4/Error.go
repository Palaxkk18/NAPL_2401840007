package main

import (
	"fmt"
	"math"
)

func Divide(a, b float64) (float64, error) {
	if b == 0 {
		return 0, fmt.Errorf("division by zero is not allowed")
	}
	return a / b, nil
}

func SquareRoot(n float64) (float64, error) {
	if n < 0 {
		return 0, fmt.Errorf("negative number cannot have a real square root")
	}
	return math.Sqrt(n), nil
}

func Greet(name string) (string, error) {
	if name == "" {
		return "", fmt.Errorf("name cannot be empty")
	}
	return "Hello, " + name, nil
}

func main() {
	result, err := Divide(10, 2)
	if err != nil {
		fmt.Println("Error:", err)
	} else {
		fmt.Println("Division:", result)
	}

	root, err := SquareRoot(-9)
	if err != nil {
		fmt.Println("Error:", err)
	} else {
		fmt.Println("Square Root:", root)
	}

	message, err := Greet("")
	if err != nil {
		fmt.Println("Error:", err)
	} else {
		fmt.Println(message)
	}
}
