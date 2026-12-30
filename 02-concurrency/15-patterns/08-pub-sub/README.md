# Pub/Sub

An event is published once, and every subscriber gets its own copy.

## Why

**Problem:** one event often matters to several parts of a program. When an order is paid, the email, stock and analytics services all need to know. A value on a channel goes to only one reader, so one shared channel can't reach them all.

**Solution:** a hub. Each subscriber gets its own channel, and the hub keeps the list. Publish sends the event into every subscriber's channel. The publisher doesn't need to know who's listening, and a new subscriber is just one more `Subscribe` call.

```mermaid
flowchart TB
  subgraph Problem["Problem: one shared channel"]
    direction LR
    P1["order paid"] --> C1(["one channel"])
    C1 -->|gets it| E1[email]
    C1 -.->|never sees it| S1[stock]
    C1 -.->|never sees it| A1[analytics]
  end
  subgraph Fix["Fix: a hub, one channel each"]
    direction LR
    P2["order paid"] --> H2{{hub}}
    H2 -->|copy| E2[email]
    H2 -->|copy| S2[stock]
    H2 -->|copy| A2[analytics]
  end
  Problem ~~~ Fix
```

## Idioms

| Idiom | What it does | Example |
| --- | --- | --- |
| `type hub struct { mu sync.Mutex; subs []chan T }` | The list of subscribers, guarded by a mutex | [01-broadcast](01-broadcast/), [02-slow-subscriber](02-slow-subscriber/) |
| `Subscribe() <-chan T` | Add a subscriber and give it its own channel, receive-only | [01-broadcast](01-broadcast/), [02-slow-subscriber](02-slow-subscriber/) |
| `for _, ch := range h.subs { ch <- e }` | Publish: send the event to every subscriber | [01-broadcast](01-broadcast/), [02-slow-subscriber](02-slow-subscriber/) |
| `select { case ch <- e: default: missed++ }` | Publish without waiting. A full subscriber misses the event | [02-slow-subscriber](02-slow-subscriber/) |
| `for _, ch := range h.subs { close(ch) }` | Close: every subscriber's `range` loop ends | [01-broadcast](01-broadcast/), [02-slow-subscriber](02-slow-subscriber/) |

## Examples

| Example | Run | What it shows |
| --- | --- | --- |
| `01-broadcast` | `go run ./02-concurrency/15-patterns/08-pub-sub/01-broadcast` | Problem: one shared channel gives each event to only one reader. Fix: each subscriber gets its own channel |
| `02-slow-subscriber` | `go run ./02-concurrency/15-patterns/08-pub-sub/02-slow-subscriber` | Problem: a slow analytics subscriber makes email fall behind too. Fix: drop events for a full subscriber, and count them |

## Fan-out or pub/sub?

Both have one sender and many receivers. They do opposite things with each value.

| | Fan-out | Pub/sub |
| --- | --- | --- |
| Who gets a value | **one** of the workers | **every** subscriber, as a copy |
| Channels | one channel, shared | one channel per subscriber |
| The receivers are | the same, so any can take any job | different, and each does its own thing |
| Use it for | sharing work, like resizing images | spreading news, like "order paid" |

Fan-out shares the work (see [fan-out/01-basic](../01-fan-out/01-basic/)). Pub/sub copies it. If each value should be handled once, use fan-out. If everyone who cares should hear about it, use pub/sub.

## Things to remember

- **Give each subscriber its own channel.** A value sent on a channel is received only once.
- **One slow subscriber can hold up everyone** if Publish waits (`02`). Give each subscriber a buffer, then decide what happens when it's full: drop the event, or disconnect the subscriber.
- **When you drop, count it,** so you know it's happening (`02`).
- Only the hub closes the subscribers' channels, after the last Publish. In a real hub, add `Unsubscribe`, which removes the channel from the list and closes it.
- **Each server has its own hub.** That's fine for this server's own WebSocket clients. For events between services or servers, use Redis PUBLISH and SUBSCRIBE, NATS or Kafka. See [One server or many?](../../README.md#one-server-or-many).
- `close(ch)` also reaches every reader, but it carries no data and works only once. It's for "stop", not for a stream of events (see [channels/02-closing/02-broadcast](../../02-channels/02-closing/02-broadcast/)).
