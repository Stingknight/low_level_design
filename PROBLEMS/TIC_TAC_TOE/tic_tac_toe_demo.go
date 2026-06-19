package tictactoe

func Run() {
	player1 := NewPlayer("Player 1", 'X')
	player2 := NewPlayer("Player 2", 'O')

	game := NewGame(player1, player2)
	game.Play()
}

/*


✅ Patterns in your Tic-Tac-Toe

Factory / Constructor Pattern

You’ve used NewPlayer(), NewBoard(), and NewGame() to create objects.

This is essentially a Factory Method (returning a properly initialized struct).

If asked:

“I’ve used factory functions (NewBoard, NewGame) instead of directly creating structs. This ensures proper initialization and encapsulates object creation logic.”

Single Responsibility Principle (SRP - from SOLID)

Player → stores player data.

Board → manages grid and rules.

Game → manages turns and flow.

Each struct has one responsibility.

If asked:

“I’ve kept responsibilities separate: Board only knows about moves & winner logic, Game controls the flow, Player is just data.”

State Pattern (implicit)

The game is essentially a state machine:

State = Current Player’s turn.

Transition = Switch player after each move.

If asked:

“This can also be seen as a simple state machine: game alternates between two states — Player1’s turn and Player2’s turn.”

Template Method (potential)

Game.Play() defines a skeleton: print board → ask input → make move → switch player → repeat.

You could extend this for AI vs Player, Player vs Player, etc.

If asked:

“The play loop is like a template method — fixed steps with some customizable pieces like input handling.”

Error Handling / Validation (not a pattern, but principle)

MakeMove() returns error → ensures invalid moves don’t break the game.

This shows Defensive Programming.

⚡ If interviewer asks "What patterns could improve this?"

Strategy Pattern → If you later add different input types (Human vs Computer AI).

Current: always reads from console.

Strategy: InputProvider interface → HumanInput, AIInput.

Observer Pattern → For real-time UI updates.

Example: Board could notify observers (UI, logger) when a move is made.

Command Pattern → If you want undo/redo moves.

Each move = a command → store history → rollback.

*/
