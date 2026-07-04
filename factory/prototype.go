package main

type Employee2 struct {
	Name, Position string
	AnnualIncome   int
}

const (
	Developer = iota
	Manager
)

func NewEmployee(role int) *Employee2 {
	switch role {
	case Developer:
		return &Employee2{"", "developer", 60000}
	case Manager:
		return &Employee2{"", "manager", 10000}
	default:
		panic("unsupported role")
	}
}
