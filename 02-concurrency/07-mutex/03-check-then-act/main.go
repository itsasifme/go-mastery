// Check then act: a lock on each step isn't enough.
//
// A concert has one ticket left, and several buyers click "buy" at once.
// buyUnsafe checks Available, charges the card, then calls Take. Each step
// locks, but in between, other buyers see the same last ticket.
//
// Problem: more buyers get a ticket than there are tickets. "go run -race"
// finds nothing, because every access is locked. The bug is in the logic.
//
// Fix: check and take under one lock (TryReserve), then charge. Use the
// "fix:" line instead of the line above it.
//
// Note: for one number, atomic CompareAndSwap can check and take in one
// step (see atomic/04-compare-and-swap). This only works inside one
// server. With many servers, let the database check and take in one
// UPDATE with "WHERE left > 0".
//
// Real use:
//   - selling the last item in stock, or booking the last seat.
//   - "if not in cache, then add": one lock, or sync.Map's LoadOrStore
//     (see sync-map/02-load-or-store).
//
// Run: go run ./02-concurrency/07-mutex/03-check-then-act
// Race check: go run -race ./02-concurrency/07-mutex/03-check-then-act
package main

import (
	"fmt"
	"sync"
	"time"
)

// inventory counts tickets left. Every method locks, so it has no data race.
type inventory struct {
	mu   sync.Mutex // guards left
	left int
}

// Available reports how many tickets are left.
func (inv *inventory) Available() int {
	inv.mu.Lock()
	defer inv.mu.Unlock()
	return inv.left
}

// Take removes one ticket, without checking.
func (inv *inventory) Take() {
	inv.mu.Lock()
	defer inv.mu.Unlock()
	inv.left--
}

// TryReserve takes one ticket if there is one. The check and the change
// happen under the same lock.
func (inv *inventory) TryReserve() bool {
	inv.mu.Lock()
	defer inv.mu.Unlock()
	if inv.left == 0 {
		return false
	}
	inv.left--
	return true
}

// chargeTime is how long charging a card takes.
const chargeTime = 50 * time.Millisecond

func main() {
	const (
		tickets    = 1
		buyerCount = 5
	)

	inv := &inventory{left: tickets}

	var wg sync.WaitGroup
	wg.Add(buyerCount)
	for id := range buyerCount {
		go buyUnsafe(id+1, inv, &wg) // problem: check and take are two separate locks
		// go buySafe(id+1, inv, &wg) // fix: reserve first, then charge
	}
	wg.Wait()

	fmt.Println("tickets left:", inv.Available())
}

// buyUnsafe checks for a ticket, charges the card, then takes the ticket.
// Other buyers can pass the same check while the card is being charged.
func buyUnsafe(buyer int, inv *inventory, wg *sync.WaitGroup) {
	defer wg.Done()

	if inv.Available() == 0 {
		fmt.Println("buyer", buyer, "sold out")
		return
	}
	time.Sleep(chargeTime) // charge the card
	inv.Take()
	fmt.Println("buyer", buyer, "got a ticket")
}

// buySafe reserves the ticket first, then charges the card.
func buySafe(buyer int, inv *inventory, wg *sync.WaitGroup) {
	defer wg.Done()

	if !inv.TryReserve() {
		fmt.Println("buyer", buyer, "sold out")
		return
	}
	time.Sleep(chargeTime) // charge the card
	fmt.Println("buyer", buyer, "got a ticket")
}
