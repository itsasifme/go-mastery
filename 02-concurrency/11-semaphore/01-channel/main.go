// Channel: a buffered channel used as a semaphore.
//
// A downloader has many files to get, but the server allows only
// maxParallel downloads per client at once, and refuses the rest.
//
// Problem: with no limit, the downloader starts every file at once. The
// server refuses the ones over its limit, so most files fail.
//
// Fix: sem is a buffered channel with maxParallel slots. main puts a value
// in before each download, and the download takes it out when it ends.
// When sem is full, main waits. So only maxParallel downloads run at a
// time, and every file gets through. main runs both, so you can compare.
//
// Try: set maxParallel to 1. The files download one by one.
//
// Note: compare with errgroup/02-limit. SetLimit does the same, and also
// returns the first error.
//
// Real use:
//   - limiting http.Get calls to one host, so it doesn't block you.
//
// Run: go run ./02-concurrency/11-semaphore/01-channel
package main

import (
	"errors"
	"fmt"
	"sync"
	"sync/atomic"
	"time"
)

// server is a fake file server. It's safe to use from many goroutines.
type server struct {
	active atomic.Int64 // downloads running right now
}

// Download refuses with errBusy if maxParallel downloads are already
// running. Otherwise it takes downloadTime.
func (s *server) Download(file string) error {
	if s.active.Add(1) > maxParallel {
		s.active.Add(-1)
		return errBusy
	}
	defer s.active.Add(-1)
	time.Sleep(downloadTime)
	return nil
}

const (
	maxParallel  = 3 // the server's limit, and the size of sem
	downloadTime = 100 * time.Millisecond
	roundTo      = 10 * time.Millisecond
)

// errBusy is the server's "too many downloads at once".
var errBusy = errors.New("too many downloads at once")

func main() {
	fmt.Println("problem, no limit:  ", downloadAll(nil))
	fmt.Println("fix, with semaphore:", downloadAll(make(chan struct{}, maxParallel)))
}

// downloadAll downloads every file in its own goroutine and says how many
// got through. A nil sem means no limit.
func downloadAll(sem chan struct{}) string {
	files := []string{"1.zip", "2.zip", "3.zip", "4.zip", "5.zip", "6.zip", "7.zip"}

	var s server
	var done, refused atomic.Int64
	start := time.Now()

	var wg sync.WaitGroup
	wg.Add(len(files))
	for _, file := range files {
		if sem != nil {
			sem <- struct{}{} // take a slot. This blocks while all slots are taken
		}
		go download(&s, file, sem, &done, &refused, &wg)
	}
	wg.Wait()

	return fmt.Sprintf("downloaded %d, refused %d, took %v",
		done.Load(), refused.Load(), time.Since(start).Round(roundTo))
}

// download downloads one file, then gives its slot back if it has one.
func download(s *server, file string, sem <-chan struct{},
	done, refused *atomic.Int64, wg *sync.WaitGroup) {
	defer wg.Done()
	if sem != nil {
		defer release(sem) // give the slot back, even on a panic
	}

	if err := s.Download(file); err != nil {
		refused.Add(1)
		return
	}
	done.Add(1)
}

// release gives one slot back to the semaphore.
func release(sem <-chan struct{}) {
	<-sem
}
