# Worker Pool

A fixed number of workers take jobs from one channel and send their results to another.

## Why

**Problem:** one goroutine per job is fine for ten jobs, but not for a million. You'd start too many goroutines at once and overload the CPU, memory, or the service you're calling.

**Solution:** start a set number of workers. They all read from one jobs channel, so each job goes to the next free worker. The number of workers is your limit, however many jobs there are.

```mermaid
flowchart TB
  subgraph Problem["Problem: one goroutine per job"]
    direction LR
    J1["a million jobs"] -->|"go for each"| G1["a million goroutines"]
    G1 --> S1["service: overloaded"]
  end
  subgraph Fix["Fix: a set number of workers"]
    direction LR
    J2([jobs channel]) --> W2a[worker 1]
    J2 --> W2b[worker 2]
    J2 --> W2c[worker 3]
    W2a & W2b & W2c --> S2["service: 3 calls at most"]
  end
  Problem ~~~ Fix
```

## Idioms

| Idiom | What it does | Example |
| --- | --- | --- |
| `for job := range jobs` | A worker takes jobs until the channel is closed | [01-basic](01-basic/) |
| `close(jobs)` | The sender says "no more jobs", so workers stop | [01-basic](01-basic/) |
| `wg.Wait(); close(results)` | One goroutine closes results after every worker is done | [01-basic](01-basic/), [03-errors](03-errors/) |
| `select { case job, ok := <-jobs: ... case <-ctx.Done(): ... }` | A worker that also stops on cancel | [02-with-context](02-with-context/) |
| `type result struct { ...; err error }` | Each result carries its own error | [03-errors](03-errors/) |

## Examples

| Example | Run | What it shows |
| --- | --- | --- |
| `01-basic` | `go run ./02-concurrency/15-patterns/03-worker-pool/01-basic` | Problem: one goroutine per upload starts thousands at once. Fix: a fixed number of workers share a queue |
| `02-with-context` | `go run ./02-concurrency/15-patterns/03-worker-pool/02-with-context` | Problem: the pool keeps sending after the time is up. Fix: the whole pool stops when ctx is done |
| `03-errors` | `go run ./02-concurrency/15-patterns/03-worker-pool/03-errors` | Problem: one declined card shouldn't stop the other invoices. Fix: keep going, and list the failures at the end |

## Things to remember

- Close the jobs channel after the last job, so the workers can stop.
- **A worker pool is fan-out plus fan-in** with a fixed number of workers (see [fan-out](../01-fan-out/) and [fan-in](../02-fan-in/)).
- **Close the results channel only after all workers are done.** Use a WaitGroup for that.
- **Send jobs from their own goroutine** when main also reads results. Otherwise main blocks on a send, and the workers block on results.
- **Both the sender and the workers must watch `ctx.Done()`** if the pool can be stopped early (`02`).
- Decide before you start: stop on the first error (errgroup) or keep going and collect errors (`03`).
