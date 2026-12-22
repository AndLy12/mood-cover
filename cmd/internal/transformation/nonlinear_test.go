package transformation

import (
	"math"
	"slices"
	"testing"
)

// checkPoint проверяет конечность обеих координат и их совпадение с ожидаемой точкой с точностью 1e-9.
func checkPoint(t *testing.T, x, y, wantX, wantY float64) {
	t.Helper()
	for _, v := range []float64{x, y} {
		if math.IsNaN(v) || math.IsInf(v, 0) {
			t.Fatalf("non-finite point (%g, %g)", x, y)
		}
	}
	if math.Abs(x-wantX) > 1e-9 || math.Abs(y-wantY) > 1e-9 {
		t.Fatalf("got (%g, %g), want (%g, %g)", x, y, wantX, wantY)
	}
}

// TestNonlinearFunctions проверяет каждую формулу на известной точке и отдельно в начале координат.
func TestNonlinearFunctions(t *testing.T) {
	for _, tc := range []struct {
		name               string
		apply              func(float64, float64) (float64, float64, error)
		x, y, wantX, wantY float64
		originError        bool
	}{
		{"handkerchief", HandkerchiefApply, 0, 1, math.Sin(1), math.Cos(1), false},
		{"swirl", SwirlApply, 1, 0, math.Sin(1), math.Cos(1) / 2, false},
		{"disc", DiscApply, 1, 0, 0, -0.75, false},
		{"hyperbolic", HyperbolicApply, 3, 4, 0.12, 4, true},
		{"eyefish", EyeFishApply, 3, 4, 1.5, 2, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			x, y, err := tc.apply(tc.x, tc.y)
			if err != nil {
				t.Fatal(err)
			}
			checkPoint(t, x, y, tc.wantX, tc.wantY)
			t.Run("origin", func(t *testing.T) {
				x, y, err := tc.apply(0, 0)
				if (err != nil) != tc.originError {
					t.Fatalf("origin error = %v, want error %t", err, tc.originError)
				}
				if err == nil {
					checkPoint(t, x, y, 0, 0)
				}
			})
		})
	}
}

// TestNonLinearApply проверяет выбор нелинейной функции по её позиции в списке.
func TestNonLinearApply(t *testing.T) {
	nl := NonLinear{FunctionsWeights: []FunctionsWeights{{Name: "eyefish", Weight: 1}, {Name: "hyperbolic", Weight: 1}}}
	for i, want := range [][2]float64{{1.5, 2}, {0.12, 4}} {
		x, y, err := nl.Apply(3, 4, i)
		if err != nil {
			t.Fatal(err)
		}
		checkPoint(t, x, y, want[0], want[1])
	}
}

// TestNewNonLinear проверяет сохранение порядка и весов функций, а также отклонение неверных записей.
func TestNewNonLinear(t *testing.T) {
	nl, err := NewNonLinear([]string{"disc:0.5", "swirl:4", "eyefish:1"})
	if err != nil {
		t.Fatal(err)
	}
	want := []FunctionsWeights{{"disc", 0.5}, {"swirl", 4}, {"eyefish", 1}}
	if !slices.Equal(nl.FunctionsWeights, want) {
		t.Fatalf("got %v, want %v", nl.FunctionsWeights, want)
	}
	for _, field := range []string{"", "disc", "disc:", "disc:1:2", "missing:1", "disc:abc", "disc:0", "disc:-1", "disc:NaN", "disc:+Inf", "disc:-Inf"} {
		t.Run("invalid/"+field, func(t *testing.T) {
			if _, err := NewNonLinear([]string{"swirl:1", field}); err == nil {
				t.Errorf("accepted %q", field)
			}
		})
	}
}

// TestNonLinearApplyError проверяет передачу ошибки hyperbolic через метод Apply в начале координат.
func TestNonLinearApplyError(t *testing.T) {
	nl, err := NewNonLinear([]string{"eyefish:1", "hyperbolic:1"})
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := nl.Apply(0, 0, 1); err == nil {
		t.Error("expected hyperbolic error at origin")
	}
}
