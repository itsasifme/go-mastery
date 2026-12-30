// Cancellation: stop a goroutine with context.WithCancel.
//
// Problem: Go can't stop a goroutine for you. A worker that doesn't check
// for a stop signal runs forever.
//
// Fix: ctx.Done() is a channel that's closed when cancel is called, just
// like the stop channel in select/05-for-select. The worker selects on it,
// and ctx.Err() says why it stopped: "context canceled".
//
// Try: comment out the ctx.Done() case. The worker never stops, main waits
// on done forever, and you have to stop it with Ctrl+C.
//
// Real use:
//   - a user cancels a long export or upload, and the server stops the
//     work behind it.
//   - every net/http request has r.Context(), which is cancelled when the
//     client disconnects.
//
// Run: go run ./02-concurrency/04-context/01-cancellation/01-basic
package main

import (
	"context"
	"fmt"
	"time"
)

const (
	stepTime = 100 * time.Millisecond // how long one step of work takes
	runFor   = 350 * time.Millisecond // how long main lets worker run
)

func main() {
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{}) // worker -> main: "I'm finished"

	go worker(ctx, done)

	time.Sleep(runFor)
	cancel() // closes ctx.Done()
	<-done   // wait until worker really stopped
}

// worker does one step every stepTime until ctx is cancelled.
func worker(ctx context.Context, done chan<- struct{}) {
	defer close(done) // tells main we're finished, however we return

	for i := 1; ; i++ {
		select {
		case <-ctx.Done():
			fmt.Println("worker: stopped:", ctx.Err())
			return
		case <-time.After(stepTime):
			fmt.Println("worker: step", i)
		}
	}
}
