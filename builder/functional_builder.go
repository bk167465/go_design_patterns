package main

type PersonV2 struct {
	name, position string
}

type personMod func(*PersonV2)
type PersonBuilderV2 struct {
	actions []personMod
}

func (b *PersonBuilderV2) Called(name string) *PersonBuilderV2 {
	b.actions = append(b.actions, func(p *PersonV2) {
		p.name = name
	})
	return b
}

func (b *PersonBuilderV2) Build() *PersonV2 {
	p := PersonV2{}
	for _, a := range b.actions {
		a(&p)
	}

	return &p
}

// Extending a builder
func (b *PersonBuilderV2) WorkAsA(position string) *PersonBuilderV2 {
	b.actions = append(b.actions, func(p *PersonV2) {
		p.position = position
	})
	return b
}
