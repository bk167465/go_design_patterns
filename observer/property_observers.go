package main

import (
	"container/list"
	"fmt"
)

type Person2 struct {
	Observable
	age int
}

func NewPerson2(age int) *Person2 {
	return &Person2{
		Observable: Observable{new(list.List)},
		age:        age,
	}
}

type PropertyChange struct {
	Name  string
	Value any
}

func (p *Person2) Age() int {
	return p.age
}

func (p *Person2) SetAge(age int) {
	if age == p.age {
		return
	}

	oldCanVote := p.CanVote()

	p.age = age
	p.Fire(PropertyChange{"Age", p.age})

	if oldCanVote != p.CanVote() {
		p.Fire(PropertyChange{"Can Vote", p.age})
	}
}

type TrafficMangement struct {
	o Observable
}

func (t *TrafficMangement) Notify(data any) {
	if pc, ok := data.(PropertyChange); ok {
		if pc.Value.(int) >= 18 {
			fmt.Println("Congrats you can drive now")
			t.o.Unsubscribe(t)
		}
	}
}

func (p *Person2) CanVote() bool {
	return p.age >= 18
}

type ElectoralRoll struct{}

func (e *ElectoralRoll) Notify(data any) {
	if pc, ok := data.(PropertyChange); ok {
		if pc.Name == "Can Vote" {
			fmt.Println("Congrats you're eligible to vote")
		}
	}
}
