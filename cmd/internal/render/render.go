// Package render строит изображение фрактала методом Chaos Game.
// Для обеих осей используется общий масштаб, а цвет каждого пикселя усредняется по всем попаданиям.
package render

import (
	"image"
	"image/color"
	"image/draw"
	"math"
	"math/rand/v2"
	"moodcover/cmd/internal/config"
	"moodcover/cmd/internal/palette"
	"moodcover/cmd/internal/transformation"
)

// CoordinatesCoefficients хранит координаты точки и её положение на палитре до перевода в пиксели.
type CoordinatesCoefficients struct {
	X, Y, k float64
}

// Render строит изображение по проверенной конфигурации и переданному генератору случайных чисел.
// На каждом шаге сначала применяется аффинное преобразование, затем нелинейное.
// Точки, для которых нелинейная функция вернула ошибку, не попадают в изображение.
func Render(cfg config.Config, random *rand.Rand) (*image.RGBA, error) {
	Weights := make([]float64, 0)
	for _, fw := range cfg.Functions.FunctionsWeights {
		Weights = append(Weights, fw.Weight)
	}
	chaosGame := transformation.NewChaosGame(Weights, random)

	x, y := 0.0, 0.0
	var err error
	// Для перевода точек в пиксели нужен общий масштаб, который станет известен после генерации.
	CoordinatesHistory := make([]CoordinatesCoefficients, 0)

	PC := palette.PointColor{CurrentCoefficient: 0.5}
	AmountNonLinerTransformation := len(cfg.Functions.FunctionsWeights)
	AmountAffineTransformation := len(cfg.AffineParams.CoefficientsSet)

	for range cfg.Iterations {
		IndexAffine := chaosGame.AffineRand(len(cfg.AffineParams.CoefficientsSet))
		x, y = cfg.AffineParams.Apply(x, y, IndexAffine)

		IndexNonLiner := chaosGame.NonLinearRand()
		x, y, err = cfg.Functions.Apply(x, y, IndexNonLiner)
		if err != nil {
			continue
		}
		k := PC.GetCoefficient(AmountNonLinerTransformation, AmountAffineTransformation, IndexNonLiner, IndexAffine)
		CoordinatesHistory = append(CoordinatesHistory, CoordinatesCoefficients{X: x, Y: y, k: k})
	}
	maxX, maxY := 0.0, 0.0
	for _, coords := range CoordinatesHistory {
		if math.Abs(coords.X) > maxX {
			maxX = math.Abs(coords.X)
		}
		if math.Abs(coords.Y) > maxY {
			maxY = math.Abs(coords.Y)
		}
	}
	// Одинаковый масштаб по обеим осям сохраняет пропорции. Ограничение в 15 сдерживает влияние выбросов.
	maxCoord := max(maxX, maxY)
	if maxCoord > 15 {
		maxCoord = 15.0
	}
	ScreenResolution := max(cfg.Height, cfg.Width)
	Points := make(map[image.Point]struct {
		count uint64
		sumR  uint64
		sumG  uint64
		sumB  uint64
	})

	img := image.NewRGBA(image.Rect(0, 0, cfg.Width, cfg.Height))
	draw.Draw(img, img.Bounds(), image.White, image.Point{0, 0}, draw.Src)

	// Из квадрата со стороной по большему размеру кадра вырезаем центральный прямоугольник.
	leftBoundY := ScreenResolution/2 - cfg.Height/2
	rightBoundY := leftBoundY + cfg.Height

	leftBoundX := ScreenResolution/2 - cfg.Width/2
	rightBoundX := leftBoundX + cfg.Width

	var maxCount uint64
	var XPoint, YPoint int
	for _, coord := range CoordinatesHistory {
		if maxCoord != 0 {
			XPoint = int(math.Round((maxCoord - coord.X) / 2 / maxCoord * (float64(ScreenResolution) - 1)))
			YPoint = int(math.Round((maxCoord - coord.Y) / 2 / maxCoord * (float64(ScreenResolution) - 1)))
			if YPoint < leftBoundY || YPoint >= rightBoundY ||
				XPoint < leftBoundX || XPoint >= rightBoundX {
				continue
			}
		}
		PixelColor := PC.GetColor(cfg.Palette, coord.k)

		pixel := Points[image.Point{X: XPoint, Y: YPoint}]
		pixel.sumR += uint64(PixelColor.R)
		pixel.sumG += uint64(PixelColor.G)
		pixel.sumB += uint64(PixelColor.B)
		pixel.count++
		Points[image.Point{X: XPoint, Y: YPoint}] = pixel

		if pixel.count > maxCount {
			maxCount = pixel.count
		}
	}

	// Цвет пикселя равен среднему цвету всех попаданий. Пиксели без попаданий остаются белыми.
	for XY, point := range Points {
		R := uint8(point.sumR / point.count) // #nosec G115 -- Среднее значение канала из uint8 всегда находится в диапазоне [0, 255].
		G := uint8(point.sumG / point.count) // #nosec G115 -- Среднее значение канала из uint8 всегда находится в диапазоне [0, 255].
		B := uint8(point.sumB / point.count) // #nosec G115 -- Среднее значение канала из uint8 всегда находится в диапазоне [0, 255].
		img.SetRGBA(XY.X-leftBoundX, XY.Y-leftBoundY, color.RGBA{R: R, G: G, B: B, A: 255})
	}
	return img, nil
}
