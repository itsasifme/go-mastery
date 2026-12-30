# Backpressure

When a producer is faster than its consumer, it has to wait, drop the extra, or say no.

## Why

**Problem:** when values come in faster than they can be handled, they pile up somewhere. With no limit, that pile grows until the program runs out of memory.

**Solution:** put a buffer with a size limit between the two sides. Then decide what happens when it's full: the producer waits, the new value is dropped, or the caller is told "busy".

```mermaid
flowchart TB
  subgraph Problem["Problem: no limit"]
    direction LR
    P1[fast producer] --> Q1["queue: grows until out of memory"]
    Q1 --> C1[slow consumer]
  end
  subgraph Fix["Fix: a buffer with a size limit"]
    direction LR
    P2[fast producer] --> Q2["buffer: full at n"]
    Q2 --> C2[slow consumer]
    Q2 -->|"full: wait, drop or say busy"| P2
  end
  Problem ~~~ Fix
```

## Idioms

| Idiom | What it does | Example |
| --- | --- | --- |
| `make(chan T, n)` + `ch <- v` | Wait when the buffer is full | [01-blocking](01-blocking/) |
| `select { case ch <- v: default: }` | Drop the value when the buffer is full | [02-drop](02-drop/) |
| `select { case ch <- v: case <-time.After(d): }` | Wait up to `d`, then give up and reject | [03-reject](03-reject/) |

## Examples

| Example | Run | What it shows |
| --- | --- | --- |
| `01-blocking` | `go run ./02-concurrency/15-patterns/05-backpressure/01-blocking` | Problem: with no limit, log lines pile up in memory. Fix: a full buffer slows the app down to the shipper's speed |
| `02-drop` | `go run ./02-concurrency/15-patterns/05-backpressure/02-drop` | Problem: waiting on a full buffer makes requests slow. Fix: drop metric samples and count them |
| `03-reject` | `go run ./02-concurrency/15-patterns/05-backpressure/03-reject` | Problem: waiting forever hangs the client, and dropping loses the upload. Fix: wait a little, then answer 503 |

## Things to remember

- **A queue with no limit just grows until the program runs out of memory.**
- Choose on purpose: wait (`01`), drop (`02`), or reject (`03`).
- **When you drop, count the drops,** so you know it's happening.
- **When you reject, tell the caller** (503 or 429), so it can retry later.
