# Fan-In

Several channels are merged into one, so you can read them all in one loop.

## Why

**Problem:** values come from several sources, each on its own channel. One loop can't `range` over several channels. A `select` needs one case per channel, written out by hand.

**Solution:** a `merge` function. It starts one goroutine per input. Each one copies values into a shared output channel. When every input is done, `merge` closes the output. The caller reads one channel.

```mermaid
flowchart TB
  subgraph Problem["Problem: many channels"]
    direction LR
    A1([source A]) --> L1["one loop: ranges over one channel"]
    B1([source B]) -.->|not read| L1
    C1([source C]) -.->|not read| L1
  end
  subgraph Fix["Fix: merge"]
    direction LR
    A2([source A]) --> M2{{merge}}
    B2([source B]) --> M2
    C2([source C]) --> M2
    M2 -->|one channel| L2[caller]
  end
  Problem ~~~ Fix
```

## Idioms

| Idiom | What it does | Example |
| --- | --- | --- |
| `func merge(inputs ...<-chan T) <-chan T` | Takes any number of inputs, returns one output | [01-merge](01-merge/) |
| `go forward(in, out, &wg)` | One goroutine per input copies values to `out` | [01-merge](01-merge/) |
| `wg.Wait(); close(out)` | Close the output after every input is done | [01-merge](01-merge/) |

## Examples

| Example | Run | What it shows |
| --- | --- | --- |
| `01-merge` | `go run ./02-concurrency/15-patterns/02-fan-in/01-merge` | Problem: logs come on three channels, but one loop reads one channel. Fix: merge them into one stream |

## Things to remember

- Use one goroutine per input channel. **Close the output when all of them are done.**
- Values from different inputs can come out in any order. Values from one input keep their order.
- **If the reader can stop early, pass a `ctx` to merge,** and send with a `select` that also watches `ctx.Done()`. Otherwise the forward goroutines block forever. [pipeline/02-cancel](../04-pipeline/02-cancel/) shows how.
