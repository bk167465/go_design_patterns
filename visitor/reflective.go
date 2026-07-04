package main

import (
	"fmt"
	"strings"
)

// (1+2) + 3

type Expression2 interface{}

func Print2(e Expression2, sb *strings.Builder) {
	if de, ok := e.(*DoubleExpression); ok {
		sb.WriteString(fmt.Sprintf("%g", de.value))
	} else if ae, ok := e.(*AdditionExpression); ok {
		sb.WriteRune('(')
		Print2(ae.left, sb)

		sb.WriteRune('+')
		Print2(ae.right, sb)

		sb.WriteRune(')')
	}
}
