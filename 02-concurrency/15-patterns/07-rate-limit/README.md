# Rate Limit

Calls are kept under a set number per second, whether you make them or receive them.

## Why

**Problem:** a partner API allows only so many calls a second. Call faster and it answers 429, and your SMS or payment doesn't go through. The same goes the other way: one client calling your API too fast can slow it down for everyone.

**Solution:** spread the calls out over time. For your own calls, wait for your turn with a ticker. For calls that come into your API, use a token bucket. It allows a short burst, then rejects extra calls right away with 429.

```mermaid
flowchart TB
  subgraph Problem["Problem: no limit"]
    direction LR
    W1[workers] -->|"10 calls at once"| P1["SMS API: 429 for 9"]
  end
  subgraph Fix["Fix: wait for your turn"]
    direction LR
    T2([ticker]) -->|"one tick, one call"| W2[workers]
    W2 --> P2["SMS API: all accepted"]
  end
  Problem ~~~ Fix
```

## Idioms

| Idiom | What it does | Example |
| --- | --- | --- |
| `ticker := time.NewTicker(interval)` + `<-ticker.C` before each call | Wait for your turn. Shared by many workers, all of them together make one call per tick | [01-ticker](01-ticker/) |
| `tokens := make(chan struct{}, burst)`, filled at the start | A bucket that allows a burst of calls | [02-token-bucket](02-token-bucket/) |
| `select { case <-tokens: default: }` | Take a token, or reject the call without waiting | [02-token-bucket](02-token-bucket/) |
| `select { case tokens <- struct{}{}: default: }` on every tick | Add a token, unless the bucket is full | [02-token-bucket](02-token-bucket/) |

## Examples

| Example | Run | What it shows |
| --- | --- | --- |
| `01-ticker` | `go run ./02-concurrency/15-patterns/07-rate-limit/01-ticker` | Problem: SMS workers with no limit get most calls rejected. Fix: wait for a shared ticker, and every SMS is sent |
| `02-token-bucket` | `go run ./02-concurrency/15-patterns/07-rate-limit/02-token-bucket` | Problem: with no limit, one client can flood the API. Fix: a token bucket allows a short burst, then answers 429 |

## Rate limit or semaphore?

Both protect something from too much work. They count different things.

| | Rate limit | Semaphore |
| --- | --- | --- |
| Counts | calls **per second** | calls **running at the same time** |
| A slow call | doesn't matter. It's about when calls start | holds its slot until it ends |
| Use it for | a partner API that allows 10 calls a second | a database that can take 20 queries at once |

Use a rate limit when the other side gives you a number per second or per minute. Use a semaphore (see [semaphore/01-channel](../../11-semaphore/01-channel/)) when the problem is too much work at once. Some APIs need both.

## Things to remember

- **Wait when you call someone else's API** (`01`). **Reject with 429 when others call yours** (`02`), and add a `Retry-After` header.
- **Stay a bit under the other side's limit.** Ticks can come a little late, then catch up.
- **A token bucket allows bursts.** A quiet client saves up tokens, but never more than the bucket holds (`02`).
- **Each server has its own limiter.** With 3 servers, a client gets 3 times the limit. For a limit across servers, count in Redis, or let the API gateway do it. See [One server or many?](../../README.md#one-server-or-many).
- In production, use `golang.org/x/time/rate`. `rate.NewLimiter(r, burst)` is a token bucket. `lim.Wait(ctx)` waits for a token, and `lim.Allow()` says yes or no right away. For a limit per user, keep one limiter per user in a map.
- Always `defer ticker.Stop()`.
