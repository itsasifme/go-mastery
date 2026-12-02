// Slow subscriber: one slow subscriber holds up everyone.
//
// The same hub as 01-broadcast, but each subscriber has a small buffer.
// Email is fast, and analytics is slow. Each prints how late it got each
// price change.
//
// Problem: Publish waits while analytics' buffer is full, so email falls
// behind too.
//
// Fix: PublishOrDrop skips a full subscriber, and counts the miss. Email
// stays on time. Use the "fix:" line instead of the line above it.
//
// Note: this is the drop choice from backpressure/02-drop, made for each
// subscriber.
//
// Real use:
//   - a WebSocket hub, where one slow client must not hold up the rest.
//
// Run: go run ./02-concurrency/15-patterns/08-pub-sub/02-slow-subscriber
package main

import (
	"fmt"
	"sync"
	"time"
)

// event is one price change. changed is when the price changed.
type event struct {
	id      int
	changed time.Time
}

// subscriber is one subscriber's channel, and how many events it missed.
type subscriber struct {
	name   string
	ch     chan event
	missed int
}

// hub sends each published event to every subscriber.
type hub struct {
	mu   sync.Mutex
	subs []*subscriber
}

// Subscribe adds a subscriber with a buffer of bufferSize events, and
// returns its channel.
func (h *hub) Subscribe(name string) <-chan event {
	h.mu.Lock()
	defer h.mu.Unlock()
	s := &subscriber{name: name, ch: make(chan event, bufferSize)}
	h.subs = append(h.subs, s)
	return s.ch
}

// Publish sends e to every subscriber. It waits while a subscriber's
// buffer is full.
func (h *hub) Publish(e event) {
	h.mu.Lock()
	defer h.mu.Unlock()
	for _, s := range h.subs {
		s.ch <- e
	}
}

// PublishOrDrop sends e to every subscriber that has room. It never
// waits. A subscriber with a full buffer misses e.
func (h *hub) PublishOrDrop(e event) {
	h.mu.Lock()
	defer h.mu.Unlock()
	for _, s := range h.subs {
		select {
		case s.ch <- e:
		default:
			s.missed++
		}
	}
}

// Close closes every subscriber's channel. Call it after the last
// Publish.
func (h *hub) Close() {
	h.mu.Lock()
	defer h.mu.Unlock()
	for _, s := range h.subs {
		close(s.ch)
	}
}

// PrintMissed prints how many events each subscriber missed.
func (h *hub) PrintMissed() {
	h.mu.Lock()
	defer h.mu.Unlock()
	for _, s := range h.subs {
		fmt.Printf("%s missed %d events\n", s.name, s.missed)
	}
}

const (
	bufferSize    = 2                      // events each subscriber can fall behind
	publishEvery  = 20 * time.Millisecond  // a new price this often
	emailTime     = 5 * time.Millisecond   // email keeps up easily
	analyticsTime = 100 * time.Millisecond // analytics can't keep up
	roundTo       = 10 * time.Millisecond
)

func main() {
	const eventCount = 10

	var h hub

	var wg sync.WaitGroup
	emailEvents := h.Subscribe("email")
	wg.Go(func() { handleEvents("email", emailTime, emailEvents) })
	analyticsEvents := h.Subscribe("analytics")
	wg.Go(func() { handleEvents("analytics", analyticsTime, analyticsEvents) })

	start := time.Now()
	for id := range eventCount {
		e := event{id: id + 1, changed: start.Add(time.Duration(id+1) * publishEvery)}
		// Wait for the next price change. If the hub is behind, don't wait.
		time.Sleep(time.Until(e.changed))

		h.Publish(e) // problem: waits for the slowest subscriber
		// h.PublishOrDrop(e) // fix: never wait. A full subscriber misses the event
	}
	h.Close()
	wg.Wait()
	h.PrintMissed()
}

// handleEvents handles events until its channel is closed. Each one takes
// handleTime.
func handleEvents(name string, handleTime time.Duration, events <-chan event) {
	for e := range events {
		late := time.Since(e.changed).Round(roundTo)
		fmt.Printf("  %-9s got event %2d, %v after the price changed\n", name, e.id, late)
		time.Sleep(handleTime) // simulate handling the event
	}
}
