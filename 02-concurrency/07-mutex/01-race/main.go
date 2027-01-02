// Race: many goroutines update one counter without a lock.
//
// A site counts page views. Each request runs in its own goroutine and does
// views++. That looks like one step, but it's three: read, add 1, write
// back. Two goroutines can read the same value, and one update is lost.
//
// Problem: the count is lower than expected, and it changes between runs.
// "go run -race" prints "WARNING: DATA RACE".
//
// Fix: lock a mutex around views++. Uncomment the two "fix:" lines.
//
// Note: this only works inside one server. Each server counts its own
// views. That's usually fine: a metrics tool like Prometheus adds up the
// counts from every server.
//
// Real use:
//   - a counter or map shared by HTTP handlers needs a lock. For a counter,
//     an atomic works too (see atomic/01-counter).
//   - run "go test -race" in CI to catch this early.
//
// Run: go run ./02-concurrency/07-mutex/01-race
// Race check: go run -race ./02-concurrency/07-mutex/01-race
package main

import (
	"fmt"
	"sync"
)

// viewsPerWorker is how many views each goroutine counts.
const viewsPerWorker = 1000

func main() {
	const workerCount = 100

	views := 0
	var mu sync.Mutex // guards views

	var wg sync.WaitGroup
	wg.Add(workerCount)
	for range workerCount {
		go countViews(&views, &mu, &wg)
	}
	wg.Wait()

	fmt.Println("expected", workerCount*viewsPerWorker)
	fmt.Println("got     ", views)
}

// countViews adds viewsPerWorker to the shared counter, one at a time.
func countViews(views *int, mu *sync.Mutex, wg *sync.WaitGroup) {
	defer wg.Done()

	for range viewsPerWorker {
		// mu.Lock() // fix:
		*views++ // read, add, write back: two goroutines can overwrite each other
		// mu.Unlock() // fix:
	}
}
