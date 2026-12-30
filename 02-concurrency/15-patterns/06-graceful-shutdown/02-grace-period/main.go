// Grace period: after SIGTERM, wait for running jobs, but not forever.
//
// main sends itself SIGTERM after runFor. On Windows, press Ctrl+C
// instead.
//
// Problem: Kubernetes waits 30 seconds after SIGTERM, then kills the
// program. If main waits for a long encode to finish, it's killed halfway,
// and its progress is lost.
//
// Fix: main waits up to gracePeriod, then cancels workCtx. Encodes still
// running stop and save their progress. SIGTERM only ends stopCtx, so a
// short encode still finishes.
//
// Try: set gracePeriod longer than movieSteps * stepTime. Both videos
// finish.
//
// Note: compare with 01-drain-queue. There, every job was short, so main
// could wait for all of them.
//
// Real use:
//   - srv.Shutdown(ctx) with a timeout, and long jobs that save progress.
//
// Run: go run ./02-concurrency/15-patterns/06-graceful-shutdown/02-grace-period
package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"
)

// video is one encode job. steps is how many steps of work it takes.
type video struct {
	name  string
	steps int
}

// stepTime is how long one step of encoding takes.
const stepTime = 20 * time.Millisecond

func main() {
	const (
		clipSteps   = 10                     // finishes inside the grace period
		movieSteps  = 50                     // doesn't
		runFor      = 100 * time.Millisecond // when main sends itself SIGTERM
		gracePeriod = 300 * time.Millisecond // how long main waits after SIGTERM
	)

	stopCtx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	// workCtx isn't made from stopCtx, so SIGTERM doesn't end it. Only
	// cancelWork does, when the grace period runs out.
	workCtx, cancelWork := context.WithCancel(context.Background())
	defer cancelWork()

	videos := []video{{"clip.mp4", clipSteps}, {"movie.mp4", movieSteps}}

	var wg sync.WaitGroup
	for _, v := range videos {
		wg.Go(func() { encode(workCtx, v) })
	}

	go terminateAfter(runFor)

	<-stopCtx.Done()
	stop() // a second Ctrl+C now kills the program right away
	fmt.Println("main: got a stop signal, waiting up to", gracePeriod)

	allDone := make(chan struct{}) // waitAll -> main: "every encode returned"
	go waitAll(&wg, allDone)

	select {
	case <-allDone:
		fmt.Println("main: every encode finished")
	case <-time.After(gracePeriod):
		fmt.Println("main: grace period is over, stopping the encodes")
		cancelWork()
		<-allDone // proves every encode stopped and saved its progress
	}
	fmt.Println("main: exiting")
}

// encode encodes v one step at a time. If ctx is done first, it stops
// and saves how far it got.
func encode(ctx context.Context, v video) {
	for step := range v.steps {
		select {
		case <-time.After(stepTime): // simulate one step of encoding
		case <-ctx.Done():
			fmt.Printf("encode %s: stopped at %d%%, progress saved\n", v.name, step*100/v.steps)
			return
		}
	}
	fmt.Printf("encode %s: finished\n", v.name)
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

// waitAll closes done when every goroutine in wg has returned, so main
// can wait for wg in a select.
func waitAll(wg *sync.WaitGroup, done chan<- struct{}) {
	defer close(done)
	wg.Wait()
}
