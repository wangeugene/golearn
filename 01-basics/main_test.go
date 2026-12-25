package main

import "testing"

func TestSum(t *testing.T) {
	if got := sum([]int{2, 4, 6}); got != 12 {
		t.Fatalf("got %d, want 12", got)
	}
	if got := sum(nil); got != 0 {
		t.Fatalf("empty slice: got %d, want 0", got)
	}
}
