package main

import (
	"bytes"
	"encoding/gob"
)

type AddressV2 struct {
	Suite               int
	StreetAddress, City string
}

type Employee struct {
	Name   string
	Office AddressV2
}

func (p *Employee) DeepCopy() *Employee {
	b := bytes.Buffer{}
	e := gob.NewEncoder(&b)
	_ = e.Encode(&p)

	d := gob.NewDecoder(&b)
	result := Employee{}
	_ = d.Decode(&result)

	return &result
}

var mainOffice = Employee{
	"", AddressV2{0, "123 East Dr", "London"},
}

var auxOffice = Employee{
	"", AddressV2{0, "66 West Dr", "London"},
}

func NewEmployee(proto *Employee, name string, suite int) *Employee {
	result := proto.DeepCopy()
	result.Name = name
	result.Office.Suite = suite
	return result
}

func NewMainOfficeEmployee(name string, suite int) *Employee {
	return NewEmployee(&mainOffice, name, suite)
}

func NewAuxOfficeEmployee(name string, suite int) *Employee {
	return NewEmployee(&auxOffice, name, suite)
}
