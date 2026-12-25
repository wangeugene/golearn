# 04 — HTTP APIs

Build a small HTTP service with Go's standard library, without a web framework.

~~~sh
go run ./04-backend
~~~

In another terminal, run:

~~~sh
curl -i http://127.0.0.1:8080/health
~~~

Expect a JSON response with status ok. Stop the server with Ctrl+C.

~~~sh
go test ./04-backend
~~~

Add a second endpoint and its test. Then explore request validation, context deadlines, persistence, and database transactions.
