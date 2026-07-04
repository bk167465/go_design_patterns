package main

import "fmt"

// Interpreter is a component that process structured text data.
// Does so by turning it into seprate lexical tokens (lexing) and
// then interpreting sequences of said tokens (parsing).

func main() {
	input := "(13+4)-(12+1)"
	tokens := Lex(input)
	fmt.Println(tokens)

	parsed := Parse(tokens)
	fmt.Printf("%s = %d", input, parsed.Value())
}
