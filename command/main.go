package main

import "fmt"

// Command - an object which represents an instruction to perform particular action.
// Contains all the information necessary for the action to be taken.

func main() {
	// ba := BankAccount{}
	// cmd := BankAccountCommand{&ba, Deposit, 100, false}
	// cmd.Call()
	// fmt.Println(ba)

	// cmd2 := BankAccountCommand{&ba, Withdraw, 50, false}
	// cmd2.Call()
	// fmt.Println(ba)

	// cmd2.Undo()
	// fmt.Println(ba)

	// cmd.Undo()
	// fmt.Println(ba)

	// from := BankAccount{100}
	// to := BankAccount{0}
	// mtc := NewMoneyTransferCommand(&from, &to, 25)
	// mtc.Call()
	// fmt.Printf("%+v, %+v \n", from, to)
	// mtc.Undo()
	// fmt.Printf("%+v, %+v \n", from, to)

	ba := &BankAccount2{0}
	var commands []func()
	commands = append(commands, func() {
		ba.Deposit(100)
	})
	commands = append(commands, func() {
		ba.Withdraw(25)
	})

	for _, cmd := range commands {
		cmd()
	}

	fmt.Println(ba)
}
