package main

// Same interface, entirely different beahvior
// Proxy tries to provvide an identical interface; decorator provides an enhanced interface

func main() {
	car := NewCarProxy(&Driver{12})
	car.Drive()

	bmp := NewBitMap("demo.png")
	DrawImage(bmp)

	bmp2 := NewLazyBitmap("demo2.png")
	DrawImage(bmp2)
	DrawImage(bmp2)
}
