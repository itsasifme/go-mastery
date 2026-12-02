// WithoutCancel: keep the values, but not the cancellation.
//
// A request ctx is cancelled as soon as the request ends. The handler
// starts writeAudit in the background, then the request ends right away.
//
// Problem: writeAudit uses the request ctx. It's cancelled with the
// request, and the audit record is lost.
//
// Fix: give it context.WithoutCancel(ctx). It keeps values like the
// request ID, but the parent can't cancel it. Use the "fix:" line instead
// of the line above it.
//
// Note: a WithoutCancel ctx has no deadline either. Add your own WithTimeout,
// so the work can't run forever.
//
// Real use:
//   - write an audit log or send an email after the response is sent.
//
// Run: go run ./02-concurrency/04-context/05-advanced/02-without-cancel
package main

import (
	"context"
	"fmt"
	"time"
)

// requestIDKey is the context key for the request ID
// (see context/04-values/01-request-id).
type requestIDKey struct{}

// auditTime is how long saving one audit record takes.
const auditTime = 200 * time.Millisecond

func main() {
	base := context.WithValue(context.Background(), requestIDKey{}, "req-42")
	ctx, cancel := context.WithCancel(base)
	done := make(chan struct{}) // writeAudit -> main: "I'm finished"

	go writeAudit(ctx, done) // problem
	// go writeAudit(context.WithoutCancel(ctx), done) // fix: detach from the request

	cancel() // the request ends right away
	<-done   // wait until writeAudit saved or lost the record
}

// writeAudit takes auditTime to save an audit record, unless ctx stops it.
func writeAudit(ctx context.Context, done chan<- struct{}) {
	defer close(done) // tells main we're finished, however we return

	select {
	case <-time.After(auditTime): // simulate saving the record
		fmt.Println("audit saved for", ctx.Value(requestIDKey{}))
	case <-ctx.Done():
		fmt.Println("audit lost:", ctx.Err())
	}
}
