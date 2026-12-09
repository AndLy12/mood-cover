package render

import (
	"image/color"
	"testing"
)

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
func TestGetColor(t *testing.T) {
	pc := PointColor{}
	for _, tc := range []struct {
		k    float64
		want color.RGBA
	}{
		{0, color.RGBA{48, 31, 35, 255}}, {0.125, color.RGBA{111, 55, 39, 255}},
		{0.5, color.RGBA{240, 91, 48, 255}}, {1, color.RGBA{255, 227, 107, 255}},
	} {
		if got := pc.GetColor("warm", tc.k); got != tc.want {
			t.Errorf("warm(%g) = %v, want %v", tc.k, got, tc.want)
		}
	}
}
