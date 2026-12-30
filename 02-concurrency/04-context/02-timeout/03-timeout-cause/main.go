// Timeout cause: say why a timeout happened with WithTimeoutCause.
//
// query reads rows until the timeout stops it. Then it prints how far it
// got and checks the cause with errors.Is.
//
// Problem: after a timeout, ctx.Err() is always "context deadline
// exceeded". Every timeout looks the same.
//
// Fix: WithTimeoutCause takes an error, and context.Cause(ctx) returns it
// once the time runs out.
//
// Try: call cancel() right after creating ctx. Cause becomes "context
// canceled", not errSlowDB.
//
// Note: the cancel function it returns takes no cause.
//
// Real use:
//   - logs that say "database too slow" instead of the same "deadline
//     exceeded" for every timeout.
//   - a clear error for the user, like 504 for a slow upstream.
//
// Run: go run ./02-concurrency/04-context/02-timeout/03-timeout-cause
package main

import (
	"context"
	"errors"
	"fmt"
	"time"
)

const (
	dbTimeout = 500 * time.Millisecond
	rowTime   = 100 * time.Millisecond // how long one row takes to read
	totalRows = 20                     // the whole query needs totalRows * rowTime
)

// errSlowDB is why the timeout stops query. context.Cause returns it.
var errSlowDB = fmt.Errorf("database took longer than %v", dbTimeout)

func main() {
	ctx, cancel := context.WithTimeoutCause(context.Background(), dbTimeout, errSlowDB)
	defer cancel()

	done := make(chan struct{}) // query -> main: "I'm finished"

	go query(ctx, done)

	<-done // wait until query stopped
}

// query reads rows one by one until it has them all, or ctx stops it.
func query(ctx context.Context, done chan<- struct{}) {
	defer close(done) // tells main we're finished, however we return

	for rows := range totalRows { // rows is how many were read so far
		select {
		case <-time.After(rowTime): // simulate reading one row
		case <-ctx.Done(): // the timeout fired first
			fmt.Println("query: read", rows, "of", totalRows, "rows")
			fmt.Println("Err:  ", ctx.Err())          // the same for every timeout
			fmt.Println("Cause:", context.Cause(ctx)) // which timeout it was
			fmt.Println("slow DB:", errors.Is(context.Cause(ctx), errSlowDB))
			return
		}
	}

	fmt.Println("query: read all", totalRows, "rows")
}
