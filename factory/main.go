package main

import (
	"fmt"
)

// factory function is a helper function for making struct instances

func main() {
	p := NewPerson("John", 33)
	fmt.Printf("%+v\n", p)

	developerFactory := NewEmployeeFactory("developer", 100000)
	dev1 := developerFactory("Adam")
	fmt.Printf("%+v\n", dev1)

	managerFactory := NewEmployeeFactory("manager", 150000)
	manage1 := managerFactory("John")
	fmt.Printf("%+v\n", manage1)

	developerFactoryV2 := NewEmployeeFactoryV2("developer", 100000)
	dev2 := developerFactoryV2.Create("Hawwaa")
	fmt.Printf("%+v\n", dev2)
}
