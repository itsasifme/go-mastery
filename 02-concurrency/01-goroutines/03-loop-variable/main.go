// Loop variable: since Go 1.22, each loop round gets its own variable.
//
// The first loop declares i in the for line, so each goroutine gets its
// own i. The second loop uses shared from outside the loop, so all
// goroutines share it and print wrong numbers. Before Go 1.22, the first
// loop worked like that too.
//
// Problem: the second loop is also a data race. go run -race reports it.
//
// Fix: pass the value in as an argument, so each goroutine gets a copy.
// Use the "fix:" line instead of the goroutine above it.
//
// Note: an atomic.Int64 quiets -race, but the numbers are still wrong
// (see atomic/05-late-read).
//
// Real use:
//   - one goroutine per item. Older code passes the item as an argument.
//
// Run: go run ./02-concurrency/01-goroutines/03-loop-variable
// Race check: go run -race ./02-concurrency/01-goroutines/03-loop-variable
package main

import (
	"fmt"
	"time"
)

const (
	count    = 3           // goroutines per loop
	waitTime = time.Second // a hack: long enough for each loop's goroutines to print
)

func main() {
	for i := 0; i < count; i++ {
		go func() {
			fmt.Println("new:", i) // own i: copied from the last round, then i++
		}()
	}
	time.Sleep(waitTime) // hack: wait for them

	// Declared outside the loop: one variable, reused every round.
	// This is how "for i := ..." worked before Go 1.22.
	var shared int
	for shared = 0; shared < count; shared++ {
		go func() {
			fmt.Println("old:", shared) // same variable, usually count by the time it prints
		}()
		// go func(n int) { fmt.Println("fixed:", n) }(shared) // fix: pass a copy
	}
	time.Sleep(waitTime)
}
