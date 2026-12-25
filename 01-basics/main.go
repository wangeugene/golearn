package main

// a package for standard output
import "fmt"

func sum(numbers []int) int {
	// Q: := infer type from value
	//
	// A: Correct. := declares a new local variable and infers its type.
	//    Here total is an int. Later, total = 10 assigns a new value.
	total := 0

	// Q: _ I guess it should be index placeholder here, I don't understand what its use here?
	//
	// A: Correct. _ is the blank identifier: it discards the index.
	//    Use for index, number := range numbers if you also need the index (0, 1, 2).

	// Q: range is used for sorting?
	//
	// A: No. range iterates over the slice in index order, giving index and value.
	//    Here number becomes 2, then 4, then 6, similar to Java's enhanced for loop.

	// Q: Why do we need _ and keyword range here?
	//
	// A: range numbers gives us pairs of index and value: (0, 2), (1, 4), (2, 6).
	//    We only need the values to calculate the sum, so _ discards the index.
	//    If we wrote for number := range numbers, number would be the index (0, 1, 2), not the value.
	//    range is a convenient alternative to an index-based for loop.

	for _, number := range numbers {
		total += number
	}
	return total
}

func main() {
	numbers := []int{2, 4, 6}
	fmt.Println(sum(numbers))
}
