// Request ID: carry request data down the call chain with context values.
//
// main runs requests at the same time, like net/http does.
//
// Problem: every log line needs the request ID. Passing it as a parameter
// means adding it to every function on the way down.
//
// Fix: each request puts its own ID in its ctx once. logf reads it from
// ctx, so no function needs a new parameter. The log lines mix, but each
// shows the right ID.
//
// The key is a private type, requestIDKey, not a plain string. No other
// package can make the same key, so nobody can overwrite your value.
//
// Try: call logf with context.Background(). It prints "no-id".
//
// Note: the user ID is still a normal parameter. Values are only for data
// about the request, never for inputs a function needs.
//
// Real use:
//   - a request ID or trace ID in every log line.
//   - middleware that checks the login and stores the user in ctx.
//
// Run: go run ./02-concurrency/04-context/04-values/01-request-id
package main

import (
	"context"
	"fmt"
	"time"
)

// requestIDKey is the context key for the request ID.
type requestIDKey struct{}

// queryTime is how long loadUser's database call takes.
const queryTime = 50 * time.Millisecond

func main() {
	const requestCount = 2 // must match the number of "go handleRequest" lines below

	done := make(chan struct{}) // requests -> main: "I'm finished"

	go handleRequest(context.WithValue(context.Background(), requestIDKey{}, "req-42"), 7, done)
	go handleRequest(context.WithValue(context.Background(), requestIDKey{}, "req-43"), 9, done)

	for range requestCount {
		<-done // wait for every request
	}
}

// handleRequest stands in for an HTTP handler.
func handleRequest(ctx context.Context, userID int, done chan<- struct{}) {
	defer func() { done <- struct{}{} }() // send, not close: others share done

	logf(ctx, "handling request")
	loadUser(ctx, userID)
	logf(ctx, "sending response")
}

// loadUser stands in for a database call.
func loadUser(ctx context.Context, userID int) {
	logf(ctx, "loading user %d", userID)
	time.Sleep(queryTime) // simulate the query, so the two requests overlap
}

// logf prints a formatted message with the request ID from ctx.
func logf(ctx context.Context, format string, args ...any) {
	id, ok := ctx.Value(requestIDKey{}).(string)
	if !ok {
		id = "no-id"
	}
	fmt.Printf("[%s] %s\n", id, fmt.Sprintf(format, args...))
}
