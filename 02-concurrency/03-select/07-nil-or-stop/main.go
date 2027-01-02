// Nil or stop: read several channels until all close, or stop early.
//
// readUntilDone reads a and b and sets each one to nil once it's closed
// (see 06-nil-channel). It also quits early when stop closes (see
// 05-for-select). Here b is slow, so stop closes before b is done.
//
// Problem: after stop, nobody reads b. A plain send in produce would wait
// forever and leak (see channels/03-unbuffered/05-leak).
//
// Fix: produce watches stop too, and gives up its send.
//
// Try: comment out "close(stop)". The loop ends by itself once b closes.
// Or replace the select in produce with a plain "out <- v". b's producer
// gets stuck, main waits on done forever, and Go reports a deadlock.
//
// Real use:
//   - a consumer reading several queues that must stop on shutdown
//     (SIGTERM or ctx.Done()), even if the queues aren't empty yet.
//
// Run: go run ./02-concurrency/03-select/07-nil-or-stop
package main

import (
	"fmt"
	"time"
)

func main() {
	const (
		producerCount = 2                      // must match the number of "go produce" lines below
		slowDelay     = 100 * time.Millisecond // b's producer waits this long before each value
		stopTime      = 250 * time.Millisecond // stop comes before b is done
	)

	a := make(chan int)
	b := make(chan int)
	stop := make(chan struct{}) // stopAfter -> everyone: "please stop"
	done := make(chan struct{}) // producers -> main: "I'm finished"

	go produce([]int{1, 2, 3}, 0, a, stop, done)
	go produce([]int{10, 20, 30, 40, 50}, slowDelay, b, stop, done)

	go stopAfter(stopTime, stop)

	readUntilDone(a, b, stop)

	for range producerCount {
		<-done // one per producer: proves none is stuck
	}
	fmt.Println("producers finished")
}

// stopAfter waits for d, then closes stop. One close reaches the reader
// and both producers.
func stopAfter(d time.Duration, stop chan<- struct{}) {
	time.Sleep(d)
	close(stop)
}

// produce sends each value after a delay, then closes the channel.
// It stops early if stop is closed.
func produce(values []int, delay time.Duration, out chan<- int,
	stop <-chan struct{}, done chan<- struct{}) {
	// Defers run in reverse order: close(out) first, then the done send.
	// The other way round, this send would wait for main, while main is
	// still reading out and waiting for it to close.
	defer func() { done <- struct{}{} }() // send, not close: others share done
	defer close(out)

	for _, v := range values {
		time.Sleep(delay)
		select {
		case out <- v:
		case <-stop:
			return // reader is gone: don't wait for it forever
		}
	}
}

// readUntilDone prints values from a and b until both are closed, or until
// stop is closed.
func readUntilDone(a, b <-chan int, stop <-chan struct{}) {
	for a != nil || b != nil {
		select {
		case v, ok := <-a:
			if !ok {
				a = nil // closed: never pick this case again
				fmt.Println("a closed")
				continue
			}
			fmt.Println("a:", v)
		case v, ok := <-b:
			if !ok {
				b = nil
				fmt.Println("b closed")
				continue
			}
			fmt.Println("b:", v)
		case <-stop:
			fmt.Println("told to stop")
			return // stop early, even if b isn't done
		}
	}
	fmt.Println("both closed")
}
