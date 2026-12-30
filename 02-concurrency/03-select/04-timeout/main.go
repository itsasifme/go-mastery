// Timeout: stop waiting after a fixed time with time.After.
//
// Problem: fetch takes longer than main wants to wait. A plain receive
// waits as long as fetch takes.
//
// Fix: time.After returns a channel that gets a value once the time is up.
// So select can wait on "the result" and "the deadline" at the same time.
//
// The result channel has a buffer of 1. When main gives up, fetch can
// still send its late result and exit, so it doesn't leak.
//
// Try: make timeout longer than fetchTime. Now the result wins.
//
// Note: real code usually uses context.WithTimeout instead, so the slow
// work can be cancelled too (see context/02-timeout/01-basic).
//
// Real use:
//   - call an external API with a time limit, and return an error to the
//     user instead of hanging.
//
// Run: go run ./02-concurrency/03-select/04-timeout
package main

import (
	"fmt"
	"time"
)

func main() {
	const (
		timeout   = 500 * time.Millisecond
		fetchTime = 2 * time.Second // longer than timeout, so the timeout wins
	)

	result := make(chan string, 1)

	go fetch(fetchTime, result)

	select {
	case r := <-result:
		fmt.Println("got:", r)
	case <-time.After(timeout):
		fmt.Println("timeout: gave up after", timeout)
	}
}

// fetch pretends to do slow work, then sends the result.
func fetch(delay time.Duration, out chan<- string) {
	time.Sleep(delay)
	out <- "data"
}
