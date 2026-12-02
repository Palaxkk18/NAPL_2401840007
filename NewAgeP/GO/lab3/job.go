package main

import (
	"fmt"
	"time"
)

func worker(id int, jobs <-chan int, results chan<- int) {
	for job := range jobs {
		fmt.Printf("Worker %d started Job %d\n", id, job)
		time.Sleep(time.Second)
		fmt.Printf("Worker %d finished Job %d\n", id, job)
		results <- job * 2
	}
}

func main() {
	jobs := make(chan int, 5)
	results := make(chan int, 5)
	go worker(1, jobs, results)
	go worker(2, jobs, results)

	for i := 1; i <= 5; i++ {
		jobs <- i
	}

	close(jobs)

	for i := 1; i <= 5; i++ {
		result := <-results
		fmt.Println("Result:", result)
	}
}
