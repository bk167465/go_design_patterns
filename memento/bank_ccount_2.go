package main

import "fmt"

type Memento2 struct {
	Balance int
}

type BankAccount2 struct {
	balance int
	changes []*Memento2
	current int
}

func NewBankAccount2(balance int) *BankAccount2 {
	b := &BankAccount2{balance: balance}
	b.changes = append(b.changes, &Memento2{balance})
	return b
}

func (b *BankAccount2) String() string {
	return fmt.Sprintf("Balance = $%d, current = %d", b.balance, b.current)
}

func (b *BankAccount2) Deposit(amount int) *Memento2 {
	b.balance += amount
	m := Memento2{b.balance}
	b.changes = append(b.changes, &m)
	b.current++
	fmt.Printf("Deposited %d, balance is now %d\n", amount, b.balance)
	return &m
}

func (b *BankAccount2) Restore(m *Memento2) {
	if m != nil {
		b.balance = m.Balance
		b.changes = append(b.changes, m)
		b.current = len(b.changes) - 1
	}
}

func (b *BankAccount2) Undo() *Memento2 {
	if b.current > 0 {
		b.current--
		m := b.changes[b.current]
		b.balance = m.Balance
		return m
	}
	return nil
}

func (b *BankAccount2) Redo() *Memento2 {
	if b.current+1 < len(b.changes) {
		b.current++
		m := b.changes[b.current]
		b.balance = m.Balance
	}
	return nil
}
