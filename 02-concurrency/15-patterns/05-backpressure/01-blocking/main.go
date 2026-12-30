// Blocking: a small buffer makes the fast side wait for the slow side.
//
// An app writes log lines much faster than the shipper can send them.
//
// Problem: with no limit between them, the waiting lines pile up in memory
// without end.
//
// Fix: a buffer of bufferSize lines sits between them. Once it's full,
// each write waits until the shipper takes a line out. The app slows down
// to the shipper's speed. That push back is called backpressure. The
// "waited" column shows it.
//
// Try: set bufferSize to logCount. The app never waits, but every line
// must fit in memory. With no limit, memory would grow without end.
//
// Note: see channels/04-buffered/04-fast-producer for how a full buffer
// blocks. This one waits. Compare with 02-drop and 03-reject.
//
// Real use:
//   - a log or metrics shipper that must never lose data.
//   - a job queue with a size limit, between an HTTP handler and workers.
//
// Run: go run ./02-concurrency/15-patterns/05-backpressure/01-blocking
package main

import (
	"fmt"
	"time"
)

const (
	logCount = 8
	shipTime = 50 * time.Millisecond // the shipper is slow
	roundTo  = 10 * time.Millisecond
)

func main() {
	const bufferSize = 3

	logs := make(chan string, bufferSize) // app -> shipper
	done := make(chan struct{})           // shipper -> main: "I'm finished"

	go ship(logs, done)
	writeLogs(logs) // main plays the app
	<-done
}

// writeLogs writes logCount lines as fast as it can, and prints how long
// each write had to wait. Then it closes logs.
func writeLogs(logs chan<- string) {
	defer close(logs)
	for i := range logCount {
		start := time.Now()
		logs <- fmt.Sprintf("line %d", i+1) // blocks while the buffer is full
		fmt.Printf("app:     wrote line %d (waited %v)\n", i+1, time.Since(start).Round(roundTo))
	}
}

// ship sends each line to the fake log server, until logs is closed.
func ship(logs <-chan string, done chan<- struct{}) {
	defer close(done)
	for line := range logs {
		time.Sleep(shipTime) // simulate the network call
		fmt.Println("shipper: sent", line)
	}
}
