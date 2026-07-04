package main

import (
// "fmt"
)

// Composit design pattern is used to treat both single(scalar) and composite objects uniformally

func main() {
	// drawing := GraphicObject{"My Drawing", "", nil}
	// drawing.Children = append(drawing.Children, *NewCircle("Blue"))
	// drawing.Children = append(drawing.Children, *NewSquare("Yellow"))

	// group := GraphicObject{"Group 1", "", nil}
	// group.Children = append(group.Children, *NewCircle("Blue"))
	// group.Children = append(group.Children, *NewSquare("Yellow"))

	// drawing.Children = append(drawing.Children, group)

	// fmt.Println(drawing.String())

	neuron1, neuron2 := &Neuron{}, &Neuron{}
	layer1, layer2 := NewNeuronLayer(3), NewNeuronLayer(4)

	Connect(neuron1, neuron2)
	Connect(neuron1, layer1)
	Connect(layer2, neuron1)
	Connect(layer1, layer2)
}
