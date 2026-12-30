// Recover in a goroutine: catch a panic so the program keeps running.
//
// panic stops the function, like "throw". defer runs a function when the
// current one ends, even during a panic. recover, inside that deferred
// function, stops the panic, like "catch".
//
// Problem: a panic in one goroutine crashes the whole program, and recover
// only works in the same goroutine (see 04-panic).
//
// Fix: each job has its own defer and recover, so when one job panics, the
// other jobs and main keep going.
//
// Note: use recover as a safety net for bugs. For normal failures, return
// an error.
//
// Real use:
//   - net/http recovers a panic per request, so one broken handler doesn't
//     kill the server.
//   - job runners recover per job, log the stack trace, and move on.
//
// Run: go run ./02-concurrency/01-goroutines/05-recover
package main

import (
	"fmt"
	"time"
)

const (
	jobCount   = 3           // how many jobs main starts
	failingJob = 2           // the id of the job that panics
	waitTime   = time.Second // a hack: long enough for every job to finish
)

func main() {
	for i := range jobCount {
		go job(i)
	}

	time.Sleep(waitTime) // hack: wait for them (real fix: WaitGroup)
	fmt.Println("main still running")
}

// job does one job. It recovers its own panic, so a failing job doesn't
// stop the others.
func job(id int) {
	// 1. Register the "catch". It runs when job ends, panic or not.
	defer func() {
		// 3. recover stops the panic and returns its value (nil if no panic).
		if r := recover(); r != nil {
			fmt.Println("job", id, "recovered:", r)
		}
		// 4. job now returns normally, and the program keeps running.
	}()

	if id == failingJob {
		panic("something went wrong") // 2. job stops here and the deferred function runs
	}
	fmt.Println("job", id, "done") // never runs for the failing job
}
