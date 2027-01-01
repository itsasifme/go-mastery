# Buffered Channels

A buffered channel can hold a few values. A send only waits when the buffer is full, and a receive only waits when it's empty.

See the [full syntax overview](../README.md#syntax).

## Why

**Problem:** with an unbuffered channel, a fast sender waits for a slow receiver at every value. And senders whose result nobody reads get stuck forever.

**Solution:** a buffer of `n`. Up to `n` sends finish without a receiver.

```mermaid
flowchart TB
  subgraph Problem["Problem: no buffer"]
    direction LR
    S1[fast sender] -->|"waits at every value"| C1(["no buffer"])
    C1 --> R1[slow receiver]
  end
  subgraph Fix["Fix: a buffer of n"]
    direction LR
    S2[fast sender] -->|"n sends don't wait"| C2(["buffer: v v _"])
    C2 --> R2[slow receiver]
  end
  Problem ~~~ Fix
```

## Syntax

| Syntax | Kind | What it does | Example |
| --- | --- | --- | --- |
| `make(chan T, n)` | built-in | A channel with room for `n` values | [01-basic](01-basic/) |
| `len(ch)` | built-in | How many values are waiting | [01-basic](01-basic/) |
| `cap(ch)` | built-in | The buffer size | [01-basic](01-basic/) |
| `ch <- v` when full | rule | Waits for a free slot | [02-blocked-send](02-blocked-send/) |
| `<-ch` when empty | rule | Waits for a value | [03-blocked-receive](03-blocked-receive/) |
| `close(ch)` | built-in | Values already in the buffer can still be read | [06-drain-after-close](06-drain-after-close/) |

## Examples

| Example | Run | What it shows |
| --- | --- | --- |
| `01-basic` | `go run ./02-concurrency/02-channels/04-buffered/01-basic` | Send two values with nobody receiving yet, then read them |
| `02-blocked-send` | `go run ./02-concurrency/02-channels/04-buffered/02-blocked-send` | Problem: a worker sends one more value than the buffer holds: deadlock. Fix: receive one in main |
| `03-blocked-receive` | `go run ./02-concurrency/02-channels/04-buffered/03-blocked-receive` | Problem: a second receive finds the buffer empty: deadlock. Fix: send one more value |
| `04-fast-producer` | `go run ./02-concurrency/02-channels/04-buffered/04-fast-producer` | Problem: with no buffer, a fast sender waits for a slow receiver on every value. Fix: a buffer lets it run ahead |
| `05-bigger-buffer` | `go run ./02-concurrency/02-channels/04-buffered/05-bigger-buffer` | Problem: one goroutine sends everything, then reads, and gets stuck. A bigger buffer only hides it. Fix: send from its own goroutine |
| `06-drain-after-close` | `go run ./02-concurrency/02-channels/04-buffered/06-drain-after-close` | Values in the buffer can still be read after `close` |

## Things to remember

- **Sends block only when the buffer is full.** Uncomment `ch <- 3` in `01` to see it.
- `len(ch)` = values waiting, `cap(ch)` = buffer size.
- Make the buffer as big as the number of workers sending. Then none get stuck if the receiver stops early, so no goroutine leaks. See [`03-unbuffered/05-leak`](../03-unbuffered/05-leak/).
- `01` uses only `main`, just to show the buffer. `main` is a goroutine too. In real code, channels pass data between goroutines.
- `02`, `03` and `05` show a problem on purpose. Each has a `// fix:` line to try.
- A buffer lets a fast side and a slow side each work at their own speed (`04`). **It doesn't fix a design where nobody reads** (`05`).
- Closing doesn't throw away buffered values. Receivers get them all first, then see `ok == false` (`06`).
