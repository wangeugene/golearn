package main

import "testing"

func TestGreet(t *testing.T) {
	message, err := greet(Friendly{}, "Go")
	if err != nil || message != "Hello, Go!" {
		t.Fatalf("got %q, %v", message, err)
	}
	if _, err := greet(Friendly{}, " "); err == nil {
		t.Fatal("expected an error for a blank name")
	}
}
