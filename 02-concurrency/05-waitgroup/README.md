# WaitGroup

`sync.WaitGroup` lets you wait until a group of goroutines finish.

## Why

**Problem:** waiting for many goroutines with channels means one `done` signal per goroutine, and counting the receives by hand (like [channels/02-closing/02-broadcast](../02-channels/02-closing/02-broadcast/)).

**Solution:** `sync.WaitGroup`, a counter. You add to it before starting goroutines. Each one marks itself done, and `Wait` blocks until the count is 0.

## Import

```go
import "sync"
```

Standard library, so there is nothing to download.

- `sync`: you write `sync.WaitGroup`.

## API

| API | Kind | Go | What it does | Example |
| --- | --- | --- | --- | --- |
| `var wg sync.WaitGroup` | type | 1.0 | Ready to use, no setup | [01-basic](01-basic/) |
| `wg.Add(n)` | method | 1.0 | Expect `n` more goroutines | [01-basic](01-basic/), [05-add-too-late](05-add-too-late/) |
| `wg.Done()` | method | 1.0 | One goroutine finished | [01-basic](01-basic/) |
| `wg.Wait()` | method | 1.0 | Block until the count is 0 | [01-basic](01-basic/), [03-close-results](03-close-results/) |
| `wg.Go(f)` | method | 1.25 | `Add(1)`, `go f()` and `Done()` in one call | [06-wg-go](06-wg-go/) |

## Examples

| Example | Run | What it shows |
| --- | --- | --- |
| `01-basic` | `go run ./02-concurrency/05-waitgroup/01-basic` | Problem: main ends before its goroutines print. Fix: `wg.Wait` waits for them |
| `02-parallel-fetch` | `go run ./02-concurrency/05-waitgroup/02-parallel-fetch` | Problem: calling services one after another takes the sum of all calls. Fix: call them at once, so it takes the slowest one |
| `03-close-results` | `go run ./02-concurrency/05-waitgroup/03-close-results` | Problem: no single check knows it's the last, so who closes the results channel? Fix: close it after `wg.Wait` |
| `04-graceful-shutdown` | `go run ./02-concurrency/05-waitgroup/04-graceful-shutdown` | Problem: main exits and cuts off running jobs. Fix: `wg.Wait` lets them finish |
| `05-add-too-late` | `go run ./02-concurrency/05-waitgroup/05-add-too-late` | Problem: `Add` inside the goroutine lets `Wait` return too early |
| `06-wg-go` | `go run ./02-concurrency/05-waitgroup/06-wg-go` | Problem: `Add` and `Done` by hand are easy to get wrong. Fix: `wg.Go` does `Add`, `go` and `Done` in one call |

## Things to remember

- **Call `Add` before you start the goroutine.** Inside it is too late (see [05-add-too-late](05-add-too-late/)). On Go 1.25+, `wg.Go` does this for you (see [06-wg-go](06-wg-go/)).
- **Call `Done` with `defer`, so it always runs.**
- **Pass the WaitGroup as a pointer** (`*sync.WaitGroup`). A copy has its own count, so `Done` on it never reaches `Wait`. `go vet` warns about this.
- **To close a shared results channel, call `wg.Wait()` then `close` in one extra goroutine** (see [03-close-results](03-close-results/)).
- Goroutines can write to different fields or slice indexes without a lock. Read them only after `Wait`.
- The print order can change between runs.
