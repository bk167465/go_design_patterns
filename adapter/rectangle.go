package main

import (
	"crypto/md5"
	"encoding/json"
	"strings"
)

type Line struct {
	X1, Y1, X2, Y2 int
}

type VectorImage struct {
	Lines []Line
}

func NewRectangle(width, height int) *VectorImage {
	width -= 1
	height -= 1
	return &VectorImage{
		[]Line{
			{0, 0, width, 0},
			{0, 0, 0, height},
			{width, 0, width, height},
			{0, height, width, height},
		},
	}
}

// the interface we have
type Point struct {
	X, Y int
}

type RasterImage interface {
	GetPoints() []Point
}

func DrawPoints(owner RasterImage) string {
	maxX, maxY := 0, 0
	points := owner.GetPoints()
	for _, pixel := range points {
		maxX = max(pixel.X, maxX)
		maxY = max(pixel.Y, maxY)
	}
	maxX += 1
	maxY += 1

	data := make([][]rune, maxY)
	for i := range data {
		data[i] = make([]rune, maxX)

		for j := range data[i] {
			data[i][j] = ' '
		}
	}

	for _, point := range points {
		data[point.Y][point.X] = '*'
	}

	b := strings.Builder{}
	for _, line := range data {
		b.WriteString(string(line))
		b.WriteRune('\n')
	}

	return b.String()
}

type VectorToRasterAdapter struct {
	points []Point
}

var pointCache = map[[16]byte][]Point{}

func (v VectorToRasterAdapter) GetPoints() []Point {
	return v.points
}

func (v *VectorToRasterAdapter) addLine(line Line) {
	left, right := min(line.X1, line.X2), max(line.X1, line.X2)
	bottom, top := min(line.Y1, line.Y2), max(line.Y1, line.Y2)
	dx := right - left
	dy := top - bottom

	if dx == 0 {
		for y := bottom; y <= top; y++ {
			v.points = append(v.points, Point{left, y})
		}
	} else if dy == 0 {
		for x := left; x <= right; x++ {
			v.points = append(v.points, Point{x, top})
		}
	}
}

func VectorToRaster(vi *VectorImage) RasterImage {
	adapter := VectorToRasterAdapter{}

	for _, line := range vi.Lines {
		adapter.addLineCached(line)
	}

	return adapter
}

func (v *VectorToRasterAdapter) addLineCached(line Line) {
	hash := func(obj interface{}) [16]byte {
		bytes, _ := json.Marshal(obj)
		return md5.Sum(bytes)
	}
	h := hash(line)
	if pts, ok := pointCache[h]; ok {
		for _, pt := range pts {
			v.points = append(v.points, pt)
		}
	}

	left, right := min(line.X1, line.X2), max(line.X1, line.X2)
	bottom, top := min(line.Y1, line.Y2), max(line.Y1, line.Y2)
	dx := right - left
	dy := top - bottom

	if dx == 0 {
		for y := bottom; y <= top; y++ {
			v.points = append(v.points, Point{left, y})
		}
	} else if dy == 0 {
		for x := left; x <= right; x++ {
			v.points = append(v.points, Point{x, top})
		}
	}

	pointCache[h] = v.points
}
