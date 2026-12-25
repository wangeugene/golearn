package main

import "fmt"

func sum(numbers []int) int {
	total := 0
	for _, number := range numbers {
		total += number
	}
	return total
}

func main() {
	numbers := []int{2, 4, 6}
	fmt.Println(sum(numbers))
}
