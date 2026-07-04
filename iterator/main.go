package main

import "fmt"

// Iterator is an object that facilitates the traversal of a data structure

func main() {
	p := Person{"Alexander", "Graham", "Bell"}
	for name := range p.NameGenerator() {
		fmt.Println(name)
	}

	for it := NewPersonNameIterator(&p); it.MoveNext(); {
		fmt.Println(it.Value())
	}

	// root := NewNode(1,
	// 	NewTerminalNode(2),
	// 	NewTerminalNode(3),
	// )
}
