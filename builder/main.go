package main

import (
	"fmt"
	// "strings"
)

// piece by piece construction of an object

func main() {
	// hello := "hello"
	// sb := strings.Builder{}
	// sb.WriteString("<p>")
	// sb.WriteString(hello)
	// sb.WriteString("</p>")
	// fmt.Println(sb.String())

	// words := []string{"hello", "world"}
	// sb.Reset()
	// sb.WriteString("<ul>")
	// for _, v := range words {
	// 	sb.WriteString("<li>")
	// 	sb.WriteString(v)
	// 	sb.WriteString("<li>")
	// }
	// sb.WriteString("</ul>")
	// fmt.Println(sb.String())

	// b := NewHtmlBuilder("ul")
	// b.AddChild("li", "hello")
	// b.AddChild("li", "World")
	// fmt.Println(b.String())

	// c := NewHtmlBuilder("ul")
	// c.AddChildFluent("li", "hello2").AddChildFluent("li", "World2")
	// fmt.Println(c.String())

	// pb := NewPersonBuilder()
	// pb.
	// 	Lives().
	// 	At("123 London Road").
	// 	In("London").
	// 	WithPostCode("11234").
	// 	Works().
	// 	At("Coinbase").
	// 	AsA("SWE").
	// 	Earning(123000)

	// fmt.Println(pb.Build())

	// SendEmail(func(b *EmailBuilder) {
	// 	b.From("foobar@gcom").
	// 		To("barbaz@gcom").
	// 		Subject("admission").
	// 		Body("Hello, welcome here")
	// })

	pb := PersonBuilderV2{}
	p := pb.Called("Dmitri").WorkAsA("SWE").Build()
	fmt.Println(p)
}
