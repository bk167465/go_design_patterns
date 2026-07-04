package main

// Not put too much into one interface instead try to break up if required.

type Document struct{}

type Machine interface {
	Print(d Document)
	Fax(d Document)
	Scan(d Document)
}

type MultifunctionPrinter struct{}

func (m MultifunctionPrinter) Print(d Document) {

}

func (m MultifunctionPrinter) Fax(d Document) {

}

func (m MultifunctionPrinter) Scan(d Document) {

}

// Every strucrt implementing it will be forced to implement each method

type Printer interface {
	Print(d Document)
}

type Scanner interface {
	Scan(d Document)
}

// If combine interface is needed
type MultiFunctionDevice interface {
	Printer
	Scanner
}

// Another way is decorator
type MultiFunctionMachine struct {
	printer Printer
	scanner Scanner
}

func (m MultiFunctionMachine) Scan(d Document) {

}

func (m MultiFunctionMachine) Print(d Document) {

}
