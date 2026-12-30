package render

import (
	"bytes"
	"image"
	"image/color"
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
	if len(pixels) != 1 || pixels[image.Pt(27, 32)] != want {
		t.Fatalf("painted pixels %v, want only (27,32) with %v", pixels, want)
	}
}

// TestRenderCenteredCrop проверяет положение точки после центральной обрезки горизонтального и вертикального кадров.
func TestRenderCenteredCrop(t *testing.T) {
	for _, tc := range []struct {
		name          string
		width, height int
		x, y          float64
		want          image.Point
	}{
		// При масштабе ±10 eyefish переводит единицу в 1,5. В квадрате 8×8 получаем (3, 4) и (4, 3).
		// При обрезке до четырёх пикселей по короткой стороне с каждого края убираются два пикселя.
		{"landscape", 8, 4, 1, 0, image.Pt(3, 2)},
		{"portrait", 4, 8, 0, 1, image.Pt(2, 3)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cfg := renderConfig()
			cfg.Width, cfg.Height, cfg.Iterations = tc.width, tc.height, 1
			cfg.AffineParams = *transformation.NewAffine([][6]float64{{0, 0, tc.x, 0, 0, tc.y}})
			pixels := paintedPixels(renderImage(t, cfg, 1))
			if _, ok := pixels[tc.want]; len(pixels) != 1 || !ok {
				t.Fatalf("painted pixels %v, want exactly one at %v", pixels, tc.want)
			}
		})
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
	if len(pixels) != 1 || pixels[image.Pt(50, 42)] != want {
		t.Fatalf("got %v, want only (50,42) with %v", pixels, want)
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
		got := runWorkers(3, 3, func(index uint64, _ int) buffer {
			<-ready[index]
			v := index + 1
			partial := buffer{point: {count: 1, sumR: v, sumG: 2 * v, sumB: 3 * v}}
			if next := slices.Index(order, index) + 1; next < len(order) {
				close(ready[order[next]])
			}
			return partial
		})
		if len(got) != 1 || got[point] != want {
			t.Errorf("order %v: got %v, want %v", order, got, want)
		}
	}
}
