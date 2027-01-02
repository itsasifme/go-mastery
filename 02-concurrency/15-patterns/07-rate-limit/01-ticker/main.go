// Ticker: stay under a partner API's rate limit.
//
// An SMS provider allows one call per minGap, and rejects faster ones with
// 429. A few workers send the same messages.
//
// Problem: with no limit, the workers call as fast as they can, and the
// provider rejects almost every message.
//
// Fix: each worker waits for a tick from one shared ticker before each
// call. Each tick goes to one worker, so together they make one call per
// tick, and every message is sent. main runs both, so you can compare.
//
// Note: this only works inside one server. With 3 servers, you call 3
// times as often. For a limit on your whole account, count in Redis.
//
// Real use:
//   - calling SMS, email or payment APIs. In production, use
//     golang.org/x/time/rate: rate.NewLimiter, then lim.Wait(ctx).
//
// Run: go run ./02-concurrency/15-patterns/07-rate-limit/01-ticker
package main

import (
	"errors"
	"fmt"
	"sync"
	"sync/atomic"
	"time"
)

// provider is a fake SMS API with a rate limit. It's safe to use from
// many goroutines.
type provider struct {
	mu   sync.Mutex
	last time.Time // when the last accepted call came in
}

// Send accepts the call if at least minGap has passed since the last
// accepted one. Otherwise it returns errTooMany.
func (p *provider) Send(msg int) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	if !p.last.IsZero() && time.Since(p.last) < minGap {
		return errTooMany
	}
	p.last = time.Now()
	return nil
}

const (
	minGap   = 80 * time.Millisecond  // the provider's limit: one call per minGap
	interval = 100 * time.Millisecond // our limit: a bit slower than the provider's
	roundTo  = 10 * time.Millisecond
)

// errTooMany is the provider's "429 Too Many Requests".
var errTooMany = errors.New("429 too many requests")

func main() {
	fmt.Println("problem, no limit:", sendAll(nil))

	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	fmt.Println("fix, with ticker: ", sendAll(ticker.C))
}

// sendAll sends every message through a pool of workers, and says how
// many the provider took. A nil limit means the workers don't wait.
func sendAll(limit <-chan time.Time) string {
	const (
		messageCount = 10
		workerCount  = 3
	)

	messages := make(chan int, messageCount) // main -> workers: message IDs
	for id := range messageCount {
		messages <- id + 1
	}
	close(messages)

	var p provider
	var sent, rejected atomic.Int64
	start := time.Now()

	var wg sync.WaitGroup
	for range workerCount {
		wg.Go(func() { deliver(&p, messages, limit, &sent, &rejected) })
	}
	wg.Wait()

	return fmt.Sprintf("sent %d, rejected %d, took %v",
		sent.Load(), rejected.Load(), time.Since(start).Round(roundTo))
}

// deliver sends messages until the queue is empty. If limit isn't nil, it
// waits for a tick before each call.
func deliver(p *provider, messages <-chan int, limit <-chan time.Time,
	sent, rejected *atomic.Int64) {
	for msg := range messages {
		if limit != nil {
			<-limit // wait for our turn. Each tick lets one call through
		}
		if err := p.Send(msg); err != nil {
			rejected.Add(1)
			continue
		}
		sent.Add(1)
	}
}
