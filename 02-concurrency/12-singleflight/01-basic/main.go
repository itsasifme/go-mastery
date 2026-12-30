// Basic: many callers ask for the same thing, and the work runs once.
//
// A popular profile gets several requests at the same moment.
//
// Problem: each request loads the same profile from the database, so the
// same work runs once per request.
//
// Fix: each calls g.Do with the same key. The first runs loadProfile. The
// others wait for it and get its result. shared is true when the result
// went to more than one caller. Once the call ends, the key is free again.
// singleflight joins calls that happen at the same time. It isn't a cache.
//
// Note: this only works inside one server. Each server makes its own call.
// That's only extra work, so it's usually fine. If it must be one call for
// the whole app, use a Redis lock.
//
// Real use:
//   - a viral post gets many requests at once: one db.QueryRowContext
//     instead of hundreds.
//
// Run: go run ./02-concurrency/12-singleflight/01-basic
package main

import (
	"fmt"
	"sync"
	"time"

	"golang.org/x/sync/singleflight"
)

// loadTime is how long the fake database takes.
const loadTime = 100 * time.Millisecond

func main() {
	const requestCount = 5

	var g singleflight.Group

	var wg sync.WaitGroup
	wg.Add(requestCount)
	for id := range requestCount {
		go handle(id+1, "user:42", &g, &wg)
	}
	wg.Wait()
}

// handle is one request for a profile. Requests for the same key at the
// same time share one load.
func handle(id int, key string, g *singleflight.Group, wg *sync.WaitGroup) {
	defer wg.Done()

	v, err, shared := g.Do(key, func() (any, error) { return loadProfile(key) })
	if err != nil {
		fmt.Printf("request %d: %v\n", id, err)
		return
	}
	fmt.Printf("request %d: %s (shared=%v)\n", id, v.(string), shared)
}

// loadProfile pretends to read a profile from the database.
func loadProfile(key string) (string, error) {
	fmt.Println("loading", key, "from the database...")
	time.Sleep(loadTime)
	return "Asif, joined 2019", nil
}
