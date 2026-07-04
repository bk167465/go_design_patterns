package main

// Components may go in nd out of system at any time.

// Mediator is a component that facilittes communication between other components
// without them necessrily being ware of eaach other or hving direct (refernce) access to ech other

func main() {
	room := ChatRoom{}

	john := NewPerson("John")
	jane := NewPerson("Jane")

	room.Join(john)
	room.Join(jane)

	john.Say("hi room")
	jane.Say("oh, hey john")

	simon := NewPerson("Simon")
	room.Join(simon)
	simon.Say("Hi everyone")

	jane.PrivateMessage("Simon", "Glad you joined us")
}
