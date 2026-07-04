package main

import "fmt"

func PlayGame2(start, takeTurn func(),
	haveWinner func() bool,
	winningPlayer func() int,
) {
	start()
	for !haveWinner() {
		takeTurn()
	}
	fmt.Printf("Player %d wins. \n", winningPlayer())
}
