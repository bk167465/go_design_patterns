package main

import "fmt"

// Want to augment an object with additional functionality
// Decorator is a pattern which faciliates the addition of behaviors to individual objects through embedding

func main() {
	// d := Dragon{}
	// // d.Bird.Age = 10
	// // d.Lizard.Age = 10
	// d.SetAge(5)
	// d.Fly()
	// d.Crawl()

	circle := Circle{2}
	circle.Resize(2)
	fmt.Println(circle.Render())

	redCircle := ColoredShape{&circle, "Red"}
	fmt.Println(redCircle.Render())

	// applying decoraator to decoraator
	rhsCircle := TransparentShape{&redCircle, 0.5}
	fmt.Println(rhsCircle.Render())
}
