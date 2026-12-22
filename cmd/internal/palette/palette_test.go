package palette

import (
	"image/color"
	"testing"
)

// TestGetCoefficient проверяет выбор середины интервала и влияние предыдущего коэффициента на следующий шаг.
func TestGetCoefficient(t *testing.T) {
	single := PointColor{CurrentCoefficient: 0.5}
	if got := single.GetCoefficient(1, 1, 0, 0); got != 0.5 {
		t.Fatalf("single transformation: got %g, want 0.5", got)
	}
	multiple := PointColor{CurrentCoefficient: 0.5}
	for _, tc := range []struct {
		index int
		want  float64
	}{{4, 0.75}, {0, 0.375}} {
		if got := multiple.GetCoefficient(1, 5, 0, tc.index); got != tc.want {
			t.Fatalf("index %d: got %g, want %g", tc.index, got, tc.want)
		}
	}
}

// TestGetColor проверяет края палитры warm, её середину и округление промежуточного цвета.
func TestGetColor(t *testing.T) {
	pc := PointColor{}
	for _, tc := range []struct {
		k    float64
		want color.RGBA
	}{
		{0, color.RGBA{48, 31, 35, 255}},
		{0.125, color.RGBA{111, 55, 39, 255}},
		{0.5, color.RGBA{240, 91, 48, 255}},
		{1, color.RGBA{255, 227, 107, 255}},
	} {
		if got := pc.GetColor("warm", tc.k); got != tc.want {
			t.Errorf("warm(%g) = %v, want %v", tc.k, got, tc.want)
		}
	}
}

// TestPaletteIntervals проверяет выбор интервала, точные цвета всех палитр и интерполяцию убывающего канала.
func TestPaletteIntervals(t *testing.T) {
	pc := PointColor{CurrentCoefficient: 0.5}
	// Вторая из четырёх функций занимает [0.25, 0.5], середина интервала — 0.375.
	if k := pc.GetCoefficient(4, 3, 1, 1); k != 0.4375 || pc.CurrentCoefficient != k {
		t.Fatalf("coefficient = %g, stored %g, want 0.4375", k, pc.CurrentCoefficient)
	}
	for _, name := range []string{"warm", "cold", "neon", "pastel", "mono"} {
		t.Run(name, func(t *testing.T) {
			colors := Palettes[name]
			if len(colors) < 2 {
				t.Fatal("missing palette stops")
			}
			for i, want := range colors {
				k := float64(i) / float64(len(colors)-1)
				if got := pc.GetColor(name, k); got != want {
					t.Errorf("k=%g: got %v, want %v", k, got, want)
				}
			}
		})
	}
	if got := pc.GetColor("neon", 0.125); got != (color.RGBA{211, 43, 204, 255}) {
		t.Errorf("neon midpoint = %v", got)
	}
}
