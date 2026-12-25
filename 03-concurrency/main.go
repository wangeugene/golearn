package main

import "fmt"

func double(n int) int {
	result := make(chan int)
	go func() {
		result <- n * 2
	}()
	return <-result
}

func main() {
	fmt.Println(double(21))
}
