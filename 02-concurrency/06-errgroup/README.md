# errgroup

`errgroup` is like a WaitGroup that also returns the first error, and can cancel the other goroutines when one fails.

## Why

**Problem:** a WaitGroup only waits. If a goroutine fails, you need your own error variable, a mutex to set it safely, and your own way to stop the others.

**Solution:** `errgroup.Group`. Start each job with `g.Go`, and `g.Wait` returns the first error. `WithContext` also gives you a `ctx` that's cancelled when a job fails. `SetLimit` limits how many jobs run at once.

## Import

```go
import "golang.org/x/sync/errgroup"
```

Not in the standard library. It comes from the `golang.org/x/sync` module. `go.mod` says which version this repo uses.

- `golang.org/x/sync/errgroup`: the package name is `errgroup`, the last part of the path, so you write `errgroup.WithContext`.

## API

| API | Kind | Returns | What it does | Example |
| --- | --- | --- | --- | --- |
| `var g errgroup.Group` | type | | Ready to use, no setup | [01-basic](01-basic/) |
| `g.Go(f)` | method | | Run `f func() error` in a new goroutine | [01-basic](01-basic/) |
| `g.Wait()` | method | `error` | Wait for all jobs, return the first error | [01-basic](01-basic/) |
| `g.SetLimit(n)` | method | | At most `n` jobs at once. `g.Go` waits for a free slot | [02-limit](02-limit/) |
| `g.TryGo(f)` | method | `bool` | Like `Go`, but returns `false` instead of waiting when the limit is full | none |
| `errgroup.WithContext(ctx)` | function | `*Group, ctx` | `ctx` is cancelled when a job fails (or when `Wait` returns) | [03-with-context](03-with-context/), [04-collect-results](04-collect-results/) |

## Examples

| Example | Run | What it shows |
| --- | --- | --- |
| `01-basic` | `go run ./02-concurrency/06-errgroup/01-basic` | Problem: with a WaitGroup, a failed startup check is lost and the app starts anyway. Fix: errgroup's `Wait` returns the error |
| `02-limit` | `go run ./02-concurrency/06-errgroup/02-limit` | Problem: resizing every photo at once can run out of memory. Fix: `SetLimit` runs only a few at a time |
| `03-with-context` | `go run ./02-concurrency/06-errgroup/03-with-context` | Problem: when one download fails, the others keep running. Fix: `WithContext` stops them early |
| `04-collect-results` | `go run ./02-concurrency/06-errgroup/04-collect-results` | Problem: one by one is slow, and a total with a missing price is wrong. Fix: fetch all at once, or fail as a whole |

## Things to remember

- `Wait` waits for all goroutines, then **returns the first error**. Later errors are dropped.
- **The context from `WithContext` is cancelled after the first error.** Your jobs must watch `ctx.Done()`, or they keep running (`03`).
- **Don't use that `ctx` after `Wait` returns.** It's always cancelled by then.
- `g.Go` takes a `func() error`. Keep the closure to one line that calls a named function.
- Each goroutine can write to its own slice index without a lock. Read the slice only after `Wait` (`04`).
- If you want every job to run even when some fail, use a worker pool that collects errors instead (see [patterns/03-worker-pool/03-errors](../15-patterns/03-worker-pool/03-errors/)).
