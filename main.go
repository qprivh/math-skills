package main

import (
	"fmt"
	"log"
	"os"
``
	"math-skills/stats"
)

func main() {
	if len(os.Args) != 2 {
		log.Fatal("Usage: go run main.go <data.txt>")
	}

	numbers, err := stats.ReadFile(os.Args[1])
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("Average: %d\n", stats.Average(numbers))
	fmt.Printf("Median: %d\n", stats.Median(numbers))
	fmt.Printf("Variance: %d\n", stats.Variance(numbers))
	fmt.Printf("Standard Deviation: %d\n", stats.StandardDeviation(numbers))
}
