package main

import "fmt"

var overDraftLimit = -500

type BankAccount struct {
	balance int
}

func (b *BankAccount) Deposit(amount int) {
	b.balance += amount
	fmt.Println("Deposited", amount, "\b, balance is now", b.balance)
}

func (b *BankAccount) Withdraw(amount int) bool {
	if b.balance-amount < overDraftLimit {
		fmt.Println("Can't withdraw")
		return false
	}
	b.balance -= amount
	fmt.Println("Withdrew", amount, "\b balance is now", b.balance)
	return true
}

type Command interface {
	Call()
	Undo()
	Succeeded() bool
	SetSucceeded(bool)
}

type Action int

const (
	Deposit Action = iota
	Withdraw
)

type BankAccountCommand struct {
	account  *BankAccount
	action   Action
	amount   int
	succeded bool
}

func (b *BankAccountCommand) Call() {
	switch b.action {
	case Deposit:
		b.account.Deposit(b.amount)
		b.succeded = true
	case Withdraw:
		b.succeded = b.account.Withdraw(b.amount)
	}
}

func (b *BankAccountCommand) Undo() {
	if !b.succeded {
		return
	}
	switch b.action {
	case Deposit:
		b.account.Withdraw(b.amount)
	case Withdraw:
		b.account.Deposit(b.amount)
	}
}

func (b *BankAccountCommand) Succeeded() bool {
	return b.succeded
}

func (b *BankAccountCommand) SetSucceeded(value bool) {
	b.succeded = value
}

type CompositeBankAcoountCommand struct {
	commands []Command
}

func (c *CompositeBankAcoountCommand) Call() {
	for _, cmd := range c.commands {
		cmd.Call()
	}
}

func (c *CompositeBankAcoountCommand) Undo() {
	for i := range c.commands {
		c.commands[len(c.commands)-1-i].Undo()
	}
}

func (c *CompositeBankAcoountCommand) Succeeded() bool {
	for _, cmd := range c.commands {
		if !cmd.Succeeded() {
			return false
		}
	}
	return true
}

func (c *CompositeBankAcoountCommand) SetSucceeded(value bool) {
	for _, cmd := range c.commands {
		cmd.SetSucceeded(value)
	}

}

type MoneyTransferCommand struct {
	CompositeBankAcoountCommand
	from, to *BankAccount
	amount   int
}

func NewMoneyTransferCommand(from *BankAccount, to *BankAccount, amount int) *MoneyTransferCommand {
	c := &MoneyTransferCommand{from: from, to: to, amount: amount}
	c.commands = append(c.commands, &BankAccountCommand{account: from, action: Withdraw, amount: amount})
	c.commands = append(c.commands, &BankAccountCommand{account: to, action: Deposit, amount: amount})
	return c
}

func (m *MoneyTransferCommand) Call() {
	ok := true
	for _, cmd := range m.commands {
		if ok {
			cmd.Call()
			ok = cmd.Succeeded()
		} else {
			cmd.SetSucceeded(false)
		}
	}
}
