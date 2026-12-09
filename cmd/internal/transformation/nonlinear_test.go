package transformation

import (
	"math"
	"testing"
)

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
