package main

// Facade design pattern is a way to provide simple, easy to understand
// user interface over a large and sophiticated body of code.

type Buffer struct {
	width, height int
	buffer        []rune
}

func NewBuffer(width int, height int) *Buffer {
	return &Buffer{width, height, make([]rune, width*height)}
}

func (b *Buffer) At(index int) rune {
	return b.buffer[index]
}

type Viewport struct {
	buffer *Buffer
	offset int
}

func NewViewport(buffer *Buffer) *Viewport {
	return &Viewport{buffer: buffer}
}

func (v *Viewport) GetCharecterAt(index int) rune {
	return v.buffer.At(v.offset + index)
}

// facade
type Console struct {
	buffer    []*Buffer
	viewports []*Viewport
	offset    int
}

func NewConsole() *Console {
	b := NewBuffer(200, 150)
	v := NewViewport(b)
	return &Console{[]*Buffer{b}, []*Viewport{v}, 0}
}

func (c *Console) GetCharecterAt(index int) rune {
	return c.viewports[0].GetCharecterAt(index)
}

func main() {
	console := NewConsole()
	console.offset = 5
}
