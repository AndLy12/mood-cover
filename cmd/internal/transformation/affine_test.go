package transformation

import "testing"

// TestAffineApply проверяет тождественное преобразование, сдвиг, смешивание координат и выбор набора по индексу.
func TestAffineApply(t *testing.T) {
	identity := [6]float64{1, 0, 0, 0, 1, 0}
	shift := [6]float64{1, 0, 4, 0, 1, -2}
	for _, tc := range []struct {
		name               string
		sets               [][6]float64
		index              int
		x, y, wantX, wantY float64
	}{
		{"identity", [][6]float64{identity}, 0, 2, -3, 2, -3},
		{"translation", [][6]float64{shift}, 0, 0, 0, 4, -2},
		{"both coordinates", [][6]float64{{2, 3, 5, -1, 4, 7}}, 0, 2, -3, 0, -7},
		{"first set", [][6]float64{identity, shift}, 0, 0, 0, 0, 0},
		{"second set", [][6]float64{identity, shift}, 1, 0, 0, 4, -2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			x, y := NewAffine(tc.sets).Apply(tc.x, tc.y, tc.index)
			if x != tc.wantX || y != tc.wantY {
				t.Fatalf("Apply returned (%g, %g), want (%g, %g)", x, y, tc.wantX, tc.wantY)
			}
		})
	}
}
