// With context: stop the whole pool early.
//
// A newsletter goes out through a pool of workers, with a time budget.
//
// Problem: a plain pool (see 01-basic) runs until jobs is empty, even
// after the time is up.
//
// Fix: when ctx is done, queueEmails stops adding emails, and each worker
// stops after its current email. Each worker reports how far it got. Both
// sides watch ctx.Done() in a select, so nobody blocks on a send forever.
//
// queueEmails also closes emails, so both select cases can be ready. Each
// worker then prints "stopped" or "no more emails". Both mean it stopped.
//
// Real use:
//   - a batch job that stops on Ctrl+C with signal.NotifyContext.
//   - a pool per request that stops when r.Context() is done.
//
// Run: go run ./02-concurrency/15-patterns/03-worker-pool/02-with-context
package main

import (
	"context"
	"fmt"
	"sync"
	"time"
)

// sendTime is how long sending one fake email takes.
const sendTime = 50 * time.Millisecond

func main() {
	const (
		workerCount     = 3
		subscriberCount = 100
		budget          = 300 * time.Millisecond // not enough time for every email
	)

	ctx, cancel := context.WithTimeout(context.Background(), budget)
	defer cancel()

	emails := make(chan int) // queueEmails -> workers: subscriber IDs

	go queueEmails(ctx, subscriberCount, emails)

	var wg sync.WaitGroup
	wg.Add(workerCount)
	for id := range workerCount {
		go worker(ctx, id+1, emails, &wg)
	}
	wg.Wait()

	fmt.Println("main: stopped:", ctx.Err())
}

// queueEmails sends subscriber IDs until they run out or ctx is done.
func queueEmails(ctx context.Context, count int, emails chan<- int) {
	defer close(emails)
	for id := range count {
		select {
		case emails <- id + 1:
		case <-ctx.Done():
			fmt.Printf("queue: stopped with %d of %d emails queued\n", id, count)
			return
		}
	}
}

// worker sends emails until emails is closed or ctx is done.
func worker(ctx context.Context, id int, emails <-chan int, wg *sync.WaitGroup) {
	defer wg.Done()

	sent, last := 0, 0 // last is the last subscriber emailed
	for {
		select {
		case subscriber, ok := <-emails:
			if !ok {
				fmt.Printf("worker %d: no more emails, sent %d, last subscriber %d\n",
					id, sent, last)
				return
			}
			time.Sleep(sendTime) // simulate sending one email. A started email always finishes
			sent, last = sent+1, subscriber
		case <-ctx.Done():
			fmt.Printf("worker %d: stopped, sent %d, last subscriber %d\n", id, sent, last)
			return
		}
	}
}
