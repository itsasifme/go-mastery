// Broadcast: every subscriber gets its own copy of every event.
//
// Email, stock and analytics all need every event.
//
// Problem: with one shared channel (see fan-out/01-basic), each event goes
// to only one reader.
//
// Fix: each subscribes to a hub, and gets its own channel. Publish sends
// each event into every channel. Close closes them all, so each
// subscriber's range loop ends.
//
// Note: this only works inside one server. Between services, use Redis
// pub/sub, NATS or Kafka.
//
// Real use:
//   - a chat or WebSocket hub that sends each message to every client.
//
// Run: go run ./02-concurrency/15-patterns/08-pub-sub/01-broadcast
package main

import (
	"fmt"
	"sync"
	"time"
)

// hub sends each published event to every subscriber.
type hub struct {
	mu   sync.Mutex
	subs []chan string
}

// Subscribe adds a subscriber and returns its own channel of events.
func (h *hub) Subscribe() <-chan string {
	h.mu.Lock()
	defer h.mu.Unlock()
	ch := make(chan string)
	h.subs = append(h.subs, ch)
	return ch
}

// Publish sends event to every subscriber, one after another. It waits
// until each one takes it.
func (h *hub) Publish(event string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	for _, ch := range h.subs {
		ch <- event
	}
}

// Close closes every subscriber's channel. Call it after the last
// Publish.
func (h *hub) Close() {
	h.mu.Lock()
	defer h.mu.Unlock()
	for _, ch := range h.subs {
		close(ch)
	}
	h.subs = nil
}

// handleTime is how long a subscriber takes to handle one event.
const handleTime = 10 * time.Millisecond

func main() {
	var h hub

	var wg sync.WaitGroup
	for _, name := range []string{"email", "stock", "analytics"} {
		events := h.Subscribe()
		wg.Go(func() { handleEvents(name, events) })
	}

	for _, event := range []string{"order 7 paid", "order 8 paid", "order 7 shipped"} {
		fmt.Println("publish:", event)
		h.Publish(event)
	}
	h.Close()
	wg.Wait()
}

// handleEvents handles events until its channel is closed.
func handleEvents(name string, events <-chan string) {
	handled := 0
	for event := range events {
		time.Sleep(handleTime) // simulate the work, like sending an email
		handled++
		fmt.Printf("  %-9s got %q\n", name, event)
	}
	fmt.Printf("%s: handled %d events\n", name, handled)
}
