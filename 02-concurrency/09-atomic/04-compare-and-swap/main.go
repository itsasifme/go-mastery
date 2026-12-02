// Compare and swap: take one from a limited stock, without going below zero.
//
// Many users claim a few coupons at once. claimUnsafe checks, saves, then
// takes one with Add(-1). Each step is atomic, but they're separate.
//
// Problem: while some users save, others pass the same check. Too many get
// a coupon, and left goes below zero. "go run -race" finds nothing.
//
// Fix: takeOne calls CompareAndSwap(n, n-1): "set it to n-1, only if it's
// still n". If that fails, it tries again, up to maxTries. claimSafe takes
// first, then saves. Use the "fix:" line instead of the line above it.
//
// Note: compare with mutex/03-check-then-act. This only works inside one
// server. With many servers, use the database UPDATE shown there.
//
// Real use:
//   - limited coupons, free trial slots, or "first 100 users" offers.
//
// Run: go run ./02-concurrency/09-atomic/04-compare-and-swap
// Race check: go run -race ./02-concurrency/09-atomic/04-compare-and-swap
package main

import (
	"errors"
	"fmt"
	"sync"
	"sync/atomic"
	"time"
)

const (
	saveTime = 10 * time.Millisecond // how long saving a coupon to a user's account takes
	maxTries = 100                   // swaps a user may lose in a row before giving up
)

var (
	errSoldOut = errors.New("sold out")
	errBusy    = errors.New("too busy, try again") // lost maxTries swaps in a row
)

func main() {
	const (
		couponCount = 5
		userCount   = 50
	)

	var left atomic.Int64
	left.Store(couponCount)
	var claimed atomic.Int64

	var wg sync.WaitGroup
	wg.Add(userCount)
	for id := range userCount {
		go claimUnsafe(id+1, &left, &claimed, &wg) // problem: check and take are separate steps
		// go claimSafe(id+1, &left, &claimed, &wg) // fix: take first with CompareAndSwap, then save
	}
	wg.Wait()

	fmt.Println("claimed:", claimed.Load(), "of", couponCount)
	fmt.Println("left:   ", left.Load())
}

// claimUnsafe checks for a coupon, saves it to the user's account, then
// takes it from the stock. Other users can pass the same check while the
// coupon is being saved.
func claimUnsafe(user int, left, claimed *atomic.Int64, wg *sync.WaitGroup) {
	defer wg.Done()

	if left.Load() == 0 {
		return
	}
	time.Sleep(saveTime) // save the coupon to the user's account
	left.Add(-1)
	claimed.Add(1)
	fmt.Println("user", user, "got a coupon")
}

// claimSafe takes a coupon from the stock first, then saves it to the
// user's account.
func claimSafe(user int, left, claimed *atomic.Int64, wg *sync.WaitGroup) {
	defer wg.Done()

	if err := takeOne(left); err != nil {
		if errors.Is(err, errBusy) {
			fmt.Println("user", user, err) // in a handler: answer 503 and let the user retry
		}
		return // sold out is normal, nothing to print
	}
	time.Sleep(saveTime) // save the coupon to the user's account
	claimed.Add(1)
	fmt.Println("user", user, "got a coupon")
}

// takeOne takes one from left if it's above zero. It returns errSoldOut
// when none are left, and errBusy after losing maxTries swaps in a row.
func takeOne(left *atomic.Int64) error {
	for range maxTries {
		n := left.Load()
		if n == 0 {
			return errSoldOut
		}
		if left.CompareAndSwap(n, n-1) {
			return nil
		}
		// someone else changed left after our Load, so try again
	}
	return errBusy
}
