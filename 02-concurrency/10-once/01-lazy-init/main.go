// Lazy init: set something up on first use, only once.
//
// Opening a database pool is slow, so the app does it when the first
// request needs it, not at startup. Several requests call getDB at once.
// once.Do runs openPool only for the first caller. The others wait, then
// all get the same pool. Without Once, several might open their own pool.
//
// Note: "pool 1" in the output is the pool's ID, so every request got the
// same pool. A real *sql.DB holds many connections inside.
//
// Note: once means once per program. Each server opens its own pool, which
// is fine. For "once for the whole app", use a unique key in the database.
//
// Real use:
//   - opening a sql.DB, a Redis client or an S3 client on first use.
//
// Run: go run ./02-concurrency/10-once/01-lazy-init
package main

import (
	"fmt"
	"sync"
	"time"
)

// dbPool stands in for a real connection pool like *sql.DB.
type dbPool struct {
	id int
}

// openTime is how long opening the fake pool and checking it takes.
const openTime = 100 * time.Millisecond

var (
	dbOnce sync.Once
	pool   *dbPool // set by openPool, only once
)

func main() {
	const requestCount = 5

	var wg sync.WaitGroup
	wg.Add(requestCount)
	for id := range requestCount {
		go handle(id+1, &wg)
	}
	wg.Wait()
}

// handle is a request that needs the database.
func handle(id int, wg *sync.WaitGroup) {
	defer wg.Done()
	db := getDB()
	fmt.Printf("request %d: using pool %d\n", id, db.id)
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
	pool = &dbPool{id: 1}
}
