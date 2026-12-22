// Package palette хранит цветовые палитры и определяет цвет точки по выбранным преобразованиям.
// Положение на палитре зависит от предыдущего шага, что сглаживает переходы между цветами.
package palette

import (
	"image/color"
	"math"
)

// Palettes хранит опорные цвета каждой палитры в порядке интерполяции.
var Palettes = map[string][]color.RGBA{
	"warm": {
		{48, 31, 35, 255},
		{174, 78, 42, 255},
		{240, 91, 48, 255},
		{250, 163, 46, 255},
		{255, 227, 107, 255},
	},
	"cold": {
		{42, 69, 170, 255},
		{47, 133, 211, 255},
		{22, 175, 168, 255},
		{64, 170, 134, 255},
		{168, 229, 209, 255},
	},
	"neon": {
		{255, 38, 153, 255},
		{166, 48, 255, 255},
		{54, 91, 255, 255},
		{0, 232, 255, 255},
		{57, 255, 136, 255},
	},
	"pastel": {
		{156, 142, 189, 255},
		{185, 164, 218, 255},
		{209, 168, 207, 255},
		{228, 182, 198, 255},
		{244, 202, 180, 255},
	},
	"mono": {
		{32, 32, 32, 255},
		{72, 72, 72, 255},
		{120, 120, 120, 255},
		{172, 172, 172, 255},
		{220, 220, 220, 255},
	},
}

// PointColor хранит положение на палитре, которое обновляется на каждом шаге генерации.
type PointColor struct {
	CurrentCoefficient float64
}

// GetCoefficient обновляет и возвращает положение текущей точки на палитре.
// Индекс нелинейной функции задаёт интервал, а индекс аффинного преобразования — позицию внутри него.
// Для единственного аффинного преобразования берётся середина интервала.
func (pc *PointColor) GetCoefficient(
	amountNonLinerTransformation,
	amountAffineTransformation,
	indexNonLiner,
	indexAffine int,
) float64 {
	leftBound := float64(indexNonLiner) / float64(amountNonLinerTransformation)
	rightBound := float64(indexNonLiner+1) / float64(amountNonLinerTransformation)

	k := 0.5
	if amountAffineTransformation > 1 {
		k = float64(indexAffine) / float64(amountAffineTransformation-1)
	}

	target := leftBound + k*(rightBound-leftBound)
	p := pc.CurrentCoefficient
	// Усреднение с предыдущей позицией сглаживает смену цвета между шагами.
	pc.CurrentCoefficient = (p + target) / 2
	return pc.CurrentCoefficient
}

// GetColor возвращает непрозрачный цвет, линейно интерполируя каналы RGB между соседними цветами.
// Палитра должна существовать, а k должен лежать в диапазоне от 0 до 1 включительно.
func (pc *PointColor) GetColor(paletteName string, k float64) color.RGBA {
	colors := Palettes[paletteName]

	lt := int(float64(len(colors)-1) * k)
	rt := int(math.Ceil(float64(len(colors)-1) * k))
	p := float64(len(colors)-1)*k - float64(lt)

	leftBoundColor := colors[lt]
	rightBoundColor := colors[rt]

	R := uint8(math.Round(float64(leftBoundColor.R) + (float64(rightBoundColor.R)-float64(leftBoundColor.R))*p))
	G := uint8(math.Round(float64(leftBoundColor.G) + (float64(rightBoundColor.G)-float64(leftBoundColor.G))*p))
	B := uint8(math.Round(float64(leftBoundColor.B) + (float64(rightBoundColor.B)-float64(leftBoundColor.B))*p))

	return color.RGBA{
		R: R, G: G, B: B, A: 255,
	}
}
