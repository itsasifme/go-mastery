// Channel conversion: give each side of one channel only the access it needs.
//
// sendData gets ch as send-only (chan<- int), and readData as
// receive-only (<-chan int). Part 1 converts by hand. sendCh and readCh
// aren't copies. They print the same address as ch. Part 2 lets Go
// convert for you when ch is passed in. Real code does this.
//
// Try: uncomment a "compile error" line. go build stops with an error.
//
// Real use:
//   - producers and consumers declared as func(out chan<- T) and
//     func(in <-chan T). Each side can only do its own job.
//   - a constructor that returns only the receive side, like a file
//     watcher returning <-chan Event.
//
// Run: go run ./02-concurrency/02-channels/01-directional/04-conversion
package main

import "fmt"

// count is how many values sendData sends and readData reads.
const count = 3

func main() {
	// Part 1: convert by hand.
	ch := make(chan int)
	sendCh := (chan<- int)(ch) // send-only view of ch
	readCh := (<-chan int)(ch) // receive-only view of the same ch
	fmt.Printf("same channel: %p %p %p\n", ch, sendCh, readCh)

	go sendData(sendCh)
	readData(readCh)

	// Part 2: let Go convert for you.
	fmt.Println("--- automatic conversion")
	go sendData(ch) // chan int -> chan<- int, automatic
	readData(ch)    // chan int -> <-chan int, automatic
}

// sendData can only send on out.
func sendData(out chan<- int) {
	for i := range count {
		out <- i + 1
	}
	// <-out // compile error: can't receive from a send-only channel
}

// readData can only receive from in.
func readData(in <-chan int) {
	for range count {
		fmt.Println("got", <-in)
	}
	// in <- 1 // compile error: can't send to a receive-only channel
}
