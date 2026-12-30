// Token bucket: allow short bursts, but limit the average rate.
//
// A client sends a burst, pauses, then sends more.
//
// Problem: with no limit, one client can send as many requests as it
// likes. With 01-ticker, every call waits its turn, so a short burst is
// slowed down too.
//
// Fix: the bucket is a buffered channel of tokens. Each request takes one,
// or gets 429 if it's empty. refill adds one every refillEvery, until the
// bucket is full.
//
// Note: this only works inside one server. With 3 servers, a client gets
// 3 times the limit. Count in Redis, or in the API gateway.
//
// Real use:
//   - per-user limits in HTTP middleware: lim.Allow() from
//     golang.org/x/time/rate, and 429 when it says no.
//
// Run: go run ./02-concurrency/15-patterns/07-rate-limit/02-token-bucket
package main

import (
	"context"
	"fmt"
	"time"
)

// bucket holds up to burstSize tokens. A request needs one token.
type bucket struct {
	tokens chan struct{}
}

// newBucket returns a full bucket that holds size tokens.
func newBucket(size int) *bucket {
	b := &bucket{tokens: make(chan struct{}, size)}
	for range size {
		b.tokens <- struct{}{}
	}
	return b
}

// Allow takes a token if there is one. It never waits.
func (b *bucket) Allow() bool {
	select {
	case <-b.tokens:
		return true
	default:
		return false
	}
}

const (
	burstSize   = 3                      // how many requests a client may send at once
	refillEvery = 100 * time.Millisecond // one new token this often
)

func main() {
	const (
		firstBurst  = 6
		secondBurst = 3
		pause       = 250 * time.Millisecond // shorter than burstSize * refillEvery, so the bucket isn't full again
	)

	ctx, cancel := context.WithCancel(context.Background())
	b := newBucket(burstSize)

	done := make(chan struct{}) // refill -> main: "I'm finished"
	go refill(ctx, b, done)

	fmt.Println("burst 1:")
	handleBurst(b, firstBurst)

	time.Sleep(pause) // the client goes quiet for a while
	fmt.Println("burst 2, after a pause:")
	handleBurst(b, secondBurst)

	cancel()
	<-done // proves refill stopped too
}

// refill adds a token every refillEvery until ctx is done. A token that
// doesn't fit is thrown away, so the bucket never holds more than
// burstSize.
func refill(ctx context.Context, b *bucket, done chan<- struct{}) {
	defer close(done)

	ticker := time.NewTicker(refillEvery)
	defer ticker.Stop()

	added := 0
	for {
		select {
		case <-ticker.C:
			select {
			case b.tokens <- struct{}{}:
				added++
			default: // the bucket is full
			}
		case <-ctx.Done():
			fmt.Println("refill: stopped after adding", added, "tokens")
			return
		}
	}
}

// handleBurst handles count requests that arrive at the same time.
func handleBurst(b *bucket, count int) {
	for request := range count {
		if b.Allow() {
			fmt.Printf("  request %d: 200 OK\n", request+1)
			continue
		}
		fmt.Printf("  request %d: 429 Too Many Requests\n", request+1)
	}
}
