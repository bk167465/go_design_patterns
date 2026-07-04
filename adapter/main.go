package main

import "fmt"

// Adpater - construct which adapts an existing interface X
// to conform to the required interface Y

func main() {
	rc := NewRectangle(6, 4)
	a := VectorToRaster(rc)
	fmt.Print(DrawPoints(a))
}
