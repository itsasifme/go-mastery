// Lazy init: set something up on first use, only once.
//
// Opening a database pool is slow, so the app does it when the first
// request needs it, not at startup. Several requests need it at once.
//
// Problem: getDBNoOnce checks "pool == nil" and opens a pool if it's
// missing. Every request checks at the same moment, sees nil, and opens
// its own pool. The output shows several pools, and -race reports a data
// race on pool.
//
// Fix: getDB wraps openPool in once.Do. Only the first caller opens the
// pool. The others wait, then all get the same pool. Use the "fix:" line
// instead of the line above it.
//
// Note:
//   - the number after "pool" is the pool's ID, so you can see which
//     requests got the same pool. A real *sql.DB holds many connections
//     inside.
//   - once means once per program. Each server opens its own pool, which
//     is fine. For "once for the whole app", use a unique key in the
//     database.
//
// Real use:
//   - opening a sql.DB, a Redis client or an S3 client on first use.
//
// Run: go run ./02-concurrency/10-once/01-lazy-init
// Race check: go run -race ./02-concurrency/10-once/01-lazy-init
package main

import (
	"fmt"
	"sync"
	"sync/atomic"
	"time"
)

// dbPool stands in for a real connection pool like *sql.DB.
type dbPool struct {
	id int64
}

// openTime is how long opening the fake pool and checking it takes.
const openTime = 100 * time.Millisecond

var (
	dbOnce sync.Once
	pool   *dbPool      // set by openPool
	opened atomic.Int64 // how many pools were opened. Gives each its ID
)

func main() {
	const requestCount = 5

	var wg sync.WaitGroup
	wg.Add(requestCount)
	for id := range requestCount {
		go handle(id+1, &wg)
	}
	wg.Wait()

	fmt.Println("pools opened:", opened.Load())
}

// handle is a request that needs the database.
func handle(id int, wg *sync.WaitGroup) {
	defer wg.Done()
	db := getDBNoOnce() // problem: every request may open its own pool
	// db := getDB() // fix: only the first request opens the pool
	fmt.Printf("request %d: using pool %d\n", id, db.id)
}

// getDBNoOnce opens the pool if it's still nil. Two requests can both see
// nil before either one sets it.
func getDBNoOnce() *dbPool {
	if pool == nil {
		openPool()
	}
	return pool
}

// getDB returns the shared pool, opening it on the first call.
func getDB() *dbPool {
	// Do also makes openPool's write to pool visible here, so reading pool
	// below needs no lock.
	dbOnce.Do(openPool)
	return pool
}

// openPool pretends to open a connection pool and check it with Ping.
// With a real database, db, err := sql.Open(...) is fast and doesn't
// connect. db.PingContext(ctx) makes the first real connection.
func openPool() {
	fmt.Println("opening the database pool and checking it with Ping...")
	time.Sleep(openTime)
	pool = &dbPool{id: opened.Add(1)}
}
