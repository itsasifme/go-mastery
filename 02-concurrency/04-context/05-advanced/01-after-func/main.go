// AfterFunc: run a function when a context is done.
//
// readMessages handles the messages already there. Then conn.Read waits,
// because no more come.
//
// Problem: some blocking calls don't take a ctx, like Read on an
// old-style connection. A timeout on ctx doesn't wake them.
//
// Fix: context.AfterFunc runs c.Close once ctx times out. Closing the
// connection makes Read return, so the loop stops on time anyway.
//
// stop cancels the hook if it hasn't run yet, like when the work finishes
// first.
//
// Real use:
//   - close a net.Conn when the request is cancelled, so a blocked Read or
//     Write returns.
//   - wake goroutines that wait on a sync.Cond, which has no ctx support.
//
// Run: go run ./02-concurrency/04-context/05-advanced/01-after-func
package main

import (
	"context"
	"fmt"
	"time"
)

// conn stands in for a connection whose Read doesn't take a ctx.
type conn struct {
	data chan string
}

// Read waits for data. ok is false once the connection is closed.
func (c *conn) Read() (msg string, ok bool) {
	msg, ok = <-c.data
	return msg, ok
}

// Close closes the connection, which unblocks Read.
func (c *conn) Close() {
	fmt.Println("conn: closed")
	close(c.data)
}

func main() {
	const timeout = 300 * time.Millisecond // after this, the connection gets closed

	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	messages := []string{"hello", "how are you?"}
	c := &conn{data: make(chan string, len(messages))} // room for the messages already received
	for _, m := range messages {
		c.data <- m
	}

	// c.Close is a method value: a func that remembers c, so AfterFunc can
	// call it later with no arguments.
	stop := context.AfterFunc(ctx, c.Close) // close the connection when ctx is done
	defer stop()

	done := make(chan struct{}) // readMessages -> main: "I'm finished"

	go readMessages(ctx, c, done)

	<-done // wait until the read loop stopped
}

// readMessages handles each message until the connection is closed.
func readMessages(ctx context.Context, c *conn, done chan<- struct{}) {
	defer close(done) // tells main we're finished, however we return

	for {
		msg, ok := c.Read() // blocks when no message is waiting, and Read doesn't know about ctx
		if !ok {
			fmt.Println("read loop: stopped because:", ctx.Err())
			return
		}
		fmt.Println("read loop: got", msg)
	}
}
