# Atomic

`sync/atomic` safely updates a single value without a lock.

## Why

**Problem:** a mutex is more than you need for one counter or one flag. Every reader and writer has to lock and unlock, and they wait for each other.

**Solution:** atomic types. `count++` is really three steps: read the number, add 1, write it back. Two goroutines can mix up those steps and lose an update. An atomic method like `count.Add(1)` does all three as one step, so no other goroutine can get in between. There is no lock, so nobody waits.

## Import

```go
import "sync/atomic"
```

Standard library, so there is nothing to download.

- `sync/atomic`: the package name is `atomic`, the last part of the path, so you write `atomic.Int64`.

## API

### Types

Pick the type that matches your value.

| Type | Go | What it holds | Example |
| --- | --- | --- | --- |
| `atomic.Int32`, `atomic.Int64` | 1.19 | A whole number, like a counter | [01-counter](01-counter/), [04-compare-and-swap](04-compare-and-swap/) |
| `atomic.Uint32`, `atomic.Uint64`, `atomic.Uintptr` | 1.19 | A whole number that can't go below zero | none |
| `atomic.Bool` | 1.19 | `true` or `false`, like an on/off switch | [02-flag](02-flag/) |
| `atomic.Pointer[T]` | 1.19 | A pointer to a `T`, like `*Config`, swapped as a whole | [03-pointer](03-pointer/) |
| `atomic.Value` | 1.4 | Any value. Older and untyped, so use `Pointer[T]` instead | none |

### Methods

Call these on a variable of one of the types above, like `count.Add(1)`.

| Method | Returns | Go | Works on | What it does | Example |
| --- | --- | --- | --- | --- | --- |
| `Load()` | the value | 1.19 | every type | Read the current value | [01-counter](01-counter/), [02-flag](02-flag/), [03-pointer](03-pointer/) |
| `Store(v)` | | 1.19 | every type | Set a new value | [02-flag](02-flag/), [03-pointer](03-pointer/) |
| `Swap(v)` | the old value | 1.19 | every type | Set a new value and get the old one back | none |
| `CompareAndSwap(old, new)` | `bool` | 1.19 | every type | Set `new` only if the value is still `old`. Returns `false` if someone changed it first | [04-compare-and-swap](04-compare-and-swap/) |
| `Add(delta)` | the new value | 1.19 | numbers | Add to the number. On `Int` types, use a negative number to subtract | [01-counter](01-counter/) |
| `And(mask)`, `Or(mask)` | the old value | 1.23 | numbers | Bit operations. Rarely needed | none |

## Examples

| Example | Run | What it shows |
| --- | --- | --- |
| `01-counter` | `go run ./02-concurrency/09-atomic/01-counter` | Problem: many handlers adding to one counter lose updates. Fix: atomic `Add` does it in one step |
| `02-flag` | `go run ./02-concurrency/09-atomic/02-flag` | Problem: a plain bool read and written by many goroutines is a data race. Fix: an `atomic.Bool` maintenance switch |
| `03-pointer` | `go run ./02-concurrency/09-atomic/03-pointer` | Problem: changing a config while handlers read it is a data race. Fix: swap a whole new config with `atomic.Pointer` |
| `04-compare-and-swap` | `go run ./02-concurrency/09-atomic/04-compare-and-swap` | Problem: checking, then taking, hands out more coupons than exist, and `-race` finds nothing. CompareAndSwap fixes it |
| `05-late-read` | `go run ./02-concurrency/09-atomic/05-late-read` | Problem: jobs read a shared atomic ID too late and get the same one, and `-race` finds nothing. Fix: read it before `go` and pass a copy |

## Atomic or `Mutex`?

Both stop data races, and both work inside one server only. The difference is how much they can protect, and whether anyone waits.

| | `sync/atomic` | `sync.Mutex` |
| --- | --- | --- |
| Protects | one value: a number, a bool or a pointer | any data: several fields, a map, a slice |
| Others wait | no, nobody waits | yes, at `Lock` |
| Check, then change | a `CompareAndSwap` loop ([04](04-compare-and-swap/)) | check and change under one lock ([mutex/03-check-then-act](../07-mutex/03-check-then-act/)) |
| Fair turns | no: an unlucky goroutine can lose many times, so give the loop a retry limit ([04](04-compare-and-swap/)) | yes: once someone has waited too long, it goes first come, first served |
| Easy mistake | using it when two values must change together | forgetting to lock, or copying the mutex |

Which one for common jobs:

| Job | Use |
| --- | --- |
| Count requests | atomic `Add` ([01](01-counter/)) |
| An on/off switch | `atomic.Bool` ([02](02-flag/)) |
| Swap a whole config | `atomic.Pointer` ([03](03-pointer/)) |
| Take one from a stock that's just one number | atomic `CompareAndSwap` ([04](04-compare-and-swap/)) |
| Move money between two accounts | mutex: two values change together |
| A map or a slice | mutex ([mutex/02-safe-type](../07-mutex/02-safe-type/)) |

If you're not sure, start with a mutex. Switch to atomic when it's one value that many goroutines touch all the time.

## Things to remember

- **Use atomic for one value. Use a mutex when several fields must change together.**
- **Don't mix atomic and normal reads or writes on the same variable.** The typed atomics make that hard to do by mistake.
- **Never change a value after you `Store` its pointer.** Build a new one and `Store` that (`03`).
- A check followed by a separate change isn't safe. Use a `CompareAndSwap` loop (`04`).
- **Atomic only works inside one server.** Fine for a request counter or config in `atomic.Pointer`. For coupon stock, use the database or Redis `INCR` (`04`). See [One server or many?](../README.md#one-server-or-many).
- **Give a `CompareAndSwap` loop a retry limit.** A swap only fails when another goroutine changed the value first, so the loop does end. But one unlucky goroutine can lose again and again. At the limit, return a "try again" error, so the user isn't left waiting (`04`).
- **Atomic stops the race, but not wrong logic.** If a goroutine needs the value from its own loop round, give it a copy before `go`. Don't let it read the shared value later (`05`).
- For a one-time "stop" that many goroutines must notice, use `ctx`. `atomic.Bool` is for a value that flips back and forth (`02`).

## Go version notes

- Types like `atomic.Int64` came in Go 1.19. Use them instead of the older `atomic.AddInt64` functions.
- `And` and `Or` came in Go 1.23.
