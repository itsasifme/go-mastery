// Pointer: swap a whole config at once while requests keep reading it.
//
// Handlers read the config on every request, and the file can change.
//
// Problem: changing the config's fields while handlers read them is a data
// race. A handler could see half the old config and half the new.
//
// Fix: main builds a new config and swaps it in with Store. Handlers call
// Load and get the old config or the new one, never a mix. No lock, so
// readers never wait. Never change a config after it's stored. Handlers
// may still use it. Build a new one and Store it.
//
// Note: each server reloads its own config, so servers can differ for a
// moment. That's usually fine. If not, keep it in one place like etcd.
//
// Real use:
//   - reloading a config file on SIGHUP without a restart.
//   - swapping a TLS certificate in tls.Config's GetCertificate.
//
// Run: go run ./02-concurrency/09-atomic/03-pointer
// Race check: go run -race ./02-concurrency/09-atomic/03-pointer
package main

import (
	"context"
	"fmt"
	"sync"
	"sync/atomic"
	"time"
)

// config is never changed after it's stored. A reload makes a new one.
type config struct {
	version   int
	rateLimit int // requests per minute per user
	banner    string
}

// requestTime is how long one fake request takes.
const requestTime = 20 * time.Millisecond

func main() {
	const (
		handlerCount = 2
		reloadAfter  = 100 * time.Millisecond
		runTime      = 200 * time.Millisecond
	)

	var current atomic.Pointer[config]
	current.Store(&config{version: 1, rateLimit: 60, banner: "Welcome!"})

	ctx, cancel := context.WithCancel(context.Background()) // cancel tells every handler to stop

	var wg sync.WaitGroup
	wg.Add(handlerCount)
	for id := range handlerCount {
		go handle(ctx, id+1, &current, &wg)
	}

	time.Sleep(reloadAfter)
	fmt.Println("main: config file changed, reloading")
	current.Store(&config{version: 2, rateLimit: 120, banner: "Big sale today!"})

	time.Sleep(runTime - reloadAfter)
	cancel()
	wg.Wait()
}

// handle serves requests until ctx is canceled. It counts how many requests
// used each config version.
func handle(ctx context.Context, id int, current *atomic.Pointer[config], wg *sync.WaitGroup) {
	defer wg.Done()

	perVersion := map[int]int{} // config version -> requests served with it
	var last *config
	for {
		select {
		case <-time.After(requestTime):
			// one Load per request: a request sees one config from start to end
			last = current.Load()
			perVersion[last.version]++
		case <-ctx.Done():
			fmt.Printf("handler %d: requests per config version %v, banner now %q\n",
				id, perVersion, last.banner)
			return
		}
	}
}
