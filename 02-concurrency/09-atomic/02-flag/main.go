// Flag: turn a feature on and off while workers keep running.
//
// Workers process jobs in a loop, and main turns maintenance mode on and
// off.
//
// Problem: a plain bool that main writes and workers read is a data race.
//
// Fix: use atomic.Bool. Before each job, workers check paused with Load.
// main flips it with Store. Workers skip jobs while paused, and pick up
// again right after.
//
// Note:
//   - stopping uses ctx, because it happens once and every worker must
//     notice. paused flips back and forth, and that's what atomic.Bool is
//     good at. A ctx can't do it. Once canceled, it stays canceled.
//   - this only works inside one server. An admin endpoint flips the flag
//     only on the server it hits. For every server, keep the flag in Redis
//     or the database, and have each server read it.
//
// Real use:
//   - a "maintenance mode" switch that an admin endpoint flips.
//   - a ready flag that a /healthz handler reads.
//
// Run: go run ./02-concurrency/09-atomic/02-flag
// Race check: go run -race ./02-concurrency/09-atomic/02-flag
package main

import (
	"context"
	"fmt"
	"sync"
	"sync/atomic"
	"time"
)

// jobTime is how long one fake job takes.
const jobTime = 20 * time.Millisecond

func main() {
	const (
		workerCount = 2
		phaseTime   = 200 * time.Millisecond // how long each phase (on, paused, on) lasts
	)

	var paused atomic.Bool                                  // main -> workers: "skip jobs for now"
	ctx, cancel := context.WithCancel(context.Background()) // cancel tells every worker to stop

	var wg sync.WaitGroup
	wg.Add(workerCount)
	for id := range workerCount {
		go worker(ctx, id+1, &paused, &wg)
	}

	time.Sleep(phaseTime)
	fmt.Println("main: maintenance mode on")
	paused.Store(true)

	time.Sleep(phaseTime)
	fmt.Println("main: maintenance mode off")
	paused.Store(false)

	time.Sleep(phaseTime)
	cancel()
	wg.Wait()
}

// worker processes a job every jobTime, or skips it while paused is true,
// until ctx is canceled.
func worker(ctx context.Context, id int, paused *atomic.Bool, wg *sync.WaitGroup) {
	defer wg.Done()

	processed, skipped := 0, 0
	for {
		select {
		case <-time.After(jobTime):
			if paused.Load() {
				skipped++
				continue
			}
			processed++ // simulate one job
		case <-ctx.Done():
			fmt.Printf("worker %d: %d processed, %d skipped\n", id, processed, skipped)
			return
		}
	}
}
