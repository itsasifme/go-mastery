// Two mutexes: Lock only waits for the same mutex, not for the variable.
//
// Web handlers lock mu and app handlers lock appMu, before the same views++.
// A mutex only locks itself, so the two groups never wait for each other.
//
// Problem: views are lost, and "go run -race" reports a race.
//
// Fix: give one piece of data one mutex. Comment out the "problem" lines,
// then uncomment the "fix:" line.
//
// Try: in the fix, make countViews take "mu sync.Mutex" (no *) and pass mu.
// Each call locks its own copy. The race is back, and go vet warns.
//
// Note:
//   - compare with 01-race, where nothing locked. Here everything locks.
//     Keep the mutex inside a type, next to its field (see 02-safe-type).
//   - two servers are like these two mutexes: neither sees the other's
//     lock. For page views that's usually fine, because a metrics tool
//     adds up each server's count.
//
// Real use:
//   - a value receiver, like func (c counter) Inc(), copies the mutex.
//
// Run: go run ./02-concurrency/07-mutex/06-two-mutexes
// Race check: go run -race ./02-concurrency/07-mutex/06-two-mutexes
package main

import (
	"fmt"
	"sync"
)

// viewsPerHandler is how many views each goroutine counts.
const viewsPerHandler = 1000

func main() {
	const handlerCount = 50 // of each kind: web and app

	views := 0
	var mu sync.Mutex    // guards views
	var appMu sync.Mutex // problem: a second mutex for the same views

	var wg sync.WaitGroup
	wg.Add(2 * handlerCount) // web + app
	for range handlerCount {
		go countViews(&views, &mu, &wg)    // web handler
		go countViews(&views, &appMu, &wg) // problem: app handler locks a different mutex
		// go countViews(&views, &mu, &wg) // fix: app handler locks the same mu
	}
	wg.Wait()

	fmt.Println("expected", 2*handlerCount*viewsPerHandler)
	fmt.Println("got     ", views)
}

// countViews adds viewsPerHandler to the shared counter, locking mu each
// time. It only keeps out goroutines that lock the same mu.
func countViews(views *int, mu *sync.Mutex, wg *sync.WaitGroup) {
	defer wg.Done()

	for range viewsPerHandler {
		mu.Lock()
		*views++
		mu.Unlock()
	}
}
