package main

type Node struct {
	Value               int
	left, right, parent *Node
}

func NewNode(value int, left, right *Node) *Node {
	n := &Node{Value: value, left: left, right: right}
	left.parent = n
	right.parent = n
	return n
}

func NewTerminalNode(value int) *Node {
	return &Node{Value: value}
}

type InOrderIterator struct {
	Current     *Node
	root        *Node
	returnStart bool
}

func NewInOrderIterator(root *Node) *InOrderIterator {
	i := &InOrderIterator{
		root, root, false,
	}

	for i.Current.left != nil {
		i.Current = i.Current.left
	}

	return i
}

func (i *InOrderIterator) Reset() {
	i.Current = i.root
	i.returnStart = false
}

func (i *InOrderIterator) MoveNext() bool {
	if i.Current == nil {
		return false
	}
	if !i.returnStart {
		i.returnStart = true
		return true
	}

	// incomplete
	return true
}
