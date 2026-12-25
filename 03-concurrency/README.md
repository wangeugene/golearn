# 03 — Concurrency

A goroutine runs a function concurrently. A channel lets goroutines exchange values.

~~~sh
go run ./03-concurrency
go test ./03-concurrency
go test -race ./03-concurrency
~~~

Predict when the channel receive can complete. Then try two goroutines sending results, and receive both results without depending on their order.

Next topics: buffered channels, sync.WaitGroup, sync.Mutex, select, context cancellation, and bounded worker pools.
