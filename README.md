# golearn

Small, hands-on Go exercises. Start with the basics, then build toward concurrent backend services.

## Learning path

| Stage | Topics | First experiment |
| --- | --- | --- |
| [01 — Basics](01-basics/) | Variables, functions, loops, slices, maps, structs | Sum a slice |
| [02 — Interfaces](02-interfaces/) | Methods, interfaces, explicit errors, tests | Swap one implementation for another |
| [03 — Concurrency](03-concurrency/) | Goroutines, channels, synchronization, cancellation | Pass a result through a channel |
| [04 — Backend](04-backend/) | HTTP, JSON, testing, databases | Build a health endpoint |

## Follow this course in order

Work through one small concept at a time. The links below are free, official Go resources. Use the exercises in this repository to make each concept concrete.

### 01 — Language basics

- [ ] [Getting started with Go](https://go.dev/doc/tutorial/getting-started): learn the run command and the purpose of a module.
- [ ] [Tour: Basics](https://go.dev/tour/basics/1): functions, variables, types, and multiple results; continue through flow control and data structures.
- [ ] [Create a module](https://go.dev/doc/tutorial/create-module): follow the sequence covering slices, maps, errors, and tests. Follow it in a separate scratch folder; this repository already has a module.
- [ ] Complete [the basics experiment](01-basics/README.md). Write a maximum function and test empty and negative inputs.

### 02 — Methods, interfaces, and errors

- [ ] [Tour: Methods and interfaces](https://go.dev/tour/methods/1): understand receivers, small interfaces, and implicit implementation.
- [ ] [Effective Go](https://go.dev/doc/effective_go): skim the core idioms as questions arise. This older guide does not cover newer features such as modules and generics.
- [ ] Complete [the interface experiment](02-interfaces/README.md). Add another Greeter without modifying the existing implementation.

### 03 — Concurrency

- [ ] [Tour: Concurrency](https://go.dev/tour/concurrency/1): start with goroutines and channels, then learn select and mutexes.
- [ ] [Data race detector](https://go.dev/doc/articles/race_detector): learn what a race looks like and how to reproduce one safely.
- [ ] Complete [the concurrency experiment](03-concurrency/README.md). Add two workers and receive their results; later introduce a bounded worker pool.

### 04 — Backend development

- [ ] [Working with JSON](https://go.dev/doc/tutorial/json): encode and decode structured data.
- [ ] [net/http](https://pkg.go.dev/net/http): use the standard library for requests, routing, handlers, and servers.
- [ ] Complete [the HTTP experiment](04-backend/README.md). Add an endpoint and an HTTP handler test.
- [ ] [Relational database tutorial](https://go.dev/doc/tutorial/database-access): add persistence after the HTTP service works.
- [ ] Optional: [RESTful API with Gin](https://go.dev/doc/tutorial/web-service-gin) after understanding net/http.

**First session (15 minutes):** read the first few Tour basics lessons, predict what the sum example prints, run it, then change one input and test the result. Stop when you can explain it clearly; do not rush through the entire course.

## Run the examples

Requires Go 1.22 or newer. All starter examples use only the standard library.

~~~sh
go run ./01-basics
go run ./02-interfaces
go run ./03-concurrency
go run ./04-backend
~~~

The last command starts a local HTTP server; stop it with Ctrl+C.

Run all tests:

~~~sh
go test ./...
~~~

## Practice routine

1. Predict what a small example will do.
2. Run it.
3. Change one thing and write a test for the change.
4. Explain why it works in your own words.

Use one module for the repository and a separate folder for each later exercise. Keep examples short; avoid adding a framework until there is a concrete reason.

## Learning comments (Q&A)

When a line puzzles you, put your original question or guess above the relevant code. Keep it unchanged when reviewing; add a short answer below it.

```go
// Q: Does := infer the type?
//
// A: Yes. It declares a variable and infers its type.
count := 0
```

Use `// Q:` for your own notes, `// A:` for reviewed explanations, and `//` as a visual separator. Leave an empty line between separate Q&A pairs. Keep answers short and use a concrete example when helpful. If a question is unanswered, leave the `A:` line out until review.

Official resources: [A Tour of Go](https://go.dev/tour/) and [Go tutorials](https://go.dev/doc/tutorial/).
