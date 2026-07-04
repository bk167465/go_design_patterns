package main

import "fmt"

type BankAccount2 struct {
	balance int
}

func (b *BankAccount2) Deposit(amount int) {
	b.balance += amount
	fmt.Println("Deposited", amount, "\b, balance is now", b.balance)
}

func (b *BankAccount2) Withdraw(amount int) bool {
	if b.balance < amount {
		fmt.Println("Can't withdraw")
		return false
	}
	b.balance -= amount
	fmt.Println("Withdrew", amount, "\b balance is now", b.balance)
	return true
}
