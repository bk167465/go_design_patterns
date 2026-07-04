package main

import "fmt"

// Space optimization technique that lets us use less memory by storing data associated with similar objects
// Store common data externally
// Objects has index or pointer
// Define idea of ranges as stre as ranges rather individual object

func main() {
	text := "This is a brave world"

	ft := NewFormattedText(text)
	ft.Capitalise(10, 15)

	fmt.Println(ft.String())

	bft := NewBetterFormattedText(text)
	bft.Range(16, 19).Capitalise = true

	fmt.Println(bft.String())

	john := NewUser("john Doe")
	// jane := NewUser("Jane Doe")
	// alsoJane := NewUser("Jane Smith")
	fmt.Println(john.FullName)

	john2 := NewUser2("John Doe")
	fmt.Println(john2.FullName())
}
