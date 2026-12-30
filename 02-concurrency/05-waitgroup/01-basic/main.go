// WaitGroup: wait until a group of goroutines is finished.
//
// Problem: main doesn't wait for the goroutines it starts. When main
// returns, the program ends, so they may never print (see
// goroutines/01-basic).
//
// Fix: wg.Add says how many goroutines to wait for. Each one calls wg.Done
// when it ends. wg.Wait blocks main until the count is back to 0.
//
// Note: the print order can change between runs.
//
// Real use:
//   - call several services at once and wait for all of them (see
//     02-parallel-fetch).
//   - on shutdown, wait for running jobs to finish before exiting (see
//     04-graceful-shutdown).
//   - close a results channel after every worker is done (see
//     03-close-results).
//
// Run: go run ./02-concurrency/05-waitgroup/01-basic
package main

import (
	"fmt"
	"sync"
)

func main() {
	const goroutineCount = 2 // must match the number of "go" lines below

	var wg sync.WaitGroup
	wg.Add(goroutineCount)
	go helloWorld(&wg)
	go goodbye(&wg)
	wg.Wait()
}

// helloWorld prints a greeting, then tells wg it's done.
func helloWorld(wg *sync.WaitGroup) {
	defer wg.Done()
	fmt.Println("Hello World!")
}

// goodbye prints a goodbye, then tells wg it's done.
func goodbye(wg *sync.WaitGroup) {
	defer wg.Done()
	fmt.Println("Good Bye!")
}
