// Package render строит изображение фрактала методом Chaos Game.
// Для обеих осей используется общий масштаб, а цвет каждого пикселя усредняется по всем попаданиям.
package render

import (
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"math/rand/v2"
	"moodcover/cmd/internal/config"
	"moodcover/cmd/internal/palette"
	"moodcover/cmd/internal/transformation"
	"sync"
)

// Для длинных траекторий повторяем генерацию вместо хранения всех точек в памяти.
const maxCachedIterations = 1_000_000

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
	seed := cfg.Seed
	if seed <= 0 {
		return nil, fmt.Errorf("seed must be positive")
	}
	return render(cfg, uint64(seed), cfg.Iterations <= maxCachedIterations), nil
}

// render использует одинаковые траектории при сохранении точек и при повторной генерации.
func render(cfg config.Config, source uint64, cache bool) *image.RGBA {
	weights := make([]float64, len(cfg.Functions.FunctionsWeights))
	for i, fw := range cfg.Functions.FunctionsWeights {
		weights[i] = fw.Weight
	}
	generate := func(index uint64, iterations int, emit func(sample)) {
		random := rand.New(rand.NewPCG(source, index))
		game := transformation.NewChaosGame(weights, random)
		worker(cfg, iterations, game, emit)
	}
	parts := runWorkers(cfg.Iterations, cfg.Threads, func(index uint64, iterations int) trajectory {
		var part trajectory
		if cache {
			part.points = make([]sample, 0, iterations)
		}
		generate(index, iterations, func(s sample) {
			part.area.add(s.x, s.y)
			if cache {
				part.points = append(part.points, s)
			}
		})
		return part
	})
	var area bounds
	for _, part := range parts {
		if b := part.area; b.valid {
			area.add(b.minX, b.minY)
			area.add(b.maxX, b.maxY)
		}
	}
	if !area.valid {
		return buffer{}.getImage(cfg.Width, cfg.Height)
	}
	view := area.fit(cfg.Width, cfg.Height)
	results := runWorkers(cfg.Iterations, cfg.Threads, func(index uint64, iterations int) buffer {
		pixels := make(buffer)
		plot := func(s sample) { pixels.add(view.project(s), s.c) }
		if cache {
			for _, s := range parts[index].points {
				plot(s)
			}
		} else {
			generate(index, iterations, plot)
		}
		return pixels
	})
	return mergeBuffers(results).getImage(cfg.Width, cfg.Height)
}

type trajectory struct {
	area   bounds
	points []sample
}

// runWorkers распределяет итерации и возвращает результаты в порядке индексов.
func runWorkers[T any](total, threads int, work func(uint64, int) T) []T {
	workers := min(total, threads)
	base, remainder := total/workers, total%workers
	results := make([]T, workers)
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
	return results
}

// mergeBuffers использует первый буфер для накопления итоговых сумм.
func mergeBuffers(results []buffer) buffer {
	pixels := results[0]
	for _, partial := range results[1:] {
		pixels.merge(partial)
	}
	return pixels
}

// worker передаёт только видимые точки, сохраняя состояние траектории за границами кадра.
func worker(cfg config.Config, iterations int, game *transformation.ChaosGame, emit func(sample)) {
	x, y := 0.0, 0.0
	pc := palette.PointColor{CurrentCoefficient: 0.5}
	functions := len(cfg.Functions.FunctionsWeights)
	affine := len(cfg.AffineParams.CoefficientsSet)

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
		s := sample{x: x, y: y}
		if s.visible() {
			s.c = palette.GetColor(cfg.Palette, k)
			emit(s)
		}
	}
}

func (pixels buffer) add(point image.Point, c color.RGBA) {
	pixel := pixels[point]
	pixel.count++
	pixel.sumR += uint64(c.R)
	pixel.sumG += uint64(c.G)
	pixel.sumB += uint64(c.B)
	pixels[point] = pixel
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
