// Bigger buffer: it only hides a deadlock, it doesn't fix it.
//
// Problem: sendThenRead sends every value, then reads them, in one
// goroutine. Once the buffer is full, the next send waits for a reader.
// But the read loop can't start until sending is done: deadlock.
//
// Fix: send from its own goroutine, so sending and reading run at the
// same time. Any buffer size works, even 0. Use the "fix:" line instead
// of the line above it.
//
// Try: change valueCount to bufferSize. It "works", and that's the trap.
//
// Real use:
//   - "fixing" a production hang by raising a buffer size. It passes
//     testing, then hangs again at peak traffic.
//
// Run: go run ./02-concurrency/02-channels/04-buffered/05-bigger-buffer
package main

import "fmt"

func main() {
	const (
		bufferSize = 10             // made bigger to "fix" a deadlock
		valueCount = bufferSize + 1 // one more value than fits
	)

	ch := make(chan int, bufferSize)

	sendThenRead(ch, valueCount)
	// sendWhileReading(ch, valueCount) // fix: use this instead
}

// sendThenRead sends everything first, then reads, all in one goroutine.
func sendThenRead(ch chan int, n int) {
	for i := range n {
		ch <- i // once the buffer is full, the next send waits for a reader...
	}
	close(ch) // no more values, so range can stop (see channels/02-closing)

	for v := range ch { // ...but the reader only starts after the loop above: deadlock
		fmt.Println("got", v)
	}
}

// sendWhileReading sends from its own goroutine while the caller reads.
func sendWhileReading(ch chan int, n int) {
	go worker(ch, n) // worker sends: runs at the same time as the loop below

	for v := range ch { // reader: starts right away, doesn't wait for worker
		fmt.Println("got", v)
	}
}

// worker sends n values, then closes the channel.
func worker(out chan<- int, n int) {
	for i := range n {
		out <- i // when the buffer is full, waits until the reader takes one
	}
	close(out) // see channels/02-closing
}
