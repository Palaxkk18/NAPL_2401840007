package main

import (
	"fmt"
)

func square(ch chan int, num int) {
	fmt.Println("Square goroutine started")
	result := num * num
	fmt.Println("Square goroutine completed")
	ch <- result
}
func cube(ch chan int, num int) {
	fmt.Println("Cube goroutine started")
	result := num * num * num
	fmt.Println("Cube goroutine completed")
	ch <- result
}
func fibannaci(ch chan int, num int) {
	fmt.Println("Fibonacci goroutine started")
	a, b := 0, 1
	for i := 0; i < num; i++ {
		a, b = b, a+b
	}
	fmt.Println("Fibonacci goroutine completed")
	ch <- a
}
func main() {
	squareCh := make(chan int)
	cubeCh := make(chan int)
	fibCh := make(chan int)
	var num int
	fmt.Print("Enter a number: ")
	fmt.Scan(&num)
	go square(squareCh, num)
	go cube(cubeCh, num)
	go fibannaci(fibCh, num)

	squareResult := <-squareCh
	cubeResult := <-cubeCh
	fibResult := <-fibCh

	fmt.Printf("Square: %d\n", squareResult)
	fmt.Printf("Cube: %d\n", cubeResult)
	fmt.Printf("Fibonacci: %d\n", fibResult)
}
