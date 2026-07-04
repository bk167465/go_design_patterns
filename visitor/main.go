package main

import (
	"fmt"
	// "strings"
)

// A pattern where a component (visitor) is allowed to traverse the entire
// hierarchy of types. Implemented by proagating a single Accept() method
// throughout the entire hierarchy

func main() {
	// e := &AdditionExpression{
	// 	left: &DoubleExpression{1},
	// 	right: &AdditionExpression{
	// 		left:  &DoubleExpression{2},
	// 		right: &DoubleExpression{3},
	// 	},
	// }

	// sb := strings.Builder{}

	// Intrusive - sb is visitor here
	// e.Print(&sb)

	// Reflective
	// Print2(e, &sb)

	// fmt.Println(sb.String())

	e2 := &AdditionExpression3{
		left: &DoubleExpression3{1},
		right: &AdditionExpression3{
			left:  &DoubleExpression3{2},
			right: &DoubleExpression3{3},
		},
	}

	ep := NewExpressionPrinter()
	e2.Accept(ep)
	fmt.Println(ep.String())

	ee := &ExpressionEvaluator{}
	e2.Accept(ee)
	fmt.Printf("%s = %g", ep.String(), ee.result)
}
