package main

import "fmt"

// An observer is an object tht wishes to be informed about events happening in the system.
// The entity generting events is an observable.

func main() {
	// p := NewPerson("Boris")
	// ds := &DoctorService{}
	// p.Subscribe(ds)

	// p.CatchACold()

	p := NewPerson2(15)
	t := &TrafficMangement{p.Observable}
	p.Subscribe(t)

	er := &ElectoralRoll{}
	p.Subscribe(er)

	for i := 16; i < 20; i++ {
		fmt.Println("Setting the age to", i)
		p.SetAge(i)
	}
}
