# 02 — Interfaces and errors

A Go type implements an interface by providing its methods. Unlike Java, it does not need an explicit implements declaration.

~~~sh
go run ./02-interfaces
go test ./02-interfaces
~~~

Add another Greeter implementation and swap it into the greet function. Add a test that checks the new result. Notice that callers check errors explicitly.

Next topics: pointer receivers, wrapping errors, and table-driven tests.
