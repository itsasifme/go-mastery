// Result or timeout: wait for goroutine results, but give up in time.
//
// main starts a fast fetch and a slow fetch that share one ctx with a
// timeout.
//
// Problem: the slow fetch takes too long. Waiting for it hangs main, and
// once main gives up, nobody reads its result.
//
// Fix: main selects on the results and on ctx.Done(). The fast fetch
// finishes in time. The slow one is still working, so main gives up. fetch
// watches the same ctx, so it stops too. Its send also selects on
// ctx.Done(). So it never gets stuck sending a result nobody reads, even
// on an unbuffered channel (see select/07-nil-or-stop).
//
// Try: make timeout longer than slowTime. Now both fetches send data.
//
// Real use:
//   - a handler calls another service in the background and waits for
//     the answer. If it's too slow, the handler returns an error.
//
// Run: go run ./02-concurrency/04-context/02-timeout/02-result-or-timeout
package main

import (
	"context"
	"fmt"
	"time"
)

func main() {
	const (
		fetchCount = 2 // must match the number of "go fetch" lines below
		timeout    = 500 * time.Millisecond
		fastTime   = 200 * time.Millisecond // shorter than timeout: the result wins
		slowTime   = 2 * time.Second        // longer than timeout: the timeout wins
	)

	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	result := make(chan string) // fetches -> main: the data
	done := make(chan struct{}) // fetches -> main: "I'm finished"

	go fetch(ctx, "fast fetch", fastTime, result, done)
	go fetch(ctx, "slow fetch", slowTime, result, done)

	// Once ctx is done, Done() stays ready. So every answer that's still
	// missing takes the ctx.Done() case right away, one "gave up" each.
	for range fetchCount { // one answer per fetch: its data, or the timeout
		select {
		case r := <-result: // a fetch finished in time
			fmt.Println("main: got", r)
		case <-ctx.Done(): // the timeout fired before this result came
			fmt.Println("main: gave up:", ctx.Err())
		}
	}

	for range fetchCount {
		<-done // proves every fetch stopped too
	}
}

// fetch takes "needs" to get a result, unless ctx stops it first.
func fetch(ctx context.Context, name string, needs time.Duration,
	result chan<- string, done chan<- struct{}) {
	defer func() { done <- struct{}{} }() // send, not close: others share done

	select {
	case <-time.After(needs): // simulate slow work
	case <-ctx.Done(): // main gave up while we were working
		fmt.Println(name + ": cancelled, stopping")
		return
	}

	select {
	case result <- "data from " + name: // main is waiting: hand it over
	case <-ctx.Done(): // main already gave up: don't wait for it forever
	}
}
