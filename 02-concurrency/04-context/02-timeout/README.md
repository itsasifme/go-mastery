# Context Timeout

Stop work after some time with `context.WithTimeout`.

See the [full API overview](../README.md#api).

## Why

**Problem:** a slow database or API call can hang a request forever. `time.After` in a `select` only stops the waiting. The work keeps running ([select/04-timeout](../../03-select/04-timeout/)).

**Solution:** `WithTimeout` cancels the ctx after a set time. Work that watches `ctx.Done()` stops itself.

## Import

```go
import "context"
```

Standard library, so there is nothing to download.

- `context`: you write `context.WithTimeout`.

## API

| API | Kind | Returns | Go | What it does | Example |
| --- | --- | --- | --- | --- | --- |
| `WithTimeout(parent, d)` | function | `ctx, CancelFunc` | 1.7 | Cancel after `d` | [01-basic](01-basic/), [02-result-or-timeout](02-result-or-timeout/) |
| `WithTimeoutCause(parent, d, cause)` | function | `ctx, CancelFunc` | 1.21 | Same, with a reason for `Cause` | [03-timeout-cause](03-timeout-cause/) |
| `context.DeadlineExceeded` | variable | `error` | 1.7 | `ctx.Err()` after the timeout | [01-basic](01-basic/) |

## Examples

| Example | Run | What it shows |
| --- | --- | --- |
| `01-basic` | `go run ./02-concurrency/04-context/02-timeout/01-basic` | Problem: giving up on a slow query leaves it running. Fix: the query checks `ctx.Done()` and stops itself |
| `02-result-or-timeout` | `go run ./02-concurrency/04-context/02-timeout/02-result-or-timeout` | Problem: a slow fetch hangs the caller and gets stuck sending. Fix: both sides select on `ctx.Done()` |
| `03-timeout-cause` | `go run ./02-concurrency/04-context/02-timeout/03-timeout-cause` | Problem: every timeout says "deadline exceeded". Fix: `WithTimeoutCause` says which one was hit |

## Things to remember

- **Still call `cancel`, even when the timeout already fired.**
- A timeout error is `context.DeadlineExceeded`. Check it with `errors.Is`.
- The worker must also watch `ctx.Done()`, including when it sends a result. **Otherwise it leaks** (`02`).
- `Cause(ctx)` gives the error passed to the `...Cause` function. **The returned `cancel` takes no cause**, so a manual cancel gives `context.Canceled` (`03`).
