package render

import (
	"image"
	"image/color"
	"math"
)

const maxCoord = 5.0

// sample сохраняет точные координаты до выбора общего масштаба.
type sample struct {
	x, y float64
	c    color.RGBA
}

// visible исключает выбросы, бесконечности и NaN из расчёта границ и цвета пикселей.
func (s sample) visible() bool {
	return math.Abs(s.x) <= maxCoord && math.Abs(s.y) <= maxCoord
}

type bounds struct {
	minX, maxX, minY, maxY float64
	valid                  bool
}

func (b *bounds) add(x, y float64) {
	if !b.valid {
		*b = bounds{x, x, y, y, true}
		return
	}
	b.minX, b.maxX = min(b.minX, x), max(b.maxX, x)
	b.minY, b.maxY = min(b.minY, y), max(b.maxY, y)
}

type frame struct {
	x, y, scale   float64
	width, height int
}

// fit вписывает общий прямоугольник в кадр. Вырожденная ось не ограничивает масштаб.
func (b bounds) fit(width, height int) frame {
	scale := math.Inf(1)
	if width > 1 && b.maxX > b.minX {
		scale = float64(width-1) / (b.maxX - b.minX)
	}
	if height > 1 && b.maxY > b.minY {
		scale = min(scale, float64(height-1)/(b.maxY-b.minY))
	}
	if math.IsInf(scale, 1) {
		scale = 0
	}
	return frame{(b.minX + b.maxX) / 2, (b.minY + b.maxY) / 2, scale, width, height}
}

// project сохраняет ориентацию осей и округляет только итоговые координаты.
func (f frame) project(s sample) image.Point {
	x := float64(f.width-1)/2 + (f.x-s.x)*f.scale
	y := float64(f.height-1)/2 + (f.y-s.y)*f.scale
	return image.Pt(int(math.Round(max(0, min(x, float64(f.width-1))))),
		int(math.Round(max(0, min(y, float64(f.height-1))))))
}
