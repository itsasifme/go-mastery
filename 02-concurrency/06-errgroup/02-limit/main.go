// Limit: run only a few jobs at a time with SetLimit.
//
// Photos need resizing.
//
// Problem: resizing uses a lot of memory. Resizing every photo at once can
// run out of it.
//
// Fix: after g.SetLimit, only maxParallel run at once. g.Go waits for a
// free slot before it starts the next job. The start times show the photos
// going in groups.
//
// Try: set maxParallel to the number of photos. Every photo starts at 0s.
//
// Note: this works like a semaphore (a limit on how many run at once),
// with error handling built in (see semaphore/01-channel).
//
// Real use:
//   - resizing uploaded images or videos without running out of memory.
//   - calling a partner API that allows only a few requests at once.
//
// Run: go run ./02-concurrency/06-errgroup/02-limit
package main

import (
	"fmt"
	"time"

	"golang.org/x/sync/errgroup"
)

const (
	resizeTime = 100 * time.Millisecond
	roundTo    = 10 * time.Millisecond
)

func main() {
	const maxParallel = 2

	photos := []string{"a.jpg", "b.jpg", "c.jpg", "d.jpg", "e.jpg", "f.jpg"}
	start := time.Now()

	var g errgroup.Group
	g.SetLimit(maxParallel)
	for _, photo := range photos {
		g.Go(func() error { return resize(photo, start) }) // waits here while every slot is busy
	}

	if err := g.Wait(); err != nil {
		fmt.Println("resize failed:", err)
		return
	}
	fmt.Println("all photos resized in", time.Since(start).Round(roundTo))
}

// resize pretends to resize one photo, and prints when it started.
func resize(photo string, start time.Time) error {
	fmt.Printf("%-6v start %s\n", time.Since(start).Round(roundTo), photo)
	time.Sleep(resizeTime)
	return nil
}
