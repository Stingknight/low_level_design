# Logger System — LLD Interview Explanation Guide

---

## Problem Statement

Design an extensible Logger system that supports configurable log levels, multiple output destinations (console, file, database), runtime config swapping, and thread-safe concurrent logging.

---

## The Mental Model: Think Out Loud, Not Just Present

> Interviewers don't just want to hear **what** you designed — they want to see **how** you think.
> The best candidates narrate their reasoning, not just their conclusions.

Structure your walkthrough in these phases:

---

## Phase 1 — Clarify Requirements First *(2–3 minutes)*

Before drawing anything, ask clarifying questions. This signals seniority. Good ones for this problem:

- "Should the logger be a singleton — one global instance, or can callers create multiple loggers?"
- "Should we support multiple appenders simultaneously, or just one active at a time?"
- "Is log level filtering per-appender, or global to the logger?"
- "Should logging be synchronous or async — can a slow file write block the caller?"
- "Do we need structured logging — JSON output — or formatted strings only?"
- "Should we support log rotation for the file appender?"

Then explicitly say:

> *"I'll scope this to: a singleton logger with a swappable config — one active log level and one active appender at a time. I'll call out where multi-appender, async delivery, and structured logging would hook in."*

This immediately shows you understand the gap between a demo logger and a production system like `zap` or `logrus` — and that you can articulate it.

---

## Phase 2 — Start With the Core Entities, Not the Logger

Most candidates jump straight to `Logger`. Don't. Start with the **smallest meaningful units** — `LogLevel`, `LogMessage`, and `LogAppender`. This shows bottom-up thinking.

**Say something like:**

> "The atomic unit is `LogMessage` — pure data. `LogAppender` is the consumer contract — it defines where messages go. `LoggerConfig` bundles level + appender as a swappable unit. `Logger` is the singleton that owns config and dispatches messages. There's no mandatory complexity — everything flows from the `LogAppender` interface."

Build upward:

```
LogLevel                         ← pure enum, no behaviour
LogMessage                       ← pure value object — data + formatting
LogAppender (interface)          ← core extensibility contract
  ├── ConsoleAppender            ← writes to stdout
  ├── FileAppender               ← appends to a file
  └── DatabaseAppender           ← inserts into SQL table
LoggerConfig                     ← groups level + appender as one swappable unit
Logger (singleton)               ← owns config, dispatches, thread-safe
```

---

## Phase 3 — Explain Each Class With Its *Responsibility*, Not Just Its Fields

Don't just list fields. Frame each class around what **decision** it owns.

---

### `LogLevel`

> "`LogLevel` is a pure enum — it carries no state and no behaviour except a `String()` method for formatting. Using `iota` in Go gives us integer comparison for free: `if level < config.Level { return }` is the entire filtering logic. The ordering matters — Debug=0, Fatal=4 — because the filter is a single integer comparison, not a switch."

```go
type LogLevel int

const (
    LogLevelDebug LogLevel = iota
    LogLevelInfo
    LogLevelWarning
    LogLevelError
    LogLevelFatal
)

func (l LogLevel) String() string {
    return [...]string{"DEBUG", "INFO", "WARNING", "ERROR", "FATAL"}[l]
}
```

---

### `LogMessage`

> "`LogMessage` is a pure value object — it holds data and knows how to format itself. That's the limit of its responsibility. It has no knowledge of where it's going — file, console, database. This is intentional. The `String()` method centralises formatting so every appender gets the same output format. If you want JSON output later, you add a `JSON()` method here — nothing else changes."

```go
type LogMessage struct {
    Level     LogLevel
    Message   string
    Timestamp int64
}

func (m *LogMessage) String() string {
    return fmt.Sprintf("[%s] %d - %s", m.Level, m.Timestamp, m.Message)
}
```

---

### `LogAppender` (Interface — Strategy + Dependency Inversion)

> "`LogAppender` is the **core extensibility contract**. One method: `Append(*LogMessage) error`. `Logger` and `LoggerConfig` both depend on this interface, never on concrete types. This is the **Dependency Inversion Principle** — the high-level component depends on an abstraction, not an implementation. Adding a `SlackAppender`, `CloudWatchAppender`, or `WebhookAppender` means writing one struct with one method. `Logger` never changes."

```go
type LogAppender interface {
    Append(message *LogMessage) error
}
```

**Why does it return `error`?**

> "Appenders can fail — file permission denied, database connection dropped. Returning `error` from `Append` lets the caller decide how to handle it. The Logger's `log()` method propagates it up. In production you might swallow it, route to a fallback appender, or add retry logic — but the contract is already correct."

**Why one method, not more?**

> "A single-method interface is the smallest possible contract. It follows **Interface Segregation** — implementations only need to implement what they actually use. If we add `OnError` or `Flush` later, we'd create a separate interface rather than bloating this one."

---

### `LoggerConfig`

> "`LoggerConfig` groups `level` and `appender` as a **single swappable unit**. This is a subtle but important choice. If `Logger` stored these as separate fields, updating both atomically under a mutex would require holding the write lock across two assignments. With `LoggerConfig`, `SetConfig` swaps a single pointer — one atomic write. The old config is garbage collected. This is the **immutable config swap** pattern."

```go
type LoggerConfig struct {
    Level    LogLevel
    Appender LogAppender
}
```

---

### `Logger` (Singleton — `sync.Once` + `sync.RWMutex`)

> "`Logger` is a singleton via `sync.Once`. `GetLogger()` is safe to call from any goroutine — `sync.Once` guarantees the instance is initialised exactly once, no double-checked locking needed. The `RWMutex` serves a different purpose: protecting config reads during concurrent logging. `log()` holds `RLock` — multiple goroutines can log simultaneously. `SetConfig` holds `Lock` — exclusive write. This is exactly the right mutex choice for a config that is read frequently and changed rarely."

```go
type Logger struct {
    config *LoggerConfig
    mu     sync.RWMutex
}

var (
    instance *Logger
    once     sync.Once
)

func GetLogger() *Logger {
    once.Do(func() {
        instance = &Logger{
            config: NewLoggerConfig(LogLevelInfo, NewConsoleAppender()),
        }
    })
    return instance
}
```

**Key design point — capture appender outside the lock:**

```go
func (l *Logger) log(level LogLevel, message string) error {
    l.mu.RLock()
    if level < l.config.Level {
        l.mu.RUnlock()
        return nil
    }
    appender := l.config.Appender  // ← capture under lock
    l.mu.RUnlock()                 // ← release BEFORE calling Append

    logMessage := NewLogMessage(level, message)
    return appender.Append(logMessage)
}
```

> "The appender is captured under the read lock, then called *outside* the lock. This means `Append` doesn't hold the lock — a slow database write won't block other goroutines from logging. This is the right pattern."

---

## Phase 4 — Walk Through the Two Core Flows

### Normal logging call

```
caller: logger.Info("payment received")
  │
  └── Logger.log(LogLevelInfo, "payment received")
          │   
          ├── mu.RLock()
          ├── if LogLevelInfo < config.Level → skip (filtered out)
          ├── appender := config.Appender   ← capture under lock
          ├── mu.RUnlock()
          │
          ├── NewLogMessage(LogLevelInfo, "payment received")
          └── appender.Append(msg)
                  └── (ConsoleAppender) fmt.Println("[INFO] 1714000000 - payment received")
```

---

### Hot config swap mid-execution

```
goroutine 1: logger.Info("msg A")     → holds RLock, reads config → ConsoleAppender
goroutine 2: logger.SetConfig(newCfg) → wants WLock, blocks until RLock releases
goroutine 3: logger.Info("msg B")     → wants RLock, blocks until WLock releases

Result:
  "msg A" goes to console (old config)
  "msg B" goes to file (new config)
  No torn reads. No partial config state. ✓
```

---

## Phase 5 — Patterns Used (Be Ready to Name Them)

### Singleton Pattern *(creational)*

> "`Logger` uses `sync.Once` for lazy, goroutine-safe singleton initialisation. `sync.Once` is Go's idiomatic replacement for double-checked locking — cheaper and impossible to get wrong."

### Strategy Pattern *(behavioural)*

> "`LogAppender` is the strategy. `Logger` is configured with a strategy for *where* to write. Swap the strategy at runtime via `SetConfig` — the logger's core logic never changes. `ConsoleAppender`, `FileAppender`, and `DatabaseAppender` are concrete strategies."

### Dependency Inversion *(SOLID)*

> "`LoggerConfig` holds a `LogAppender` interface, not a concrete type. The high-level policy (`Logger`) depends on an abstraction. New appender types are added without modifying any existing code — this is **Open/Closed** enabled by **Dependency Inversion**."

### Value Object *(domain-driven)*

> "`LogMessage` is an immutable data carrier — no identity, no side effects, safe to pass across goroutines. Formatting logic lives here so all appenders share consistent output."

### Immutable Config Swap *(concurrency pattern)*

> "`LoggerConfig` is treated as immutable once created. `SetConfig` replaces the entire config pointer atomically. No partial state is ever visible to concurrent readers."

---

## Phase 6 — Proactively Mention Extension Points

This is what separates good candidates from great ones. Without being asked, say:

| Extension | Pattern / Mechanism | What you'd say |
|---|---|---|
| **Multi-appender** | Fan-out / Composite | "Change `LoggerConfig.Appender` to `[]LogAppender` and iterate in `log()`. Zero changes to any appender. Or add a `MultiAppender` that wraps a slice — same interface, single entry point." |
| **Async logging** | Goroutines + buffered channels | "Wrap `appender.Append(msg)` in a goroutine. Add a bounded channel per appender as a queue to prevent goroutine explosion on slow destinations." |
| **Log rotation** | State in `FileAppender` | "`FileAppender` gets a `maxSizeBytes` field. Before each write, check file size — if exceeded, rename and open a new file. No changes to `Logger` or the interface." |
| **Structured / JSON output** | Method on `LogMessage` | "Add `JSON() string` to `LogMessage`. Appenders that need JSON call `msg.JSON()` instead of `msg.String()`. Open/Closed — no existing code changes." |
| **Per-appender log levels** | Level moves into appender | "Move `Level` from `LoggerConfig` into each appender implementation. The 
| **Dead letter / fallback** | Decorator on `LogAppender` | "Wrap any appender in a `FallbackAppender`. If the primary's `Append` returns an error, route to a `ConsoleAppender`. No changes to existing implementations." |

---

## Phase 7 — Trade-offs Most Candidates Miss

### Why open/close the file on every `Append` in `FileAppender`?

> "The current implementation opens the file per write — simple, safe, no dangling file handles, no close-on-shutdown needed. The trade-off is syscall overhead per message. In a high-throughput system you'd hold the file open and buffer writes, flushing on a ticker or when the buffer fills. That's a `bufio.Writer` wrapping a persistent `*os.File`. I'd call that out as an upgrade, not a default."


### Why `sync.Once` over `init()` for the singleton?

> "`init()` runs at package load time — you can't control when, and you can't inject config. `sync.Once` is lazy — the logger is initialised on first use, with the default config. If you later want to inject a test config before any log call, `sync.Once` gives you that window. `init()` does not."

### Why `RWMutex` instead of plain `Mutex`?

> "Log calls are read-heavy — many goroutines logging simultaneously. `RLock` is shared; multiple callers hold it at the same time. `Lock` (for `SetConfig`) is exclusive and rare. A plain `Mutex` would serialise every log call unnecessarily. `RWMutex` is the right tool when reads dominate writes."

### Limitations to call out honestly (shows maturity):

> "This design has no log persistence beyond what the OS provides, no delivery guarantees, no async buffering, and no log rotation. For a production system, these matter. I'd position this as the clean LLD foundation — the architecture that `zap`, `logrus`, and `log4j` build on top of with performance layers and ecosystem integrations. Knowing what's out of scope is as important as knowing what's in scope."

---

## The One Sentence to Open With

> *"Before I start, let me confirm scope — a logger is deceptively simple on the surface, but the interesting design decisions are around making the destination swappable at runtime, keeping the filtering efficient, and making the whole thing safe for concurrent use without over-locking. I'll design the clean extensible core and call out exactly where async delivery, multi-appender fan-out, and structured logging would hook in."*

That single sentence signals **systems thinking**, **scope awareness**, and **production experience** all at once.

---

## Quick Reference — Component Interaction

```
                    ┌──────────────────┐
                    │  GetLogger()     │  ← sync.Once singleton
                    │  Logger          │
                    │  mu: RWMutex     │
                    └────────┬─────────┘
                             │ holds *LoggerConfig
                    ┌────────▼─────────┐
                    │  LoggerConfig    │
                    │  level LogLevel  │
                    │  appender ──────────────────────────────┐
                    └──────────────────┘                      │
                                                              ▼
                                                    ┌──────────────────┐
                                                    │  «interface»     │
                                                    │  LogAppender     │
                                                    │  Append(*Msg)    │
                                                    └────────┬─────────┘
                                                             │ implements
                                          ┌──────────────────┼──────────────────┐
                                          ▼                  ▼                  ▼
                                  ConsoleAppender      FileAppender     DatabaseAppender
                                  (no fields)          (filePath)       (db *sql.DB)
```

---

## Concurrency Model at a Glance

```
Logger.mu (sync.RWMutex)

  SetConfig()  →  mu.Lock()    (exclusive write — rare)
  log()        →  mu.RLock()   (shared read — captures appender ptr, then releases)
  Append()     →  called OUTSIDE the lock (slow I/O never blocks other goroutines)

Result:
  ✓ Multiple goroutines logging simultaneously → concurrent (all hold RLock)
  ✓ SetConfig during active logging → blocks until all RLocks release (WLock waits)
  ✓ Slow database write → does not block other goroutines (called after RUnlock)
  ✓ No torn config reads
```

