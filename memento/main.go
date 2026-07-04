package main

import "fmt"

// A memento is a token representing the sytem state
// Let us roll back the state when he token was generted.
// My or may not directly expose stte information.

func main() {
	// ba := BankAccount{100}
	// m1 := ba.Deposit(50)
	// m2 := ba.Deposit(25)
	// fmt.Println(ba)

	// ba.Restore(m1)
	// fmt.Println(ba)

	// ba.Restore(m2)
	// fmt.Println(ba)

	ba := NewBankAccount2(100)
	ba.Deposit(50)
	ba.Deposit(25)
	fmt.Println(ba)

	ba.Undo()
	fmt.Println("Undo 1", ba)
	ba.Undo()
	fmt.Println("Undo 2", ba)
	ba.Redo()
	fmt.Println("Redo", ba)
}
