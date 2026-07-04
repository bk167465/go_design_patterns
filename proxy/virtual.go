package main

import "fmt"

type Image interface {
	Draw()
}

type Bitmap struct {
	filename string
}

// File is loading, even without draw
func NewBitMap(filename string) *Bitmap {
	fmt.Println("Loading image from", filename)
	return &Bitmap{filename}
}

func (b *Bitmap) Draw() {
	fmt.Println("Drawing image", b.filename)
}

func DrawImage(image Image) {
	fmt.Println("About to draw image")
	image.Draw()
	fmt.Println("Done drawing the image")
}

type LazyBitmap struct {
	filename string
	bitmap   *Bitmap
}

func NewLazyBitmap(filename string) *LazyBitmap {
	return &LazyBitmap{filename: filename}
}

func (l *LazyBitmap) Draw() {
	if l.bitmap == nil {
		l.bitmap = NewBitMap(l.filename)
	}
	l.bitmap.Draw()
}
