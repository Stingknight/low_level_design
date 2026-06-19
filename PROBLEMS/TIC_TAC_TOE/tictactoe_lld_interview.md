# Tic-Tac-Toe — LLD Interview Explanation Guide

---

## Problem Statement

Design a clean, extensible Tic-Tac-Toe game that supports two players, a 3×3 board, move validation, win/draw detection, and a structured game loop.

---

## The Mental Model: Think Out Loud, Not Just Present

> Interviewers don't just want to hear **what** you designed — they want to see **how** you think.
> The best candidates narrate their reasoning, not just their conclusions.

Structure your walkthrough in these phases:

---

## Phase 1 — Clarify Requirements First *(2–3 minutes)*

Before drawing anything, ask clarifying questions. This signals seniority. Good ones for this problem:

- "Is this always 2 players, or should we support Player vs AI?"
- "Is the board always 3×3, or should size be configurable?"
- "Do we need undo/redo support?"
- "Do we need multiple rounds, or just a single game session?"

Then explicitly say:

> *"I'll scope this to: a 3×3 board, two human players, move validation, win/draw detection I'll note exactly where AI, undo, or larger boards would hook in."*

This shows you can scope ambiguity rather than just diving in.

---

## Phase 2 — Start With the Core Entities, Not the Game Manager

Most candidates jump straight to `Game`. Don't. Start with the **smallest meaningful units** — `Player` and `Board`. This shows bottom-up thinking.

**Say something like:**

> "The atomic units here are `Player` and `Board`. `Player` is pure data. `Board` owns all grid logic. Once those are solid, `Game` just orchestrates them — it's intentionally thin. This layering keeps each struct focused on one job."

Build upward:

```
Player / Board → Game → Run()
```

---

## Phase 3 — Explain Each Class With Its *Responsibility*, Not Just Its Fields

Don't just list fields. Frame each class around what **decision** it owns.

---

### `Player`

> "`Player` is a pure value object. It holds a name and a symbol (`X` or `O`). It has no behavior — it doesn't place moves, it doesn't check wins. That's intentional. Player is **data**, not an actor. This keeps it open to extension — an `AIPlayer` can be added later without touching `Board` or `Game`."

```go
type Player struct {
    Name   string
    Symbol rune
}
```

---

### `Board`

> "`Board` is the most important class to get right. It owns the grid, move count, move validation, and win detection. The key design decision is: **`Board` is self-governing**. `Game` never reads the grid directly — it asks `Board` questions like `HasWinner()` and `IsFull()`. This is the **Tell Don't Ask** principle."

```go
type Board struct {
    Grid       [3][3]rune
    MovesCount int
}
```

**Methods and their responsibilities:**

| Method | Responsibility |
|---|---|
| `InitializeBoard()` | Fills grid with `'-'`, resets move count |
| `MakeMove(row, col, symbol)` | Validates bounds + occupancy, places symbol, returns error |
| `IsFull()` | Returns true when `MovesCount == 9` |
| `HasWinner()` | Checks all rows, columns, and both diagonals |
| `PrintBoard()` | Renders grid to console — isolated here, not in `Game` |

**Key point to call out on `MakeMove`:**

> "`MakeMove` returns an `error` instead of a `bool`. This is **defensive programming** — the caller gets a meaningful message (`'invalid move!'`), not just a silent false. `Game` can then display it and re-prompt without crashing."

**Key point to call out on `HasWinner`:**

> "Win detection lives entirely in `Board`, not `Game`. `Board` knows the grid — it's the right owner of this logic. If `Game` checked win conditions, it would need to read `Board`'s internals, which breaks encapsulation."

---

### `Game`

> "`Game` is the orchestrator. It holds two players, the board, the dice, and a `currentPlayer` pointer. Its `Play()` method defines the game loop skeleton: print → prompt → move → check → switch. `Game` never inspects the grid directly — it only calls `Board`'s public methods. This keeps `Game` thin and `Board` self-contained."

```go
type Game struct {
    Player1       *Player
    Player2       *Player
    Board         *Board
    CurrentPlayer *Player
}
```

**One subtle design decision to highlight:**

> "After the loop ends, I call `switchPlayer()` once before printing the winner. This is because the switch happens *after* every valid move — so when `HasWinner()` returns true, `currentPlayer` has already been switched to the next player. Switching back once gives us the actual winner. It's a small detail, but interviewers notice it."

```go
if g.Board.HasWinner() {
    g.switchPlayer() // switch back to the winner
    fmt.Printf("%s wins!\n", g.CurrentPlayer.Name)
}
```

---

### `Run()` — Entry Point

> "`Run()` is the composition root. It creates players, creates the game, and starts it. It's a single function that wires everything together. Keeping this separate means `Game` is never responsible for constructing its own dependencies — that's **Dependency Injection** at its simplest."

```go
func Run() {
    player1 := NewPlayer("Player 1", 'X')
    player2 := NewPlayer("Player 2", 'O')
    game := NewGame(player1, player2)
    game.Play()
}
```

---

## Phase 4 — Walk Through the Two Core Flows

Always narrate the **happy path** + one **failure case**.

### One Turn of the Game Loop

```
Play():
    print board
    while board is not full AND no winner:
        prompt currentPlayer for row, col
        attempt Board.MakeMove(row, col, symbol)
            if error → print error, re-prompt (continue)
        print board
        switchPlayer()

    if HasWinner():
        switchPlayer()   // back to winner
        print winner
    else:
        print draw
```

---

### Edge Case — Invalid Move

> "If a player enters an already-occupied cell or an out-of-bounds index, `MakeMove` returns an error. `Game` prints it and loops back with `continue` — the player gets another chance. The board state is unchanged. This is clean **error propagation** without exceptions or panics."

```go
err := g.Board.MakeMove(row, col, g.CurrentPlayer.Symbol)
if err != nil {
    fmt.Println(err.Error())
    continue   // re-prompt, don't switch player
}
```

---

## Phase 5 — Patterns Already in the Design

Be ready to name patterns you've *already used* before the interviewer asks.

### Factory / Constructor Pattern

> "I've used `NewPlayer()`, `NewBoard()`, and `NewGame()` instead of raw struct literals. This ensures proper initialization is always done correctly — for example, `NewBoard()` calls `InitializeBoard()` so the grid is never accidentally uninitialized. Object creation is encapsulated."

### Single Responsibility Principle

> "`Player` stores data. `Board` manages grid and rules. `Game` manages turns and flow. None of them overlap. If win detection changes, I touch only `Board`. If the turn flow changes, I touch only `Game`."

### State Machine (implicit)

> "The game is a simple state machine. The state is `currentPlayer`. The transition is `switchPlayer()` after each valid move. There are exactly two states — Player 1's turn and Player 2's turn — alternating until a terminal condition is reached."

### Template Method (implicit)

> "`Play()` defines a fixed skeleton: print → prompt → move → check → switch. The steps are always the same. This is the **Template Method** pattern — and it's the natural hook point for extending to AI: swap out the input step without changing the loop structure."

---

## Phase 6 — Proactively Mention Extension Points

This is what separates good candidates from great ones. Without being asked, say:

| Extension | Pattern | What you'd say |
|---|---|---|
| Human vs AI | Strategy Pattern | "Extract an `InputProvider` interface with `GetMove()`. `HumanInput` reads from stdin, `AIInput` runs minimax. `Game` never changes." |
| Undo / Redo | Command Pattern | "Each `MakeMove` becomes a `Command` object stored in a history stack. Undo pops the stack and reverses the move." |
| Real-time UI updates | Observer Pattern | "Board emits a `MoveEvent` after each move. UI components subscribe and re-render. Board stays decoupled from display." |
| Configurable board size | Constructor injection | "Pass `size int` to `NewBoard()`. Win detection generalizes to N-in-a-row. Existing API unchanged." |
| Multiple rounds | Session wrapper | "Wrap `Game` in a `Session` with a score tracker. `Run()` loops sessions until a score threshold is reached." |

---

## Phase 7 — The Trade-Off Most Candidates Miss

**Why `HasWinner()` lives in `Board` and not `Game`:**

> "I could have put win-checking in `Game` — it has access to `Board.Grid`. But that would mean `Game` is reading `Board`'s internals to make a decision that `Board` already has all the information for. That's **Ask Don't Tell** — the wrong direction. `Board` owns the grid, so `Board` owns the answer to 'is there a winner?' This is the **Tell Don't Ask** principle."

**Why `MakeMove` returns `error` instead of `bool`:**

> "A `bool` tells the caller *that* it failed. An `error` tells them *why*. For a console game this matters for user-facing messages. For a networked game it matters even more — the client needs a reason code. Starting with `error` is the more extensible choice with zero downside."

---

## Design Principles Applied

| Principle | Where Applied |
|---|---|
| **Single Responsibility** | `Board` owns grid logic; `Game` owns turn flow; `Player` is pure data |
| **Tell Don't Ask** | `Game` asks `Board.HasWinner()`, never reads `Grid` directly |
| **Encapsulation** | All move validation and win detection hidden inside `Board` |
| **Dependency Injection** | `NewGame(player1, player2)` — `Game` doesn't construct its own players |
| **Factory Pattern** | `NewBoard()`, `NewPlayer()`, `NewGame()` ensure safe initialization |

---

## What Interviewers Are Actually Evaluating

| What They Observe | What They're Testing |
|---|---|
| You clarify board size and player count upfront | Requirement gathering |
| You start from `Player` and `Board`, not `Game` | Structured bottom-up thinking |
| You explain *why* `HasWinner()` belongs in `Board` | Encapsulation & Tell Don't Ask |
| You name the subtle `switchPlayer()` post-loop trick | Attention to detail |
| You handle invalid moves with `error`, not `bool` | Defensive design |
| You name the Strategy hook for AI unprompted | Extensibility mindset |
| You don't over-engineer (no interface for `Board`) | Pragmatism |

---

## The One Sentence to Open With

> *"Before I start, let me confirm scope — Tic-Tac-Toe looks simple but the interesting design questions are around extensibility: can it support AI, undo, larger boards, or networked play? I'll design the core cleanly and call out exactly where each of those would hook in."*

That single sentence signals **confidence**, **foresight**, and **communication skills** all at once. Everything else flows from there.

---

*Good luck with your LLD interviews!*d