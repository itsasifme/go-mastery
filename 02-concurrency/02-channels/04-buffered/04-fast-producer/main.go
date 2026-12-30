// Fast producer: a buffer lets a fast sender run ahead of a slow receiver.
//
// Problem: with no buffer, the producer waits on every send until the slow
// receiver is free.
//
// Fix: a buffer lets it run ahead. The receiver takes 200ms per value, and
// the buffer holds 3:
//
//	0ms     sent 1      the receiver is already waiting, so 1 goes straight to it
//	0ms     sent 2-4    no receiver free, so 2, 3, 4 go into the buffer (now full)
//	200ms   got 1       the receiver finishes 1 and takes 2 from the buffer
//	200ms   sent 5      5 waited for a free slot. Now the producer is done.
//	1000ms  got 5       the receiver works through the rest, one every 200ms
//
// A buffer doesn't make the work faster. The producer just finishes early.
//
// Try: change bufferSize to 0. Now "sent" and "got" take turns.
//
// Real use:
//   - a logger buffers log lines, so handlers don't wait on slow disks.
//
// Run: go run ./02-concurrency/02-channels/04-buffered/04-fast-producer
package main

import (
	"fmt"
	"time"
)

// count is how many values are sent and received. Both loops use it, so
// the receiver never waits for a value that's never sent.
const count = 5

const (
	bufferSize = 3                      // produce can run this many values ahead of main
	workTime   = 200 * time.Millisecond // main's slow work for each value
)

func main() {
	ch := make(chan int, bufferSize)
	start := time.Now()

	go produce(ch, start)

	for range count {
		v := <-ch
		time.Sleep(workTime) // slow work
		fmt.Printf("%4dms got  %d\n", time.Since(start).Milliseconds(), v)
	}
}

// produce sends count values as fast as it can.
func produce(out chan<- int, start time.Time) {
	for i := range count {
		v := i + 1
		out <- v // only waits when the buffer is full
		fmt.Printf("%4dms sent %d\n", time.Since(start).Milliseconds(), v)
	}
}
