// Basic: run several jobs at once and get the first error back.
//
// At startup, an app checks that the database, cache and queue are up.
// The checks run at the same time. The cache check fails.
//
// Problem: startWithWaitGroup runs each check with wg.Go. A WaitGroup
// can't return an error, so the cache's error is thrown away, and the app
// starts anyway.
//
// Fix: startWithErrgroup runs each check in g.Go. g.Wait waits for all of
// them, like a WaitGroup, and returns the first error. So the app doesn't
// start. main runs both, so you can compare.
//
// Try: change the cache's error to nil, and remove the "errors" import.
// Both start the app.
//
// Note: compare with waitgroup/02-parallel-fetch. To get errors out of a
// WaitGroup, you'd need your own error variable and a lock.
//
// Real use:
//   - startup checks like db.PingContext and a Redis PING, all at once.
//   - delete a user's files from several buckets, report the first error.
//
// Run: go run ./02-concurrency/06-errgroup/01-basic
package main

import (
	"errors"
	"fmt"
	"sync"
	"time"

	"golang.org/x/sync/errgroup"
)

// checkTime is how long one fake check takes.
const checkTime = 100 * time.Millisecond

func main() {
	services := map[string]error{ // service -> what its fake check returns
		"database": nil,
		"cache":    errors.New("connection refused"),
		"queue":    nil,
	}

	fmt.Println("problem, WaitGroup:")
	startWithWaitGroup(services)

	fmt.Println("fix, errgroup:")
	startWithErrgroup(services)
}

// startWithWaitGroup runs every check at once. A WaitGroup can't return
// an error, so a failed check is lost.
func startWithWaitGroup(services map[string]error) {
	var wg sync.WaitGroup
	for name, result := range services {
		wg.Go(func() { ping(name, result) }) // the error ping returns is thrown away
	}
	wg.Wait()
	fmt.Println("  all services ready, starting app")
}

// startWithErrgroup runs every check at once, and doesn't start the app
// if any check fails.
func startWithErrgroup(services map[string]error) {
	var g errgroup.Group
	for name, result := range services {
		g.Go(func() error { return ping(name, result) })
	}

	if err := g.Wait(); err != nil {
		fmt.Println("  startup failed:", err)
		return
	}
	fmt.Println("  all services ready, starting app")
}

// ping pretends to check one service. It returns result as the error.
func ping(name string, result error) error {
	time.Sleep(checkTime)
	if result != nil {
		return fmt.Errorf("%s: %w", name, result)
	}
	fmt.Println(" ", name, "ok")
	return nil
}
