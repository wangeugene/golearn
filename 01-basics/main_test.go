package main

// Q: is this from built-in go runtime or dependency?
//
// A: testing is a package in Go's standard library, not an external dependency.
// It comes with Go; no separate installation is needed.
import "testing"

// Q: What does `*testing.T` type mean?, is this testing type from the go built-in testing module?
//
// A: Yes. T is a type defined in the testing package. * means a pointer to a T.
// go test supplies t, which lets the test report failures and log messages.
func TestSum(t *testing.T) {
	// Q: what does `got` variable name stand for? got the result?
	//
	// A: Exactly. got is the actual result, not a Go keyword. want usually means the expected result.
	//    The short declaration before the semicolon belongs to this if statement.
	if got := sum([]int{2, 4, 6}); got != 12 {
		// Q: Why does the method `.Fatallf` do?
		//
		// A: The method is Fatalf. It reports a formatted error, marks this test as failed,
		//    and stops this test immediately. %d is replaced with the integer got.
		//    Other tests can still run. Errorf reports failure without stopping the test.
		t.Fatalf("got %d, want 12", got)
	}
	if got := sum(nil); got != 0 {
		t.Fatalf("empty slice: got %d, want 0", got)
	}
}
