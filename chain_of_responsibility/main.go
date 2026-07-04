package main

import (
	"fmt"
	"sync"
)

// A chain of components who all get a chance to process a command or a query,
// optionally having default processing implementation and an ability to terminate the processing chain

// Command = Asking for an action or change
// Query = Asking for informtion

func main() {
	// gob := NewCreature("Goblin", 1, 1)
	// fmt.Println(gob.String())

	// root := NewCreatureModifier(gob)
	// root.Add(NewDoubleAttackModifier(gob))

	// root.Handle()
	// fmt.Println(gob.String())

	game := &Game{sync.Map{}}
	gob := NewCreature2(game, "Strong Goblin", 2, 2)
	fmt.Println(gob.String())

	{
		m := NewDoubleAttackModifier2(game, gob)
		fmt.Println(gob.String())
		m.Close()
	}

	fmt.Println(gob.String())
}
