package main

import "fmt"

// Template method is a skeleton algo defined in  function.
// Function can either use an interface (like Strategy) or
// can take several functions as arguments.

func main() {
	// chess := NewGameOfChess()
	// PlayGame(chess)

	turn, maxTurns, currentPlayer := 1, 10, 0

	start := func() {
		fmt.Println("Starting a game")
	}

	takeTurn := func() {
		turn++
		fmt.Printf("Turn %d taken by player %d\n", turn, currentPlayer)
		currentPlayer = 1 - currentPlayer
	}

	haveWinner := func() bool {
		return turn == maxTurns
	}

	winningPlayer := func() int {
		return currentPlayer
	}

	PlayGame2(start, takeTurn, haveWinner, winningPlayer)
}
