package transformation

import (
	"math/rand/v2"
	"testing"
)

type fixedRandom struct {
	value float64
	bound int
}

// Float64 возвращает заданное тестом значение для точной проверки границ интервалов.
func (r *fixedRandom) Float64() float64 { return r.value }

// IntN запоминает переданную границу и возвращает фиксированный индекс для проверки AffineRand.
func (r *fixedRandom) IntN(n int) int { r.bound = n; return 4 }

// TestNonLinearRand проверяет выбор функции внутри весовых интервалов и на их общих границах.
func TestNonLinearRand(t *testing.T) {
	game := NewChaosGame([]float64{1, 2, 1}, rand.New(rand.NewPCG(1, 1)))
	for _, tc := range []struct {
		value float64
		want  int
	}{{0, 0}, {0.249, 0}, {0.25, 1}, {0.749, 1}, {0.75, 2}, {0.999, 2}} {
		game.Generator = &fixedRandom{value: tc.value}
		if got := game.NonLinearRand(); got != tc.want {
			t.Errorf("Float64 %g: got index %d, want %d", tc.value, got, tc.want)
		}
	}
}

// TestAffineRand проверяет передачу числа преобразований генератору и возврат выбранного индекса.
func TestAffineRand(t *testing.T) {
	r := &fixedRandom{}
	game := ChaosGame{Generator: r}
	if got := game.AffineRand(5); got != 4 || r.bound != 5 {
		t.Fatalf("IntN(%d) returned through AffineRand as %d, want IntN(5) and 4", r.bound, got)
	}
}
