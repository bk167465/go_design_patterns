package main

type Memento struct {
	Balance int
}

type BankAccount struct {
	balance int
}

func NewBankAcount(balance int) (*BankAccount, *Memento) {
	return &BankAccount{balance}, &Memento{balance}
}

func (b *BankAccount) Deposit(amount int) *Memento {
	b.balance += amount
	return &Memento{b.balance}
}

func (b *BankAccount) Restore(m *Memento) {
	b.balance = m.Balance
}
