// Drain queue: on SIGTERM, stop taking orders, but ship the ones taken.
//
// Kubernetes sends SIGTERM to stop a program. signal.NotifyContext turns
// it into a ctx. When ctx is done, intake stops and closes the queue, the
// workers ship what's left, and main exits. main sends itself SIGTERM
// after runFor. On Windows, press Ctrl+C instead.
//
// Problem: only Ctrl+C is caught. SIGTERM kills the program right away,
// and the orders it took are lost.
//
// Fix: catch syscall.SIGTERM too. Use the "fix:" line instead of the line
// above it.
//
// Note: compare with waitgroup/04-graceful-shutdown. There, workers stop
// after their current job. Here, they ship every order in the queue.
//
// Real use:
//   - any service in Kubernetes or Docker: catch SIGTERM, finish the work,
//     then exit.
//
// Run: go run ./02-concurrency/15-patterns/06-graceful-shutdown/01-drain-queue
package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"sync"
	"sync/atomic"
	"syscall"
	"time"
)

const (
	arriveEvery = 30 * time.Millisecond  // orders come in faster than one worker ships
	shipTime    = 100 * time.Millisecond // how long shipping one order takes
)

func main() {
	const (
		workerCount = 2
		queueSize   = 20                     // big enough that intake never waits
		runFor      = 300 * time.Millisecond // when main sends itself SIGTERM
	)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt) // problem: only Ctrl+C
	// ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM) // fix: SIGTERM too
	defer stop()

	queue := make(chan int, queueSize) // intake -> workers: order IDs
	go intake(ctx, queue)

	var shipped atomic.Int64
	var wg sync.WaitGroup
	for id := range workerCount {
		wg.Go(func() { ship(id+1, queue, &shipped) })
	}

	go terminateAfter(runFor)

	<-ctx.Done()
	stop() // a second Ctrl+C now kills the program right away
	fmt.Println("main: got a stop signal, shipping the orders already taken")

	wg.Wait()
	fmt.Println("main: shipped", shipped.Load(), "orders, exiting")
}

// intake takes a new order every arriveEvery until ctx is done. Then it
// closes queue, so the workers know no more orders are coming.
func intake(ctx context.Context, queue chan<- int) {
	defer close(queue)

	taken := 0
	for {
		select {
		case <-time.After(arriveEvery): // the next order arrives
			taken++
			queue <- taken
			fmt.Printf("intake: took order %d\n", taken)
		case <-ctx.Done():
			fmt.Println("intake: stopped taking orders after", taken)
			return
		}
	}
}

// ship ships orders until queue is closed and empty. It doesn't watch
// ctx: every order in the queue was already promised to a customer.
func ship(id int, queue <-chan int, shipped *atomic.Int64) {
	for order := range queue {
		time.Sleep(shipTime) // simulate shipping one order
		shipped.Add(1)
		fmt.Printf("worker %d: shipped order %d\n", id, order)
	}
}

// terminateAfter sends SIGTERM to this program after d, like Kubernetes
// does when it stops a pod.
func terminateAfter(d time.Duration) {
	time.Sleep(d)
	self, err := os.FindProcess(os.Getpid())
	if err != nil {
		fmt.Println("terminateAfter:", err)
		return
	}
	if err := self.Signal(syscall.SIGTERM); err != nil {
		fmt.Println("terminateAfter:", err)
	}
}
