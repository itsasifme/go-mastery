# Mutex

`sync.Mutex` lets only one goroutine touch shared data at a time.

## Why

**Problem:** when two goroutines change the same variable at once, updates get lost. Even `count++` is three steps: read, add, write back. Another goroutine can sneak in between them. This is a data race. The results are wrong, and they change from run to run.

**Solution:** `sync.Mutex`. Call `Lock` before you touch the data and `Unlock` after. While one goroutine holds the lock, the others wait at `Lock`.

```mermaid
flowchart TB
  subgraph Problem["Problem: count++ at the same time"]
    direction LR
    A1[goroutine A] -->|"read 5, write 6"| N1[("count = 6, should be 7")]
    B1[goroutine B] -->|"read 5, write 6"| N1
  end
  subgraph Fix["Fix: Lock, then Unlock"]
    direction LR
    A2[goroutine A] -->|"Lock: 5 to 6"| N2[("count = 7")]
    B2[goroutine B] -->|"waits at Lock, then 6 to 7"| N2
  end
  Problem ~~~ Fix
```

## Import

```go
import "sync"
```

Standard library, so there is nothing to download.

- `sync`: you write `sync.Mutex`.

## API

| API | Kind | Returns | Go | What it does | Example |
| --- | --- | --- | --- | --- | --- |
| `var mu sync.Mutex` | type | | 1.0 | Ready to use, starts unlocked | [01-race](01-race/) |
| `mu.Lock()` | method | | 1.0 | Wait until the lock is free, then take it | [01-race](01-race/), [02-safe-type](02-safe-type/), [06-two-mutexes](06-two-mutexes/) |
| `mu.Unlock()` | method | | 1.0 | Give the lock back | [02-safe-type](02-safe-type/) |
| `mu.TryLock()` | method | `bool` | 1.18 | Take the lock only if it's free right now. Rarely the right tool | [05-try-lock](05-try-lock/) |

## Examples

| Example | Run | What it shows |
| --- | --- | --- |
| `01-race` | `go run ./02-concurrency/07-mutex/01-race` | Problem: a page view counter loses updates without a lock |
| `02-safe-type` | `go run ./02-concurrency/07-mutex/02-safe-type` | Problem: when every caller locks by hand, one can forget. Fix: a wallet that locks inside its own methods |
| `03-check-then-act` | `go run ./02-concurrency/07-mutex/03-check-then-act` | Problem: locking each step still sells the last ticket five times |
| `04-nested-lock` | `go run ./02-concurrency/07-mutex/04-nested-lock` | Problem: a method that locks calls another that locks, and gets stuck |
| `05-try-lock` | `go run ./02-concurrency/07-mutex/05-try-lock` | Problem: several admins click "sync" at once, and each click runs its own sync. Fix: `TryLock` runs one, the others skip |
| `06-two-mutexes` | `go run ./02-concurrency/07-mutex/06-two-mutexes` | Problem: every handler locks, but web and app use different mutexes, so views still race |

## Things to remember

- A zero `sync.Mutex` is ready to use.
- **Put `defer mu.Unlock()` right after `mu.Lock()`.** Then an early `return` or a panic can't leave it locked.
- **Make the type do its own locking.** Put the mutex inside it, right above the fields it guards, and lock it in every method. Callers never touch the mutex. Use pointer receivers (`02`).
- **`Lock` only waits for the same mutex. It doesn't guard a variable by itself.** Give each piece of data one mutex, and share it by pointer. Lock it everywhere the data is read or written (`06`).
- **Never copy a mutex.** A copy is a separate mutex that protects nothing. `go vet` warns you about it (`06`).
- **A lock on each step isn't enough.** A check and the change that depends on it must happen under one lock (`03`).
- **A mutex only works inside one server.** Fine for a counter or cache in this server. For ticket stock or account balances, let the database check and change in one step (`03`). See [One server or many?](../README.md#one-server-or-many).
- **Locking the same mutex twice in one goroutine gets it stuck forever.** Go mutexes don't know who holds them (`04`).
- **Use `TryLock` to skip a job that's already running. It only works inside one server.** If it returns `false`, don't call `Unlock`. Across servers, use a database lock (`05`).
- Find races with `go run -race` or `go test -race`. On Windows, `-race` needs `CGO_ENABLED=1` and a C compiler like gcc.
