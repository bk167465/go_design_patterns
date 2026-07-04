package main

import (
	"fmt"
)

// copy of existing design (prototype)

func main() {
	john := Person{"John",
		&Address{"123 london Rd", "London", "UK"},
		[]string{"chris", "matt"},
	}

	// jane := john
	// jane.Name = "jane"
	// jane.Address.StreetAddress = "321 baker st"

	// Deep copy - when copying a object making copies of everything it refers to pointers, slices
	// basically and independent copy

	// Shallow copy - nested objects are shared

	// jane := john
	// jane.Name = "jane"
	// jane.Address = &Address{
	// 	john.Address.StreetAddress,
	// 	john.Address.City,
	// 	john.Address.Country,
	// }
	// jane.Address.StreetAddress = "321 baker st"

	// jane := john.DeepCopy()
	// jane.Name = "jane"
	// jane.Address.StreetAddress = "321 Baker St"
	// jane.Friends = append(jane.Friends, "Angela")

	jane := john.DeepCopyV2()

	fmt.Println(john, john.Address)
	fmt.Println(jane, jane.Address)

	p1 := NewMainOfficeEmployee("John", 100)
	p2 := NewAuxOfficeEmployee("John", 100)

	fmt.Println(p1)
	fmt.Println(p2)
}
