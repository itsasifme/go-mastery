# Directional Channels

You can limit a channel to send-only (`chan<- T`) or receive-only (`<-chan T`). Then the compiler stops you from using it the wrong way.

See the [full syntax overview](../README.md#syntax).

## Why

**Problem:** with a plain `chan`, every function can send, receive and close. A consumer can close the channel by mistake, or a producer can read its own output.

**Solution:** directional channel types. The compiler stops each side from doing what it shouldn't.

## Syntax

| Syntax | Kind | Can do | Example |
| --- | --- | --- | --- |
| `chan T` | type | Send and receive | [01-bidirectional](01-bidirectional/) |
| `chan<- T` | type | Send only (and `close`) | [02-send-only](02-send-only/) |
| `<-chan T` | type | Receive only. Can't `close` | [03-receive-only](03-receive-only/) |
| `chan T` → `chan<- T` / `<-chan T` | rule | Converts automatically when passed | [04-conversion](04-conversion/) |

## Examples

| Example | Run | What it shows |
| --- | --- | --- |
| `01-bidirectional` | `go run ./02-concurrency/02-channels/01-directional/01-bidirectional` | A normal channel passed to a sender and a reader |
| `02-send-only` | `go run ./02-concurrency/02-channels/01-directional/02-send-only` | Problem: a channel made send-only can never be received from. Fix: make a normal channel and pass it in as send-only |
| `03-receive-only` | `go run ./02-concurrency/02-channels/01-directional/03-receive-only` | Problem: a channel made receive-only can never be sent on. Fix: make a normal channel and pass it in as receive-only |
| `04-conversion` | `go run ./02-concurrency/02-channels/01-directional/04-conversion` | A sender sees one channel as send-only, and a reader sees it as receive-only. Converted by hand, then automatically |

## Things to remember

- In real code, **make a normal channel and pass it to functions as send-only or receive-only**, like in `04`.
- `02` and `03` only show the types. Their goroutines get stuck, so they only print `main done`. Each has `// fix:` lines to try.
- `01` waits with `time.Sleep`. It works here, but it's not a real way to wait for goroutines. Use a WaitGroup or a channel instead.
