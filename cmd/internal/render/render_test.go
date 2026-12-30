package render

import (
	"bytes"
	"image"
	"image/color"
	"math"
	"moodcover/cmd/internal/config"
	"moodcover/cmd/internal/transformation"
	"slices"
	"testing"
)

// renderConfig создаёт небольшой квадратный кадр с двумя аффинными преобразованиями и функцией eyefish.
func renderConfig() config.Config {
	return config.Config{
		Width: 64, Height: 64, Iterations: 500, Threads: 1, Palette: "warm",
		Functions:    transformation.NonLinear{FunctionsWeights: []transformation.FunctionsWeights{{Name: "eyefish", Weight: 1}}},
		AffineParams: *transformation.NewAffine([][6]float64{{0.5, 0, -1, 0, 0.5, 0}, {0.5, 0, 1, 0, 0.5, 0}}),
	}
}

// renderImage запускает рендер с заданным seed и проверяет наличие изображения и его границы.
func renderImage(t *testing.T, cfg config.Config, seed int) *image.RGBA {
	t.Helper()
	cfg.Seed = seed
	img, err := Render(cfg)
	if err != nil {
		t.Fatal(err)
	}
	if img == nil {
		t.Fatal("Render returned a nil image")
	}
	if want := image.Rect(0, 0, cfg.Width, cfg.Height); img.Bounds() != want {
		t.Fatalf("bounds %v, want %v", img.Bounds(), want)
	}
	return img
}

// paintedPixels возвращает координаты и цвета пикселей, отличающихся от белого фона.
func paintedPixels(img *image.RGBA) map[image.Point]color.RGBA {
	pixels := make(map[image.Point]color.RGBA)
	for y := 0; y < img.Bounds().Dy(); y++ {
		for x := 0; x < img.Bounds().Dx(); x++ {
			c := img.RGBAAt(x, y)
			if c != (color.RGBA{255, 255, 255, 255}) {
				pixels[image.Pt(x, y)] = c
			}
		}
	}
	return pixels
}

// TestRenderContent проверяет, что после рендера хотя бы один пиксель отличается от фона.
func TestRenderContent(t *testing.T) {
	if len(paintedPixels(renderImage(t, renderConfig(), 1))) == 0 {
		t.Fatal("all pixels are white")
	}
}

// TestRenderSeed проверяет воспроизводимость пикселей и влияние смены seed на выбранную конфигурацию.
func TestRenderSeed(t *testing.T) {
	cfg := renderConfig()
	first := renderImage(t, cfg, 1)
	if !bytes.Equal(first.Pix, renderImage(t, cfg, 1).Pix) {
		t.Error("same seed produced different pixels")
	}
	if bytes.Equal(first.Pix, renderImage(t, cfg, 2).Pix) {
		t.Error("different seeds produced identical pixels")
	}
}

// TestRenderBlendsHits проверяет усреднение каналов RGB при двух попаданиях в один пиксель.
func TestRenderBlendsHits(t *testing.T) {
	cfg := renderConfig()
	cfg.Iterations = 2
	cfg.AffineParams = *transformation.NewAffine([][6]float64{{0, 0, 1, 0, 0, 0}, {0, 0, 1, 0, 0, 0}})
	// С генератором PCG(6, 0) сначала выбирается индекс 0, затем 1.
	// В палитре warm коэффициентам 0,25 и 0,625 соответствуют цвета (174, 78, 42) и (245, 127, 47).
	want := color.RGBA{(174 + 245) / 2, (78 + 127) / 2, (42 + 47) / 2, 255}
	pixels := paintedPixels(renderImage(t, cfg, 6))
	if len(pixels) != 1 || pixels[image.Pt(32, 32)] != want {
		t.Fatalf("painted pixels %v, want only (32,32) with %v", pixels, want)
	}
}

// TestFrameFit проверяет общий масштаб, центрирование и вырожденные размеры кадра.
func TestFrameFit(t *testing.T) {
	var area bounds
	area.add(1, 2)
	area.add(3, 3)
	for _, tc := range []struct {
		w, h        int
		first, last image.Point
	}{
		{101, 101, image.Pt(100, 75), image.Pt(0, 25)},
		{201, 51, image.Pt(150, 50), image.Pt(50, 0)},
		{1, 51, image.Pt(0, 50), image.Pt(0, 0)},
		{51, 1, image.Pt(50, 0), image.Pt(0, 0)},
		{1, 1, image.Point{}, image.Point{}},
	} {
		view := area.fit(tc.w, tc.h)
		first, last := view.project(sample{x: 1, y: 2}), view.project(sample{x: 3, y: 3})
		if first != tc.first || last != tc.last {
			t.Errorf("%dx%d: got %v and %v, want %v and %v", tc.w, tc.h, first, last, tc.first, tc.last)
		}
	}
}

func TestVisibleRange(t *testing.T) {
	for _, value := range []float64{-5, 0, 5} {
		if !(sample{x: value, y: value}).visible() {
			t.Errorf("excluded %v", value)
		}
	}
	for _, value := range []float64{-5.01, 5.01, math.Inf(1), math.Inf(-1), math.NaN()} {
		if (sample{x: value}).visible() || (sample{y: value}).visible() {
			t.Errorf("accepted %v", value)
		}
	}
}

// TestRenderSkippedPoints проверяет, что точки вне кадра и особые точки с ошибкой оставляют фон белым.
func TestRenderSkippedPoints(t *testing.T) {
	for _, tc := range []struct {
		name, function string
		y              float64
	}{
		{"outside_crop", "hyperbolic", 8},
		{"undefined_at_origin", "hyperbolic", 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cfg := renderConfig()
			cfg.Width, cfg.Height, cfg.Iterations = 8, 4, 3
			cfg.Functions.FunctionsWeights[0].Name = tc.function
			cfg.AffineParams = *transformation.NewAffine([][6]float64{{0, 0, 0, 0, 0, tc.y}})
			if got := paintedPixels(renderImage(t, cfg, 1)); len(got) != 0 {
				t.Errorf("expected empty background, got %v", got)
			}
		})
	}
}

// TestRenderPreset проверяет, что каждый пресет даёт несколько закрашенных пикселей на небольшом изображении.
func TestRenderPreset(t *testing.T) {
	for _, name := range []string{"chill", "energy", "focus", "party"} {
		t.Run(name, func(t *testing.T) {
			cfg := config.Default()
			if err := cfg.ApplyPreset(name); err != nil {
				t.Fatal(err)
			}
			cfg.Width, cfg.Height, cfg.Iterations = 96, 64, 1000
			pixels := paintedPixels(renderImage(t, cfg, cfg.Seed))
			if len(pixels) < 2 {
				t.Fatalf("only %d painted pixels", len(pixels))
			}
		})
	}
}

// TestRenderReturnsToFrame проверяет, что точка вне кадра сохраняет координаты и влияет на цвет.
func TestRenderReturnsToFrame(t *testing.T) {
	cfg := renderConfig()
	cfg.Width, cfg.Height, cfg.Iterations = 101, 101, 2
	cfg.Functions.FunctionsWeights[0].Name = "hyperbolic"
	// PCG(6, 0) выбирает сначала (0, 12.5), затем (0, 12.5 - 0.875*y).
	// На оси Y функция hyperbolic сохраняет y. Вторая точка (0, 1.5625) попадает в кадр.
	cfg.AffineParams = *transformation.NewAffine([][6]float64{
		{0, 0, 0, 0, 0, 12.5},
		{0, 0, 0, 0, -0.875, 12.5},
	})
	pixels := paintedPixels(renderImage(t, cfg, 6))
	want := color.RGBA{245, 127, 47, 255}
	if len(pixels) != 1 || pixels[image.Pt(50, 50)] != want {
		t.Fatalf("got %v, want only (50,50) with %v", pixels, want)
	}
}

// TestRenderParallel проверяет повторяемость при неделимом остатке и избытке воркеров.
func TestRenderParallel(t *testing.T) {
	for _, tc := range []struct{ threads, iterations int }{{2, 1003}, {4, 1003}, {4, 3}} {
		cfg := renderConfig()
		cfg.Threads, cfg.Iterations = tc.threads, tc.iterations
		first := renderImage(t, cfg, 42)
		if len(paintedPixels(first)) == 0 || !bytes.Equal(first.Pix, renderImage(t, cfg, 42).Pix) {
			t.Errorf("threads=%d iterations=%d: expected a nonempty reproducible image", tc.threads, tc.iterations)
		}
	}
}

// TestWorkerIterations проверяет нагрузку каждого воркера и общее число итераций.
func TestWorkerIterations(t *testing.T) {
	for _, tc := range []struct {
		total, threads int
		want           []int
	}{
		{7, 1, []int{7}},
		{12, 4, []int{3, 3, 3, 3}},
		{1003, 4, []int{251, 251, 251, 250}},
		{3, 4, []int{1, 1, 1, 0}},
	} {
		loads := make([]int, tc.threads)
		runWorkers(tc.total, tc.threads, func(index uint64, iterations int) buffer {
			loads[index] = iterations
			return buffer{}
		})
		sum := 0
		for _, n := range loads {
			sum += n
		}
		if sum != tc.total || !slices.Equal(loads, tc.want) {
			t.Errorf("got %v (sum %d), want %v (sum %d)", loads, sum, tc.want, tc.total)
		}
	}
}

// TestWorkerOrder задаёт порядок готовности буферов без задержек по времени.
func TestWorkerOrder(t *testing.T) {
	point := image.Pt(2, 3)
	want := pixelAccumulator{count: 3, sumR: 6, sumG: 12, sumB: 18}
	for _, order := range [][]uint64{{0, 1, 2}, {2, 1, 0}, {1, 0, 2}} {
		ready := []chan struct{}{make(chan struct{}), make(chan struct{}), make(chan struct{})}
		close(ready[order[0]])
		parts := runWorkers(3, 3, func(index uint64, _ int) buffer {
			<-ready[index]
			v := index + 1
			partial := buffer{point: {count: 1, sumR: v, sumG: 2 * v, sumB: 3 * v}}
			if next := slices.Index(order, index) + 1; next < len(order) {
				close(ready[order[next]])
			}
			return partial
		})
		got := mergeBuffers(parts)
		if len(got) != 1 || got[point] != want {
			t.Errorf("order %v: got %v, want %v", order, got, want)
		}
	}
}

// TestReplay сравнивает два способа получения точек при одном и том же seed.
func TestReplay(t *testing.T) {
	cfg := config.Default()
	cfg.Width, cfg.Height, cfg.Threads, cfg.Iterations = 101, 57, 4, 1003
	cached := render(cfg, 42, true)
	repeated := render(cfg, 42, false)
	if !bytes.Equal(cached.Pix, repeated.Pix) {
		t.Fatal("regenerated trajectories changed the image")
	}
}

// TestTinyFractal проверяет, что округление до пикселей происходит после выбора масштаба.
func TestTinyFractal(t *testing.T) {
	cfg := renderConfig()
	cfg.Width, cfg.Height, cfg.Threads = 101, 51, 4
	cfg.AffineParams = *transformation.NewAffine([][6]float64{
		{0, 0, 1.00001, 0, 0, 0},
		{0, 0, 1.00002, 0, 0, 0},
	})
	pixels := paintedPixels(renderImage(t, cfg, 42))
	if len(pixels) != 2 || pixels[image.Pt(0, 25)].A != 255 || pixels[image.Pt(100, 25)].A != 255 {
		t.Fatalf("expected both edges of the centered row, got %v", pixels)
	}
}
