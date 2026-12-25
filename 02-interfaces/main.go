package main

import (
	"errors"
	"fmt"
	"strings"
)

type Greeter interface {
	Greet(name string) string
}

type Friendly struct{}

func (Friendly) Greet(name string) string {
	return "Hello, " + name + "!"
}

func greet(g Greeter, name string) (string, error) {
	if strings.TrimSpace(name) == "" {
		return "", errors.New("name is required")
	}
	return g.Greet(name), nil
}

func main() {
	message, err := greet(Friendly{}, "Go")
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(message)
}
