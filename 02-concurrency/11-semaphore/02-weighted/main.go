// Weighted: jobs that take different amounts of a shared limit.
//
// A video server has a memory budget. A clip needs a little, a movie needs
// more, and a 4K movie needs all of it.
//
// Problem: a channel semaphore (see 01-channel) gives every job exactly
// one slot, no matter how much memory it needs.
//
// Fix: semaphore.Weighted lets each job take the units it needs. Acquire
// blocks until there's room. Release gives the units back.
//
// main asks for units in loop order, so that's the start order you see.
// When many goroutines wait, Weighted serves them in the order they asked.
// So a big job isn't passed by small ones, and never waits forever.
//
// Real use:
//   - limiting the total memory used by image or video jobs.
//
// Run: go run ./02-concurrency/11-semaphore/02-weighted
package main

import (
	"context"
	"fmt"
	"sync"
	"time"

	"golang.org/x/sync/semaphore"
)

// job is one video to transcode and the memory units it needs.
type job struct {
	name  string
	units int64
}

const (
	memoryBudget = 4                      // total units the server can use at once
	timePerUnit  = 100 * time.Millisecond // bigger jobs take longer
	roundTo      = 10 * time.Millisecond
)

func main() {
	jobs := []job{
		{"clip-1", 1},
		{"movie-1", 3},
		{"clip-2", 1},
		{"4k-movie", memoryBudget},
		{"clip-3", 1},
	}

	sem := semaphore.NewWeighted(memoryBudget)
	ctx := context.Background()
	start := time.Now()

	var wg sync.WaitGroup
	wg.Add(len(jobs))
	for _, j := range jobs {
		if err := sem.Acquire(ctx, j.units); err != nil { // blocks until j.units are free
			fmt.Println("acquire:", err)
			wg.Done()
			continue
		}
		go transcode(j, start, sem, &wg)
	}
	wg.Wait()

	fmt.Println("all videos done in", time.Since(start).Round(roundTo))
}

// transcode pretends to convert one video, then gives its units back.
func transcode(j job, start time.Time, sem *semaphore.Weighted, wg *sync.WaitGroup) {
	defer wg.Done()
	defer sem.Release(j.units)

	fmt.Printf("%-6v start %-8s (%d units)\n", time.Since(start).Round(roundTo), j.name, j.units)
	time.Sleep(time.Duration(j.units) * timePerUnit)
}
