// Nested lock: a method that locks calls another method that locks.
//
// stats counts cache hits and misses. Report locks the mutex, then calls
// HitRate, which locks it again. A Go mutex doesn't know who holds it. So
// the second Lock waits for an Unlock that never comes.
//
// Problem: Report never returns. Go stops with "fatal error: all goroutines
// are asleep - deadlock!". In a real server, requests just hang.
//
// Fix: both methods call a helper that doesn't lock (hitRateLocked). Use
// the "fix:" line instead of the line above it.
//
// Real use:
//   - any type with a mutex where one method calls another. The "...Locked"
//     name is a common habit, even in the standard library.
//
// Run: go run ./02-concurrency/07-mutex/04-nested-lock
// Race check: go run -race ./02-concurrency/07-mutex/04-nested-lock
package main

import (
	"fmt"
	"sync"
)

// stats counts cache hits and misses.
type stats struct {
	mu     sync.Mutex // guards hits and misses
	hits   int
	misses int
}

// HitRate returns the share of lookups that were hits, from 0 to 1.
func (s *stats) HitRate() float64 {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.hitRateLocked()
}

// hitRateLocked does the work of HitRate. The caller must hold s.mu.
func (s *stats) hitRateLocked() float64 {
	total := s.hits + s.misses
	if total == 0 {
		return 0
	}
	return float64(s.hits) / float64(total)
}

// Report returns a one-line summary.
func (s *stats) Report() string {
	s.mu.Lock()
	defer s.mu.Unlock()

	rate := s.HitRate() // problem: HitRate locks s.mu again, and we already hold it
	// rate := s.hitRateLocked() // fix: call the helper that expects the lock to be held
	return fmt.Sprintf("hits=%d misses=%d rate=%.2f", s.hits, s.misses, rate)
}

func main() {
	s := &stats{hits: 8, misses: 2}

	done := make(chan struct{}) // report -> main: "I'm finished"
	go report(s, done)
	<-done // a stuck report shows up here as a deadlock
}

// report prints the stats summary.
func report(s *stats, done chan<- struct{}) {
	defer close(done)
	fmt.Println(s.Report())
}
