package main

import (
	"fmt"
	"math/rand"
	"time"
)

// ---------- Dice ----------
type Dice struct{}

func NewDice() *Dice {
	return &Dice{}
}

func (d *Dice) Roll() int {
	return rand.Intn(6) + 1
}

// ---------- Snake ----------
type Snake struct {
	Start int
	End   int
}

func NewSnake(start, end int) *Snake {
	return &Snake{Start: start, End: end}
}

// ---------- Ladder ----------
type Ladder struct {
	Start int
	End   int
}

func NewLadder(start, end int) *Ladder {
	return &Ladder{Start: start, End: end}
}

// ---------- Player ----------
type Player struct {
	Name     string
	Position int
}

func NewPlayer(name string) *Player {
	return &Player{Name: name, Position: 0}
}

// ---------- Board ----------
type Board struct {
	Size    int
	Snakes  []*Snake
	Ladders []*Ladder
}

func NewBoard() *Board {
	board := &Board{
		Size:    100,
		Snakes:  []*Snake{},
		Ladders: []*Ladder{},
	}
	board.initializeSnakesAndLadders()
	return board
}

func (b *Board) initializeSnakesAndLadders() {
	b.Snakes = append(b.Snakes,
		NewSnake(16, 6),
		NewSnake(48, 26),
		NewSnake(64, 60),
		NewSnake(93, 73),
	)

	b.Ladders = append(b.Ladders,
		NewLadder(1, 38),
		NewLadder(4, 14),
		NewLadder(9, 31),
		NewLadder(21, 42),
		NewLadder(28, 84),
		NewLadder(51, 67),
		NewLadder(80, 99),
	)
}

// return updated position after snake/ladder checks
func (b *Board) GetNewPosition(position int) int {
	for _, snake := range b.Snakes {
		if snake.Start == position {
			return snake.End
		}
	}
	for _,	 ladder := range b.Ladders {
		if ladder.Start == position {
			return ladder.End
		}
	}
	return position
}

// ---------- Game ----------
type SnakeAndLadderGame struct {
	Board            *Board
	Players          []*Player
	Dice             *Dice
	CurrentPlayerIdx int
}

func NewSnakeAndLadderGame(playerNames []string) *SnakeAndLadderGame {
	game := &SnakeAndLadderGame{
		Board:            NewBoard(),
		Dice:             NewDice(),
		Players:          []*Player{},
		CurrentPlayerIdx: 0,
	}

	for _, name := range playerNames {
		game.Players = append(game.Players, NewPlayer(name))
	}
	return game
}

func (g *SnakeAndLadderGame) isGameOver() bool {
	for _, p := range g.Players {
		if p.Position == g.Board.Size {
			return true
		}
	}
	return false
}

func (g *SnakeAndLadderGame) Play() {
	for !g.isGameOver() {

		player := g.Players[g.CurrentPlayerIdx]
		roll := g.Dice.Roll()
		newPos := player.Position + roll

		if newPos <= g.Board.Size {
			player.Position = g.Board.GetNewPosition(newPos)
			fmt.Printf("%s rolled %d and moved to %d\n", player.Name, roll, player.Position)
		}

		if player.Position == g.Board.Size {
			fmt.Printf("%s wins the game!\n", player.Name)
			return
		}

		g.CurrentPlayerIdx = (g.CurrentPlayerIdx + 1) % len(g.Players)

		time.Sleep(10 * time.Millisecond) // just to slow demo output
	}
}

// ---------- main ----------
func main() {
	rand.Seed(time.Now().UnixNano())

	game := NewSnakeAndLadderGame([]string{"Alice", "Bob"})
	game.Play()
}
