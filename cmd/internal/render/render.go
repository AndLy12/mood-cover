// Package render строит изображение фрактала методом Chaos Game.
// Для обеих осей используется общий масштаб, а цвет каждого пикселя усредняется по всем попаданиям.
package render

import (
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"math"
	"math/rand/v2"
	"moodcover/cmd/internal/config"
	"moodcover/cmd/internal/palette"
	"moodcover/cmd/internal/transformation"
	"sync"
)

const maxCoord = 10.0

// pixelAccumulator хранит число попаданий и суммы каналов до усреднения.
type pixelAccumulator struct {
	count, sumR, sumG, sumB uint64
}

type buffer map[image.Point]pixelAccumulator

// Render запускает независимые траектории и объединяет их в порядке индексов воркеров.
func Render(cfg config.Config) (*image.RGBA, error) {
	if cfg.Threads <= 0 || cfg.Iterations <= 0 {
		return nil, fmt.Errorf("threads and iterations must be positive")
	}
	weights := make([]float64, len(cfg.Functions.FunctionsWeights))
	for i, fw := range cfg.Functions.FunctionsWeights {
		weights[i] = fw.Weight
	}

	// Центральная обрезка сохраняет один масштаб по обеим осям.
	size := max(cfg.Width, cfg.Height)
	offset := image.Pt(size/2-cfg.Width/2, size/2-cfg.Height/2)
	frame := image.Rect(0, 0, cfg.Width, cfg.Height).Add(offset)

	seed := cfg.Seed
	if seed <= 0 {
		return nil, fmt.Errorf("seed must be positive")
	}
	source := uint64(seed)
	pixels := runWorkers(cfg.Iterations, cfg.Threads, func(index uint64, iterations int) buffer {
		random := rand.New(rand.NewPCG(source, index))
		game := transformation.NewChaosGame(weights, random)
		return worker(cfg, iterations, game, frame)
	})
	return pixels.getImage(cfg.Width, cfg.Height), nil
}

// runWorkers распределяет итерации и объединяет локальные буферы по индексу воркера.
func runWorkers(total, threads int, work func(uint64, int) buffer) buffer {
	workers := min(total, threads)
	base, remainder := total/workers, total%workers
	results := make([]buffer, workers)
	var wg sync.WaitGroup
	for i := range results {
		iterations := base
		if i < remainder {
			iterations++
		}
		index := uint64(i)
		wg.Go(func() {
			results[i] = work(index, iterations)
		})
	}
	wg.Wait()

	// Первый буфер уже принадлежит runWorkers, поэтому отдельная итоговая мапа не нужна.
	pixels := results[0]
	for _, partial := range results[1:] {
		pixels.merge(partial)
	}
	return pixels
}

// worker округляет координаты только для записи пикселя. Следующий шаг использует исходные x и y.
func worker(cfg config.Config, iterations int, game *transformation.ChaosGame, frame image.Rectangle) buffer {
	pixels := make(buffer)
	x, y := 0.0, 0.0
	pc := palette.PointColor{CurrentCoefficient: 0.5}
	functions := len(cfg.Functions.FunctionsWeights)
	affine := len(cfg.AffineParams.CoefficientsSet)
	last := float64(max(cfg.Width, cfg.Height) - 1)

	for range iterations {
		a := game.AffineRand(affine)
		x, y = cfg.AffineParams.Apply(x, y, a)
		f := game.NonLinearRand()
		var err error
		x, y, err = cfg.Functions.Apply(x, y, f)
		if err != nil {
			continue
		}
		// Даже точка за границей кадра влияет на цвет следующей точки.
		k := pc.GetCoefficient(functions, affine, f, a)
		point := image.Pt(
			int(math.Round((maxCoord-x)/(2*maxCoord)*last)),
			int(math.Round((maxCoord-y)/(2*maxCoord)*last)),
		)
		if !point.In(frame) {
			continue
		}
		point = point.Sub(frame.Min)
		c := palette.GetColor(cfg.Palette, k)
		pixel := pixels[point]
		pixel.count++
		pixel.sumR += uint64(c.R)
		pixel.sumG += uint64(c.G)
		pixel.sumB += uint64(c.B)
		pixels[point] = pixel
	}
	return pixels
}

// merge складывает суммы и счётчики, сохраняя вес каждого попадания.
func (pixels buffer) merge(partial buffer) {
	for point, hit := range partial {
		pixel := pixels[point]
		pixel.count += hit.count
		pixel.sumR += hit.sumR
		pixel.sumG += hit.sumG
		pixel.sumB += hit.sumB
		pixels[point] = pixel
	}
}

// getImage усредняет цвет каждого заполненного пикселя и оставляет фон белым.
func (pixels buffer) getImage(width, height int) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, width, height))
	draw.Draw(img, img.Bounds(), image.White, image.Point{}, draw.Src)
	for point, pixel := range pixels {
		// #nosec G115 -- Среднее значение каждого канала находится в диапазоне от 0 до 255.
		img.SetRGBA(point.X, point.Y, color.RGBA{
			R: uint8(pixel.sumR / pixel.count),
			G: uint8(pixel.sumG / pixel.count),
			B: uint8(pixel.sumB / pixel.count),
			A: 255,
		})
	}
	return img
}
