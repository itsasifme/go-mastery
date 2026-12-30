# Graceful Shutdown

When the program is told to stop, it stops taking new work and finishes or saves what's running before it exits.

## Why

**Problem:** servers get stopped all the time: on every deploy, when Kubernetes moves a pod, or when you press Ctrl+C. By default, Go kills the program right away on these signals. A request gets cut off halfway, a job in memory is lost, and a file is left half-written.

**Solution:** catch the signal with `signal.NotifyContext`, which gives you a `ctx` that's done when the signal comes. Then shut down in order. Stop taking new work, let the running work finish, and wait for it. If it takes too long, stop it and save its progress, then exit before you get killed.

```mermaid
flowchart TB
  subgraph Problem["Problem: killed right away"]
    direction LR
    K1[SIGTERM] --> E1["program exits"]
    E1 -.-> W1["work in progress: lost"]
  end
  subgraph Fix["Fix: signal.NotifyContext"]
    direction LR
    K2[SIGTERM] --> X2["ctx done"]
    X2 --> N2["stop taking new work"]
    N2 --> F2["let running work finish"]
    F2 -->|"too slow"| S2["stop it, save progress"]
    F2 --> E2[exit]
    S2 --> E2
  end
  Problem ~~~ Fix
```

## Idioms

| Idiom | What it does | Example |
| --- | --- | --- |
| `signal.NotifyContext(ctx, os.Interrupt, syscall.SIGTERM)` | A `ctx` that's done on Ctrl+C or SIGTERM | [01-drain-queue](01-drain-queue/), [02-grace-period](02-grace-period/) |
| `<-ctx.Done(); stop()` | Wait for the signal, then let a second Ctrl+C kill the program right away | [01-drain-queue](01-drain-queue/), [02-grace-period](02-grace-period/) |
| `defer close(queue)` in the producer | Stop taking work, and tell the workers no more is coming | [01-drain-queue](01-drain-queue/) |
| `for job := range queue` in the workers | Finish every job already in the queue, then return | [01-drain-queue](01-drain-queue/) |
| A second `ctx` for the work | SIGTERM starts the shutdown, but the work only stops when this one is done | [02-grace-period](02-grace-period/) |
| `select { case <-allDone: case <-time.After(grace): }` | Wait for the work, but only up to the grace period | [02-grace-period](02-grace-period/) |

## Examples

| Example | Run | What it shows |
| --- | --- | --- |
| `01-drain-queue` | `go run ./02-concurrency/15-patterns/06-graceful-shutdown/01-drain-queue` | Problem: the code only catches Ctrl+C, so SIGTERM kills it, and taken orders are lost. Fix: catch SIGTERM too, then ship every order already taken |
| `02-grace-period` | `go run ./02-concurrency/15-patterns/06-graceful-shutdown/02-grace-period` | Problem: Kubernetes kills a long job halfway after SIGTERM. Fix: wait up to a grace period, then stop it so it saves its progress |

## Things to remember

- **Catch `syscall.SIGTERM`, not only `os.Interrupt`.** Ctrl+C sends SIGINT. Kubernetes, Docker and systemd send SIGTERM (`01`).
- **Shut down in order:** stop taking new work, finish or save the running work, close what's left (like the database pool), then exit.
- **Only the sender closes the queue.** Workers drain it with `range`, so nothing that was accepted is lost (`01`).
- **Have a deadline.** Kubernetes waits 30 seconds by default, then sends SIGKILL, which can't be caught. Keep your grace period shorter than that (`02`).
- Call `stop()` right after the signal comes, so a second Ctrl+C quits right away.
- **A job that may be stopped must save its progress,** or be safe to run again from the start.
- Work that's only in memory is lost if the program crashes anyway. If it must never be lost, keep it in a real queue or the database.
- For an HTTP server, `srv.Shutdown(ctx)` does the same: it stops taking new requests and waits for the running ones until `ctx` is done.
