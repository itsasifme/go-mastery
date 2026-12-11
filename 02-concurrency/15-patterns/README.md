# Patterns

Common ways to build things with goroutines and channels.

The topics before this one each teach one tool. This one puts them together.

## Why

**Problem:** goroutines and channels are simple on their own. But real programs ask the same questions again and again. How many goroutines should you start? Who closes which channel? How do results come back? What happens when one side is slower than the other?

**Solution:** a few well-known patterns. Each one answers one of those questions. They also fit together. A worker pool is fan-out plus fan-in, and a pipeline step can have its own workers.

## Patterns

| Pattern | Use it when |
| --- | --- |
| [Fan-out](01-fan-out/) | One stream of work is too slow for one goroutine, so several goroutines share it |
| [Fan-in](02-fan-in/) | Values come from several channels, and you want to read them in one loop |
| [Worker pool](03-worker-pool/) | You have many jobs and want a fixed limit on how many run at once. It's fan-out plus fan-in |
| [Pipeline](04-pipeline/) | The work has several steps, and each step can work on a different item at the same time |
| [Backpressure](05-backpressure/) | A fast producer meets a slow consumer, and you must choose: wait, drop, or reject |
| [Graceful shutdown](06-graceful-shutdown/) | The program gets stopped, like during a deploy, and must finish or save its work before it exits |
| [Rate limit](07-rate-limit/) | Calls must stay under so many per second, like a partner API's limit or your API's limit per client |
| [Pub/sub](08-pub-sub/) | Every subscriber must get its own copy of each event, not just one of them |

## Things to remember

- **Every goroutine needs a clear way to stop.** Otherwise it leaks.
- **Catch SIGTERM and shut down in order:** stop taking work, finish what's running, then exit (see [graceful-shutdown/01-drain-queue](06-graceful-shutdown/01-drain-queue/)).
- Only the sender closes a channel, and only after all sending is done (see [worker-pool/01-basic](03-worker-pool/01-basic/)).
- **Pass a `ctx` when the reader can stop early,** so every goroutine behind it stops too (see [pipeline/02-cancel](04-pipeline/02-cancel/)).
- Use errgroup when one failure should stop the whole group (see [pipeline/04-errors](04-pipeline/04-errors/)).
- **Fan-out shares the work. Pub/sub copies it** (see [pub-sub/01-broadcast](08-pub-sub/01-broadcast/)).
- **A rate limit or a pub/sub hub only works inside one server.** With many servers, use Redis, NATS or the API gateway (see [One server or many?](../README.md#one-server-or-many)).
