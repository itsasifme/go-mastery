// Panic in a goroutine: it crashes the whole program.
//
// Problem: recover only works in the goroutine that panics. The recover
// in main never runs, and the program stops with "panic: boom".
//
// Fix: recover inside the goroutine. Uncomment the "fix:" line.
//
// Real use:
//   - one nil pointer in a background goroutine takes down the whole
//     server, including every other user's request.
//
// Run: go run ./02-concurrency/01-goroutines/04-panic
package main

import (
	"fmt"
	"time"
)

// waitTime is how long main waits, so the goroutine has time to panic.
const waitTime = time.Second

func main() {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println("main recovered:", r) // never runs: recover only works in the goroutine that panics
		}
	}()

	go worker()

	time.Sleep(waitTime) // hack: give the goroutine time to panic
}

// worker panics, and nothing in its own goroutine recovers it.
func worker() {
	// defer func() { fmt.Println("recovered:", recover()) }() // fix: recover in the same goroutine
	panic("boom")
}
