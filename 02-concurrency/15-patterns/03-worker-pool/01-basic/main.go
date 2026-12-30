// Basic: a fixed number of workers share a queue of jobs.
//
// An upload service makes thumbnails.
//
// Problem: one goroutine per image means a burst of uploads starts
// thousands of goroutines at once.
//
// Fix: images go into the jobs channel. workerCount workers take them one
// at a time and send a result. Even with many images, only workerCount run
// at once. queueImages closes jobs, and closeWhenDone closes results (see
// waitgroup/03-close-results).
//
// It's fan-out (see fan-out/01-basic) and fan-in (see fan-in/01-merge)
// put together, with a fixed number of workers.
//
// Try: set workerCount to 1. One worker does every job, and it takes
// longer.
//
// Real use:
//   - resizing images or sending emails with a set number of workers. A
//     burst of work doesn't start thousands of goroutines.
//   - a queue consumer (SQS, RabbitMQ, Kafka) with N workers.
//
// Run: go run ./02-concurrency/15-patterns/03-worker-pool/01-basic
package main

import (
	"fmt"
	"sync"
	"time"
)

// result says which worker made which thumbnail.
type result struct {
	image  string
	worker int
}

const (
	thumbTime = 100 * time.Millisecond
	roundTo   = 10 * time.Millisecond
)

func main() {
	const workerCount = 3

	images := []string{"cat.jpg", "dog.jpg", "sun.png", "sea.png", "car.jpg", "map.png"}
	start := time.Now()

	jobs := make(chan string)    // queueImages -> workers
	results := make(chan result) // workers -> main

	go queueImages(images, jobs)

	var wg sync.WaitGroup
	wg.Add(workerCount)
	for id := range workerCount {
		go worker(id+1, jobs, results, &wg)
	}

	go closeWhenDone(&wg, results)

	for r := range results {
		fmt.Printf("worker %d made a thumbnail of %s\n", r.worker, r.image)
	}
	fmt.Println("all thumbnails done in", time.Since(start).Round(roundTo))
}

// queueImages sends every image to jobs, then closes it.
func queueImages(images []string, jobs chan<- string) {
	defer close(jobs)
	for _, img := range images {
		jobs <- img
	}
}

// worker makes thumbnails until jobs is closed.
func worker(id int, jobs <-chan string, results chan<- result, wg *sync.WaitGroup) {
	defer wg.Done()
	for img := range jobs {
		time.Sleep(thumbTime) // simulate making the thumbnail
		results <- result{image: img, worker: id}
	}
}

// closeWhenDone waits for every worker, then closes results.
func closeWhenDone(wg *sync.WaitGroup, results chan<- result) {
	wg.Wait()
	close(results)
}
