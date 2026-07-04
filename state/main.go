package main

import (
	"bufio"
	"fmt"
	"os"
	// "strconv"
	"strings"
)

// state is a pattern in which an object's behavior is determined by it's state.
// Object transitions from one state to another.

// State machine - A formalized construct which handles states and transitions.

func main() {
	// sw := NewSwitch()
	// sw.On()
	// sw.Off()
	// sw.Off()

	// state, exitState := OffHook, OnHook
	// for ok := true; ok; ok = state != exitState {
	// 	fmt.Println("The phone is currently", state)
	// 	fmt.Println("Select a trigger:")

	// 	for i := 0; i < len(rules[state]); i++ {
	// 		tr := rules[state][i]
	// 		fmt.Println(strconv.Itoa(i), ".", tr.Trigger)
	// 	}

	// 	input, _, _ := bufio.NewReader(os.Stdin).ReadLine()
	// 	i, _ := strconv.Atoi(string(input))

	// 	tr := rules[state][i]
	// 	state = tr.State
	// }

	// fmt.Println("We are done using the phone")

	code := "1234"
	state := Locked
	entry := strings.Builder{}
	for {
		switch state {
		case Locked:
			r, _, _ := bufio.NewReader(os.Stdin).ReadRune()
			entry.WriteRune(r)

			if entry.String() == code {
				state = Unlocked
				break
			}

			if strings.Index(code, entry.String()) != 0 {
				state = Failed
			}
		case Failed:
			fmt.Println("FAILED")
			entry.Reset()
			state = Locked
		case Unlocked:
			fmt.Println("UNLOCKED")
			return
		}
	}
}
