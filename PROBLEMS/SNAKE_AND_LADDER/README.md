Designing Snake and Ladder Game
Requirements

The game is played on a board with numbered cells (typically 1 to 100).

The board contains a predefined set of snakes and ladders connecting specific cells.

The game supports multiple players.

Players take turns rolling a dice to determine how many cells to move.

If a player lands on the head of a snake, they move down to the tail of the snake.

If a player lands on the base of a ladder, they move up to the top of the ladder.

The game continues until one of the players reaches the final cell of the board.

Only one game session runs at a time (concurrency manager removed in trimmed version).

Classes and Responsibilities
1. Board

Represents the game board.

Maintains:

board size

list of snakes

list of ladders

Responsibilities:

initialize snakes and ladders

compute new position after applying snake/ladder rules

2. Player

Represents a player in the game.

Stores:

player name

current board position

3. Snake

Represents a snake segment on the board.

Contains:

start position (head)

end position (tail)

4. Ladder

Represents a ladder on the board.

Contains:

start position (bottom)

end position (top)

5. Dice

Represents the dice used for movement.

Responsibility:

generates a random number between 1 and 6

6. SnakeAndLadderGame

Represents a single game session

Maintains:

board

players

dice

current player index

Responsibilities:

initialize game

run the game loop

move players based on dice roll

apply snake/ladder rules

check win condition

Design Concepts and Principles Used

Single Responsibility Principle (SRP)

each class has one clear responsibility

Encapsulation

board hides snake/ladder rule logic

Factory/Constructor Pattern

NewBoard, NewPlayer, NewDice, NewSnakeAndLadderGame

Game Loop Pattern

Play() iteratively runs until someone wins

Tell Don’t Ask

game asks board to compute new position