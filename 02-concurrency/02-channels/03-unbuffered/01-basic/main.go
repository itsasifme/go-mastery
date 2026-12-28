// Unbuffered channel: a receive waits until someone sends.
//
// main waits at <-ch until the goroutine sends, so no Sleep or WaitGroup
// is needed.
//
// Real use:
//   - wait for one result from a background task, like loading config
//     while the rest of startup runs.
//
// Run: go run ./02-concurrency/02-channels/03-unbuffered/01-basic
package main

import (
	"fmt"
	"time"
)

// workTime is how long produce works before it sends.
const workTime = time.Second

func main() {
	ch := make(chan int)

	go produce(ch)

	x := <-ch // blocks until produce sends, about workTime later
	fmt.Println(x)
}

// produce does some work, then sends the result.
// chan<- int means produce can only send on it (see channels/01-directional).
func produce(out chan<- int) {
	time.Sleep(workTime) // simulate work
	out <- 5
}
