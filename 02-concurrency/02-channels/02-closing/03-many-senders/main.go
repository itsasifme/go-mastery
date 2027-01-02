// Many senders: only one goroutine may close a shared channel.
//
// Each worker sends a value on ch, then closes it.
//
// Problem: the first worker to finish closes ch while another may still
// use it. The program panics with "close of closed channel" or "send on
// closed channel". go run -race also reports the data race.
//
// Fix: workers only send, then signal done. One separate goroutine waits
// for every worker, then closes ch once. Comment out the line marked
// "problem", then uncomment the "fix:" line.
//
// Real use:
//   - a worker pool sending results to one channel. Later, sync.WaitGroup
//     does the counting (see waitgroup/03-close-results).
//
// Run: go run ./02-concurrency/02-channels/02-closing/03-many-senders
// Race check: go run -race ./02-concurrency/02-channels/02-closing/03-many-senders
package main

import (
	"fmt"
	"time"
)

func main() {
	const (
		workerCount = 2
		panicWait   = 100 * time.Millisecond // time for the other worker to panic
	)

	ch := make(chan int)                     // workers -> main: the values
	done := make(chan struct{}, workerCount) // workers -> closeWhenDone: "I'm finished"
	// done has room for every worker, so the send in worker's defer never
	// blocks. Without it, a panicking worker would get stuck in its defer,
	// and the panic would never show.

	for id := range workerCount {
		go worker(id, ch, done)
	}

	// go closeWhenDone(ch, done, workerCount) // fix: one closer, after all workers are done

	for v := range ch {
		fmt.Println("got", v)
	}

	time.Sleep(panicWait) // hack: give the other worker time to panic before main exits
}

// worker sends one value, closes the channel, then says it's finished.
func worker(id int, out chan<- int, done chan<- struct{}) {
	defer func() { done <- struct{}{} }() // send, not close: others share done

	out <- id
	close(out) // problem: every worker closes, but only one close is allowed
}

// closeWhenDone waits for one done signal from each worker, then closes
// the channel once.
func closeWhenDone(out chan<- int, done <-chan struct{}, workerCount int) {
	for range workerCount {
		<-done
	}
	close(out)
}
