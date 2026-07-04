package main

import "fmt"

// High level module shouldn't depend on low level module
// Bpth should depend on abstractions

type Relationship int

const (
	Parent Relationship = iota
	Child
	Sibling
)

type Person struct {
	name string
}

type Info struct {
	from         *Person
	relationship Relationship
	to           *Person
}

// low level module
type Relationships struct {
	relations []Info
}

func (r *Relationships) AddParentChaild(parent, child *Person) {
	r.relations = append(r.relations, Info{parent, Parent, child})
	r.relations = append(r.relations, Info{child, Child, parent})
}

func (r *Relationships) FindAllChildrenOf(name string) []*Person {
	result := make([]*Person, 0)

	for i, v := range r.relations {
		if v.from.name == name && v.relationship == Parent {
			result = append(result, r.relations[i].to)
		}
	}

	return result
}

// high level module
type RelationshipBrowser interface {
	FindAllChildrenOf(name string) []*Person
}

type Research struct {
	// break DIP
	// relationships Relationships

	browser RelationshipBrowser
}

// func (r *Research) Investigate() {
// 	relations := r.relationships.relations
// 	for _, rel := range relations {
// 		if rel.from.name == "John" && rel.relationship == Parent {
// 			fmt.Println("John has a child ", rel.to.name)
// 		}
// 	}
// }

func (r *Research) Investigate() {
	for _, p := range r.browser.FindAllChildrenOf("John") {
		fmt.Println("John has a child called", p.name)
	}
}
