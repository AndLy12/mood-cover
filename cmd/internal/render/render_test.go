package render

import (
	"bytes"
	"image"
	"image/color"
	"math/rand/v2"
	"testing"

	"moodcover/cmd/internal/config"
	"moodcover/cmd/internal/transformation"
)

func renderConfig() config.Config {
	return config.Config{Width: 64, Height: 64, Iterations: 500, Threads: 1, Palette: "warm",
		Functions:    transformation.NonLinear{FunctionsWeights: []transformation.FunctionsWeights{{Name: "eyefish", Weight: 1}}},
		AffineParams: *transformation.NewAffine([][6]float64{{0.5, 0, -1, 0, 0.5, 0}, {0.5, 0, 1, 0, 0.5, 0}}),
	}
}

func renderImage(t *testing.T, cfg config.Config, seed uint64) *image.RGBA {
	t.Helper()
	img, err := Render(cfg, rand.New(rand.NewPCG(seed, 1)))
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
func TestRenderContent(t *testing.T) {
	if len(paintedPixels(renderImage(t, renderConfig(), 1))) == 0 {
		t.Fatal("all pixels are white")
	}
}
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
func TestRenderBlendsHits(t *testing.T) {
	cfg := renderConfig()
	cfg.Iterations = 2
	cfg.AffineParams = *transformation.NewAffine([][6]float64{{0, 0, 1, 0, 0, 0}, {0, 0, 1, 0, 0, 0}})
	// С генератором PCG(11, 1) сначала выбирается индекс 0, затем 1.
	// В палитре warm коэффициентам 0,25 и 0,625 соответствуют цвета (174, 78, 42) и (245, 127, 47).
	want := color.RGBA{(174 + 245) / 2, (78 + 127) / 2, (42 + 47) / 2, 255}
	pixels := paintedPixels(renderImage(t, cfg, 11))
	if len(pixels) != 1 || pixels[image.Pt(0, 32)] != want {
		t.Fatalf("painted pixels %v, want only (0,32) with %v", pixels, want)
	}
}
func TestRenderCenteredCrop(t *testing.T) {
	for _, tc := range []struct {
		name          string
		width, height int
		x, y          float64
		want          image.Point
	}{
		// В квадрате 8×8 точки попадают в пиксели (0, 4) и (4, 0).
		// При обрезке до четырёх пикселей по короткой стороне с каждого края убираются два пикселя.
		{"landscape", 8, 4, 1, 0, image.Pt(0, 2)},
		{"portrait", 4, 8, 0, 1, image.Pt(2, 0)},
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
