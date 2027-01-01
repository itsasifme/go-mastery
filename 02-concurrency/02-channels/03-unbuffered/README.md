# Unbuffered Channels

An unbuffered channel can't hold any value. A send waits until someone receives, and a receive waits until someone sends.

See the [full syntax overview](../README.md#syntax).

## Why

**Problem:** two goroutines need to hand off a value, and the sender needs to know the receiver really got it.

**Solution:** an unbuffered channel. The send and the receive happen together, so a send only finishes once someone took the value.

```mermaid
flowchart TB
  subgraph Problem["Problem: did it arrive?"]
    direction LR
    S1[sender] -.->|"sends and moves on"| R1["receiver: got it or not?"]
  end
  subgraph Fix["Fix: unbuffered channel"]
    direction LR
    S2[sender] -->|"ch <- v waits"| C2(["no buffer"])
    C2 -->|"<-ch takes it, the send finishes"| R2[receiver]
  end
  Problem ~~~ Fix
```

## Syntax

| Syntax | Kind | What it does | Example |
| --- | --- | --- | --- |
| `make(chan T)` | built-in | A channel with no buffer | [01-basic](01-basic/) |
| `ch <- v` | operator | Waits until someone receives | [02-blocked-send](02-blocked-send/) |
| `<-ch` | operator | Waits until someone sends | [01-basic](01-basic/), [03-blocked-receive](03-blocked-receive/) |
| send and receive meet | rule | Strict turns between two goroutines | [04-ping-pong](04-ping-pong/) |
| `runtime.NumGoroutine()` | function | Count goroutines stuck on a channel | [05-leak](05-leak/) |

## Examples

| Example | Run | What it shows |
| --- | --- | --- |
| `01-basic` | `go run ./02-concurrency/02-channels/03-unbuffered/01-basic` | `main` waits for a value from a goroutine |
| `02-blocked-send` | `go run ./02-concurrency/02-channels/03-unbuffered/02-blocked-send` | Problem: a worker sends, but nobody receives: deadlock. Fix: receive in main |
| `03-blocked-receive` | `go run ./02-concurrency/02-channels/03-unbuffered/03-blocked-receive` | Problem: a goroutine waits to receive, but nobody sends: deadlock. Fix: send from main |
| `04-ping-pong` | `go run ./02-concurrency/02-channels/03-unbuffered/04-ping-pong` | `main` and a goroutine take strict turns |
| `05-leak` | `go run ./02-concurrency/02-channels/03-unbuffered/05-leak` | Problem: main takes one result, and the other workers are stuck forever with no error: a goroutine leak. Fix: give the channel room for every worker |

## Things to remember

- `02` and `03` deadlock on purpose. **Go reports it only when every goroutine is stuck, including `main`.**
- If `main` keeps running, **stuck goroutines leak silently** (`05`).
- `02`, `03` and `05` have a `// fix:` line to try.
