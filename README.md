# golearn

Small, hands-on Go exercises. Start with the basics, then build toward concurrent backend services.

## Learning path

| Stage | Topics | First experiment |
| --- | --- | --- |
| [01 — Basics](01-basics/) | Variables, functions, loops, slices, maps, structs | Sum a slice |
| [02 — Interfaces](02-interfaces/) | Methods, interfaces, explicit errors, tests | Swap one implementation for another |
| [03 — Concurrency](03-concurrency/) | Goroutines, channels, synchronization, cancellation | Pass a result through a channel |
| [04 — Backend](04-backend/) | HTTP, JSON, testing, databases | Build a health endpoint |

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

Official resources: [A Tour of Go](https://go.dev/tour/) and [Go tutorials](https://go.dev/doc/tutorial/).
