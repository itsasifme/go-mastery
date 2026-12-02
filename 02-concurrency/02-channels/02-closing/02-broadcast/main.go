// Broadcast: closing a channel wakes every goroutine waiting on it.
//
// Every worker waits on <-stop. main closes stop once, and they all wake
// up. A receive from a closed channel never waits. That's why later
// examples use close(done) to say "I'm finished".
//
// Note: these workers only wait. To keep working and still listen for
// stop, a worker needs select (see select/05-for-select).
//
// Try: replace close(stop) with stop <- struct{}{}. A send reaches only
// one worker. The others wait forever, and the program deadlocks.
//
// Real use:
//   - graceful shutdown: on SIGTERM, close one stop channel and every
//     worker stops. ctx.Done() is a channel that gets closed the same way.
//
// Run: go run ./02-concurrency/02-channels/02-closing/02-broadcast
package main

import "fmt"

func main() {
	const workerCount = 3

	stop := make(chan struct{}) // main -> workers: "please stop"
	done := make(chan struct{}) // workers -> main: "I'm finished"

	for id := range workerCount {
		go worker(id, stop, done)
	}

	close(stop) // one close wakes every worker

	for range workerCount {
		<-done // one per worker
	}
}

// worker waits for the stop signal, then reports that it stopped.
func worker(id int, stop <-chan struct{}, done chan<- struct{}) {
	defer func() { done <- struct{}{} }() // send, not close: others share done

	<-stop // wait for the signal
	fmt.Println("worker", id, "stopped")
}
