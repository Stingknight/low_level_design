# Snake and Ladder — LLD Interview Explanation Guide

---

## Problem Statement

Design an extensible Snake and Ladder game that supports multiple players, a configurable board, snake/ladder rules, and a clean game loop.

---

## The Mental Model: Think Out Loud, Not Just Present

> Interviewers don't just want to hear **what** you designed — they want to see **how** you think.
> The best candidates narrate their reasoning, not just their conclusions.

Structure your walkthrough in these phases:

---

## Phase 1 — Clarify Requirements First *(2–3 minutes)*

Before drawing anything, ask clarifying questions. This signals seniority. Good ones for this problem:

- "Is the board size fixed at 100, or should it be configurable?"
- "Are the snake and ladder positions hardcoded or provided at runtime?"
- "Should we support multiple concurrent game sessions, or just one at a time?"

Then explicitly say:

> *"I'll scope this to: a configurable board, multiple players, dice rolling, snake/ladder rule application, and a game loop with a win condition. I'll call out extension points as I go."*

This shows you can scope ambiguity rather than just diving in.

---

## Phase 2 — Start With the Core Entities, Not the Game Manager

Most candidates jump straight to `SnakeAndLadderGame`. Don't. Start with the **smallest meaningful units** — `Snake`, `Ladder`, and `Player`. This shows bottom-up thinking.

**Say something like:**

> "The atomic units here are `Snake`, `Ladder`, and `Player`. They're pure data holders with no cross-dependencies. Once those are clear, `Board` composes them, and `Game` orchestrates everything. This bottom-up layering keeps each class focused."

Build upward:

```
Snake / Ladder / Player / Dice → Board → SnakeAndLadderGame
```

---

## Phase 3 — Explain Each Class(Structs) With Its *Responsibility*, Not Just Its Fields

Don't just list fields. Frame each class around what **decision** it owns.

---

### `Snake`

> "`Snake` is a pure value object. It holds a `start` (head) and `end` (tail) position. It has no behavior — it doesn't move players. That responsibility belongs to `Board`. This is **Single Responsibility** — `Snake` only *represents* a snake, it doesn't *act* on one."

```
Snake
+ start: int   // head — where player lands
+ end: int     // tail — where player is sent
```

---

### `Ladder`

> "`Ladder` is symmetric to `Snake` — same structure, opposite effect. Both are kept as separate types rather than a single `BoardElement` type because their *semantics* differ. Merging them would require type flags and conditionals, which breaks **Open/Closed**."

```
Ladder
+ start: int   // bottom — where player lands
+ end: int     // top — where player is sent
```

---

### `Player`

> "`Player` stores name and current position. It doesn't move itself — the game loop moves it. This is **Tell Don't Ask** in reverse: `Game` tells `Player` where it is, rather than `Player` deciding its own movement. Position is state, not behavior."

```
Player
+ name: string
+ position: int
```

---

### `Dice`

> "`Dice` has exactly one job: generate a random number between 1 and 6. By isolating this in its own class, I can swap it for a **loaded dice** (for testing) or a **multi-dice** variant without touching game logic. This is the **Strategy Pattern** at its simplest."

```
Dice
+ roll(): int    // returns random int in [1, 6]
```

---

### `Board`

> "`Board` is the most important class to explain well. It owns the board size, the list of snakes, and the list of ladders. Its key method is `getNewPosition(currentPos)` — given where a player lands, return where they actually end up after applying snake/ladder rules. Critically, **`Board` encapsulates this rule logic** so `Game` never has to inspect snakes or ladders directly. This is the **Tell Don't Ask** principle."

```
Board
+ size: int
+ snakes: []*Snake
+ ladders: []*Ladder

+ getNewPosition(position: int): int
    // check if position is a snake head → return snake tail
    // check if position is a ladder bottom → return ladder top
    // otherwise → return position unchanged
```

**Key trade-off to mention:**

> "I could have stored snakes and ladders in a `HashMap<int, int>` for O(1) lookup instead of iterating a list. I'd mention that as an optimization — map from `start → end` for both, and resolve in O(1). But I'd start with the list for clarity and optimize when asked."

---

### `SnakeAndLadderGame`

> "`Game` is the orchestrator. It holds references to `Board`, all `Player`s, the `Dice`, and a `currentPlayer` index. Its `play()` method runs the game loop. It's the only class that coordinates between all others — which is why every other class is kept ignorant of `Game`. This prevents circular dependencies."

```
SnakeAndLadderGame
+ Board: *Board
+ Players: []*Player
+ Dice: *Dice
+ currentPlayer: int

+ isGameOver(): bool
+ play()
```

---

## Phase 4 — Walk Through the Two Core Flows

Always narrate the **happy path** + one **edge case**.

### One Turn of the Game Loop

```
play():
    while !isGameOver():
        player = Players[currentPlayer]
        roll   = Dice.roll()
        newPos = player.position + roll

        if newPos <= Board.size:
            newPos = Board.getNewPosition(newPos)
            player.position = newPos

        if player.position == Board.size:
            print(player.name + " wins!")
            return

        currentPlayer = (currentPlayer + 1) % len(Players)
```

> "Notice that `Game` never checks snakes or ladders directly — it just asks `Board` for the resolved position. This is **encapsulation** in action."

---

### Edge Case — Rolling Past 100

> "If `player.position + roll > 100`, the player doesn't move that turn. This is the standard rule. I handle it with a simple bounds check before calling `getNewPosition`. I'd ask the interviewer to confirm this rule since some variants allow wrap-around."

```
if newPos <= Board.size:
    player.position = Board.getNewPosition(newPos)
// else: skip turn, position unchanged
```

---

## Phase 5 — Proactively Mention Extension Points

This is what separates good candidates from great ones. Without being asked, say:

| Extension | Pattern | What you'd say |
|---|---|---|
| Multiple dice | Strategy Pattern | "Inject a `DiceStrategy` — supports 1 die, 2 dice, or weighted dice without changing `Game`." |
| Board size configurability | Constructor injection | "Pass `size`, `snakes[]`, `ladders[]` at construction — no hardcoding." |
| Turn time limits | Observer / Timer | "Add a `TurnTimer` that fires an event if a player doesn't roll within N seconds." |
| Concurrent game sessions | Session ID + factory | "Wrap each `SnakeAndLadderGame` in a session object managed by a `GameSessionManager`." |
| O(1) snake/ladder lookup | HashMap optimization | "Replace lists with `Map<int,int>` for instant position resolution — important at scale." |

---

## Phase 6 — The Trade-Off Most Candidates Miss

**Why `Snake` and `Ladder` are separate classes instead of a shared `BoardElement`:**

> "I could have created one `BoardElement` class with a `type` enum (SNAKE or LADDER). That reduces two classes to one. But then `getNewPosition` needs a conditional on type — and every new element type (say, a teleporter) adds another branch. Separate classes means each element is **self-describing** and `Board` can be extended without modification. That's **Open/Closed**."

**And why `Board.getNewPosition()` is the right API:**

> "An alternative design puts the snake/ladder check inside `Game`. That would mean `Game` iterates snakes and ladders directly — which leaks `Board`'s internals upward. Keeping it in `Board` means `Game` stays thin and `Board` stays the single source of truth for position rules. This is **Tell Don't Ask**."

---

## Design Principles Applied

| Principle | Where Applied |
|---|---|
| **Single Responsibility** | `Dice` only rolls; `Board` only resolves positions; `Game` only orchestrates |
| **Open/Closed** | New board elements (teleporter, wormhole) extend without modifying `Board` |
| **Encapsulation** | `Board.getNewPosition()` hides all snake/ladder logic from `Game` |
| **Tell Don't Ask** | `Game` tells `Board` to resolve a position; never inspects internals |
| **Composition** | `Game` composes `Board`, `Dice`, and `Players` — no inheritance needed |
| **Strategy (light)** | `Dice` can be swapped for any roll implementation |

---

## What Interviewers Are Actually Evaluating

| What They Observe | What They're Testing |
|---|---|
| You clarify board size and rules upfront | Requirement gathering |
| You start from `Snake/Ladder/Player`, not `Game` | Structured bottom-up thinking |
| You explain *why* `Board` owns `getNewPosition` | Encapsulation & Tell Don't Ask |
| You mention HashMap optimization unprompted | Performance awareness |
| You handle the "roll past 100" edge case | Defensive design |
| You mention dice swappability for testing | Testability mindset |


---

## The One Sentence to Open With

> *"Before I start, let me confirm scope — Snake and Ladder sounds simple, but depending on requirements it can grow to include sessions, timers, leaderboards, and networked play. I'll design the core cleanly and call out where each extension would hook in."*

That single sentence signals **confidence**, **foresight**, and **communication skills** all at once. Everything else flows from there.

---
