package main

//Multiple builders together

type Person struct {
	StreetAddress, Postcode, City string
	CompanyName, Position         string
	AnnualIncome                  int
}

type PersonBuilder struct {
	person *Person
}

func NewPersonBuilder() *PersonBuilder {
	return &PersonBuilder{&Person{}}
}

func (b *PersonBuilder) Lives() *PersonAddressBuilder {
	return &PersonAddressBuilder{*b}
}

func (b *PersonBuilder) Works() *PersonJobBuilder {
	return &PersonJobBuilder{*b}
}

func (b *PersonBuilder) Build() *Person {
	return b.person
}

type PersonAddressBuilder struct {
	PersonBuilder
}

func (it *PersonAddressBuilder) At(streeetAddress string) *PersonAddressBuilder {
	it.person.StreetAddress = streeetAddress
	return it
}

func (it *PersonAddressBuilder) In(city string) *PersonAddressBuilder {
	it.person.City = city
	return it
}

func (it *PersonAddressBuilder) WithPostCode(postcode string) *PersonAddressBuilder {
	it.person.Postcode = postcode
	return it
}

type PersonJobBuilder struct {
	PersonBuilder
}

func (it *PersonJobBuilder) At(companyName string) *PersonJobBuilder {
	it.person.CompanyName = companyName
	return it
}

func (it *PersonJobBuilder) AsA(position string) *PersonJobBuilder {
	it.person.Position = position
	return it
}

func (it *PersonJobBuilder) Earning(annualIncome int) *PersonJobBuilder {
	it.person.AnnualIncome = annualIncome
	return it
}
