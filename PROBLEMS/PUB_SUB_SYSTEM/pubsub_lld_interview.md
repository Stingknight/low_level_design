# Pub-Sub System — LLD Interview Explanation Guide

---

## Problem Statement

Design an extensible Publish-Subscribe messaging system that supports multiple publishers, multiple subscribers, topic-based message routing, concurrent message delivery, and clean decoupling between producers and consumers.

---

## The Mental Model: Think Out Loud, Not Just Present

> Interviewers don't just want to hear **what** you designed — they want to see **how** you think.
> The best candidates narrate their reasoning, not just their conclusions.

Structure your walkthrough in these phases:

---

## Phase 1 — Clarify Requirements First *(2–3 minutes)*

Before drawing anything, ask clarifying questions. This signals seniority. Good ones for this problem:

- "Should message delivery be synchronous or asynchronous?"
- "Do we need message persistence — can a late subscriber receive past messages?"
- "Should we support consumer groups (one subscriber in a group receives each message, not all)?"
- "Do we need delivery guarantees — at-least-once, exactly-once, or best-effort?"
- "Should a publisher be locked to one topic, or publish to multiple topics?"
- "Do we need subscriber filtering — e.g., receive only messages matching a pattern?"

Then explicitly say:

> *"I'll scope this to: topic-based routing, multiple publishers and subscribers, real-time in-memory delivery, and thread-safe concurrent access. I'll call out where persistence, delivery guarantees, and consumer groups would hook in."*

This immediately shows you understand the gap between an LLD exercise and a production system like Kafka — and that you can articulate it.

---

## Phase 2 — Start With the Core Entities, Not the System Manager

Most candidates jump straight to a `PubSubSystem` manager class. Don't. Start with the **smallest meaningful units** — `Message`, `Subscriber`, and `Topic`. This shows bottom-up thinking.

**Say something like:**

> "The atomic unit here is `Message` — pure data. `Subscriber` is the consumer contract. `Topic` is the central mediator that connects publishers to subscribers. `Publisher` uses topics to deliver messages. There's no mandatory top-level manager — the system *is* the set of topics, and a `PubSubSystem` is just a convenience registry on top."

Build upward:

```
Message                          ← pure data
Subscriber (interface)           ← consumer contract
  └── ConcreteSubscriber         ← e.g., PrintSubscriber
Topic                            ← mediator: manages subscribers + delivers messages
Publisher                        ← produces messages to topics
PubSubSystem (optional registry) ← convenience wrapper, topic registry
```

---

## Phase 3 — Explain Each Class With Its *Responsibility*, Not Just Its Fields

Don't just list fields. Frame each class around what **decision** it owns.

---

### `Message`

> "`Message` is a pure value object — it holds content and nothing else. It has no knowledge of who sent it, what topic it belongs to, or who receives it. This is intentional. Decoupling the data from the routing means the same message struct works for any topic, any subscriber type, any transport mechanism. If we later add metadata (timestamp, sender ID, priority), we add it here — nothing else changes."

```go
type Message struct {
    Content string
}
```

---

### `Subscriber` (Interface — Observer + Dependency Inversion)

> "`Subscriber` is the **core interface** of the entire design. It defines one contract: `OnMessage(*Message)`. `Topic` depends on this interface, never on concrete types. This is the **Dependency Inversion Principle** — the high-level component (`Topic`) depends on an abstraction, not an implementation. Adding a `DatabaseSubscriber`, `EmailSubscriber`, or `WebhookSubscriber` requires writing one new struct. `Topic` never changes."

```go
type Subscriber interface {
    OnMessage(mess *Message)
}
```

### `Topic`

> "`Topic` is the **heart of the design** — it's both the Subject in the Observer Pattern and the Mediator between publishers and subscribers. It owns the subscriber registry and the `Publish` method. Every design decision in this system flows through `Topic`."

```go
type Topic struct {
    Name        string
    Subscribers map[*Subscriber]struct{}  // set semantics
    mu          sync.RWMutex
}
```

**Methods and their responsibilities:**

| Method | Responsibility |
|---|---|
| `RegisterSubscriber(sub)` | Adds to subscriber set under write lock |
| `RemoveSubscriber(sub)` | Removes from subscriber set under write lock |
| `Publish(message)` | Iterates all subscribers, calls `OnMessage` under read lock |

**Key design point — RWMutex, not Mutex:**

> "I use `sync.RWMutex` instead of a plain `sync.Mutex`. Subscription changes (`Register`/`Remove`) need a write lock. But message delivery (`Publish`) only *reads* the subscriber map — it can hold a read lock, which allows multiple goroutines to publish to the same topic concurrently. With a plain `Mutex`, two publishers on the same topic would block each other unnecessarily. `RWMutex` is the right tool here."

**Key design point — map with empty struct as set:**

> "Subscribers are stored as `map[*Subscriber]struct{}` — this is Go's idiomatic set. It prevents duplicate registrations in O(1), and removal is O(1). A slice would require O(n) scan for deduplication and removal. The map is the right data structure here."

---

### `Publisher`

> "`Publisher` holds a name and a map of topics it publishes to. Its `Publish` method takes a topic and a message string, wraps the string in a `Message`, and calls `topic.Publish`. `Publisher` has no knowledge of subscribers — it only knows about topics. This is the **Publish-Subscribe decoupling**: publishers and subscribers never reference each other."

```go
type Publisher struct {
    Name   string
    Topics map[*Topic]struct{}
}
```

**Key design point to call out:**

> "I could have given `Publisher` a single topic field. Using a map of topics instead means one publisher can broadcast to multiple topics — a natural requirement for real systems. For example, a payment service might publish to both `payment.completed` and `audit.log` topics."

---

### `PubSubSystem` (Registry — optional but clean)

> "`PubSubSystem` is a convenience registry. It's not strictly required — topics could be passed around directly. But in a larger system, having a central registry for topic lookup by name (`map[*Topic]struct{}`) prevents orphaned topics and allows the system to enumerate all active topics. It doesn't own delivery logic — `Topic` does that. `PubSubSystem` just manages the topic lifecycle."

```go
// Optional registry — keeps the entry point clean
type PubSubSystem struct {
    Topics map[string]*Topic
}
```

---

## Phase 4 — Walk Through the Two Core Flows

Always narrate the **happy path** + one **concurrency scenario**.

### Subscribing and Publishing

```
Setup:
    topic := NewTopic("payments")
    sub1  := NewPrintSubscriber("Logger")
    sub2  := NewPrintSubscriber("Auditor")

    topic.RegisterSubscriber(sub1)    // write lock → add sub1 to map
    topic.RegisterSubscriber(sub2)    // write lock → add sub2 to map

    pub := NewPublisher("PaymentService")
    pub.RegisterTopic(topic)

Publishing:
    pub.Publish(topic, "Payment received: ₹500")
        │
        └── topic.Publish(&Message{"Payment received: ₹500"})
                │
                ├── acquire read lock (RLock)
                ├── iterate subscriber map:
                │       sub1.OnMessage(msg) → prints "Logger: Payment received: ₹500"
                │       sub2.OnMessage(msg) → prints "Auditor: Payment received: ₹500"
                └── release read lock (RUnlock)
```

---

### Concurrent Publishers on the Same Topic

```
goroutine 1: pub1.Publish(topic, "msg A")
goroutine 2: pub2.Publish(topic, "msg B")

Both call topic.Publish() simultaneously:
    Both acquire RLock (read locks are shared — both proceed)
    Both iterate subscriber map concurrently
    No race condition on the map read ✓

goroutine 3: topic.RemoveSubscriber(sub1)   (concurrent with goroutine 1 or 2)
    Attempts to acquire WLock
    Blocked until all RLocks release ✓
    Then exclusively writes to map
    No torn reads or writes ✓
```

> "This is why `RWMutex` matters. If we used a plain `Mutex`, goroutines 1 and 2 would serialize even though they're both only reading. `RWMutex` allows concurrent reads and exclusive writes — exactly the access pattern of a pub-sub system."

---

### Edge Case — Removing a Subscriber Mid-Publish

> "If a subscriber unsubscribes while a publish is in progress, `RemoveSubscriber` blocks on the write lock until `Publish` finishes iterating. The unsubscribed subscriber still receives the in-flight message — this is acceptable and expected behavior in real systems. What we guarantee is: **no message is delivered to a subscriber after their unsubscription completes**."

---

## Phase 5 — Patterns Used (Be Ready to Name Them)

### Observer Pattern *(primary)*

> "`Topic` is the Subject. `Subscriber` implementations are Observers. When `topic.Publish()` is called, all registered observers are notified via `OnMessage`. The classic Observer Pattern — but with the key difference that `Topic` depends on the `Subscriber` **interface**, not concrete types. This is Observer done right."

### Publish-Subscribe Pattern *(architectural)*

> "The Observer Pattern describes the mechanism. The Pub-Sub Pattern describes the architecture: publishers and subscribers are **completely decoupled**. The publisher doesn't know who's listening. The subscriber doesn't know who's publishing. `Topic` is the intermediary — this is also the **Mediator Pattern** applied."

### Mediator Pattern

> "`Topic` centralizes all communication. Without it, Publisher would need a direct reference to every Subscriber — an O(n²) coupling problem. With `Topic` as mediator, each publisher references one topic, each subscriber registers with one topic. Coupling is O(n), not O(n²)."

### Strategy / Dependency Inversion

> "`Topic` is programmed to the `Subscriber` interface. At runtime, any concrete subscriber — `PrintSubscriber`, `DatabaseSubscriber`, `WebhookSubscriber` — can be injected. The topic's behavior changes without any code modification. This is **Dependency Inversion** enabling the **Open/Closed Principle**."

---

## Phase 6 — Proactively Mention Extension Points

This is what separates good candidates from great ones. Without being asked, say:

| Extension | Pattern / Mechanism | What you'd say |
|---|---|---|
| Async delivery | Goroutines + channels | "Wrap each `OnMessage` call in a goroutine inside `Publish`. Add a buffered channel per subscriber as a queue to prevent slow subscribers from blocking fast ones." |
| Message persistence / replay | Repository Pattern | "Add a `MessageStore` interface. `Topic.Publish` writes to the store before notifying. Late subscribers can replay from offset — the Kafka model." |
| Delivery guarantees | ACK mechanism | "Add `OnMessage() error`. If it returns an error, retry with backoff. Track delivered message IDs per subscriber for exactly-once." |
| Consumer groups | Group abstraction | "Add a `ConsumerGroup` that wraps multiple subscribers. `Topic` delivers to the group; the group round-robins to one member. This is Kafka's consumer group model." |
| Topic filtering / pattern matching | Decorator or Filter Pattern | "Add a `FilteredSubscriber` that wraps a real subscriber and only calls `OnMessage` if content matches a predicate. Zero changes to `Topic`." |
| Dead letter queue | Fallback handler | "If `OnMessage` panics or errors after N retries, route the message to a `DeadLetterTopic`. Keeps the main flow clean." |

---

## Phase 7 — Trade-offs Most Candidates Miss

### Why synchronous delivery in the core, not async goroutines?

> "Synchronous delivery is simpler to reason about and test. The caller knows the message was delivered before `Publish` returns. For async, I'd wrap calls in goroutines — but then slow subscribers can cause goroutine explosion. The production answer is a bounded goroutine pool per topic, not unlimited goroutine spawning. I start synchronous and call out async as a deliberate upgrade, not an afterthought."

### Why `map[*Subscriber]struct{}` and not `[]*Subscriber`?

> "A slice allows duplicate subscribers — if the same subscriber registers twice, they'd receive every message twice. A map gives set semantics: register is idempotent, remove is O(1), iteration is O(n). The empty struct value costs zero bytes. In Go, this is the canonical set pattern."

### Why does `Publisher` hold `map[*Topic]struct{}` instead of a single topic?

> "Single-topic publishers work for demos. But real publishers emit to multiple topics — a user service might publish to `user.created`, `user.updated`, and `audit.log`. Using a map of topics from the start avoids a breaking API change later. This is **designing for the next requirement**, not just the current one."

### Limitations to call out honestly (shows maturity):

> "This design has no message persistence, no delivery guarantees, no consumer groups, and no message ordering. For a production system, these are critical. I'd position this as the clean LLD foundation — the architecture that Kafka, RabbitMQ, and NATS build on top of with persistence layers and delivery semantics. Knowing what's out of scope is as important as knowing what's in scope."

---

## Design Principles Applied

| Principle | Where Applied |
|---|---|
| **Observer Pattern** | `Topic` notifies all `Subscriber` implementations on publish |
| **Pub-Sub Pattern** | `Publisher` and `Subscriber` are fully decoupled via `Topic` |
| **Mediator Pattern** | `Topic` centralizes delivery — no direct Publisher↔Subscriber coupling |
| **Dependency Inversion** | `Topic` depends on `Subscriber` interface, not concrete types |
| **Open/Closed** | New subscriber types added without modifying `Topic` or `Publisher` |
| **Interface Segregation** | `Subscriber` has one method — minimal, focused contract |
| **Single Responsibility** | `Message` holds data; `Topic` routes; `Publisher` produces; `Subscriber` consumes |
| **Thread Safety** | `sync.RWMutex` — concurrent reads during publish, exclusive writes for subscribe/unsubscribe |


## The One Sentence to Open With

> *"Before I start, let me confirm scope — a Pub-Sub system is one of those problems that can be a 50-line LLD exercise or a distributed system like Kafka. The interesting design decisions are around decoupling, concurrency safety, and extensibility. I'll design the clean in-memory core and call out exactly where persistence, delivery guarantees, and consumer groups would hook in."*

That single sentence signals **systems thinking**, **scope awareness**, and **production experience** all at once. Everything else flows from there.

---

## Quick Reference — Component Interaction

```
                    ┌─────────────┐
                    │  Publisher  │
                    │  (producer) │
                    └──────┬──────┘
                           │ Publish(topic, message)
                           ▼
                    ┌─────────────┐    RegisterSubscriber()
                    │    Topic    │ ◄──────────────────────── Subscriber A
                    │  (mediator) │ ◄──────────────────────── Subscriber B
                    └──────┬──────┘ ◄──────────────────────── Subscriber C
                           │
                           │ OnMessage() called for each subscriber
                    ┌──────┴──────────────────────┐
                    ▼              ▼               ▼
              Subscriber A   Subscriber B   Subscriber C
              (PrintSub)     (DBSub)        (WebhookSub)

Key:
  Publisher  →  knows about Topics, not Subscribers
  Topic      →  knows about Subscribers (via interface), not Publishers
  Subscriber →  knows about Messages only, not Topics or Publishers
```

---

## Concurrency Model at a Glance

```
Topic.mu (sync.RWMutex)

  RegisterSubscriber()  →  mu.Lock()    (exclusive write)
  RemoveSubscriber()    →  mu.Lock()    (exclusive write)
  Publish()             →  mu.RLock()   (shared read — multiple publishers can publish simultaneously)

Result:
  ✓ Two publishers to same topic → concurrent delivery (both hold RLock)
  ✓ Subscribe during publish    → blocks until publish finishes (WLock waits for RLock release)
  ✓ No torn map reads or writes
```

---

*Good luck with your LLD interviews!*
