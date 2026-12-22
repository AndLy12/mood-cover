package config

import (
	"errors"
	"io"
	"moodcover/cmd/internal/transformation"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"testing"
)

// loadSettings записывает JSON во временный файл и загружает его в переданную конфигурацию.
func loadSettings(t *testing.T, c *Config, data string) error {
	t.Helper()
	path := filepath.Join(t.TempDir(), "settings.json")
	if err := os.WriteFile(path, []byte(data), 0o600); err != nil {
		t.Fatal(err)
	}
	return c.LoadJSON(path, io.Discard)
}

// TestLoadJSONLayers проверяет сохранение пропущенных полей и приоритет явных значений над пресетом из файла.
func TestLoadJSONLayers(t *testing.T) {
	unchanged := Default()
	partial := Default()
	partial.Width, partial.Seed = 800, 0
	energy := Default()
	if err := energy.ApplyPreset("energy"); err != nil {
		t.Fatal(err)
	}
	energy.Width, energy.Threads, energy.Seed, energy.Output = 800, 2, 42, "file.png"
	party := Default()
	if err := party.ApplyPreset("party"); err != nil {
		t.Fatal(err)
	}
	party.Palette, party.Height, party.Iterations = "cold", 600, 500
	for _, tc := range []struct {
		name, data string
		want       Config
	}{
		{"empty_object", "{} \n\t", unchanged},
		{"partial", `{"width":800,"seed":0}`, partial},
		{"preset", `{"width":800,"preset":"energy","threads":2,"seed":42,"output":"file.png"}`, energy},
		{"override_preset", `{"preset":"party","palette":"cold","height":600,"iterations":500}`, party},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := Default()
			if err := loadSettings(t, &got, tc.data); err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("got %+v, want %+v", got, tc.want)
			}
		})
	}
}

// TestLoadJSONTransformations проверяет замену списков пресета, порядок функций и действие аффинных преобразований.
func TestLoadJSONTransformations(t *testing.T) {
	c := Default()
	err := loadSettings(t, &c, `{"preset":"party","functions":["swirl:4","disc:0.5"],
 "affine_params":[[1,0,0,0,1,0],[1,0,3,0,1,-2]]}`)
	if err != nil {
		t.Fatal(err)
	}
	want := []transformation.FunctionsWeights{{Name: "swirl", Weight: 4}, {Name: "disc", Weight: 0.5}}
	if !slices.Equal(c.Functions.FunctionsWeights, want) {
		t.Errorf("functions = %v, want %v", c.Functions.FunctionsWeights, want)
	}
	if n := len(c.AffineParams.CoefficientsSet); n != 2 {
		t.Fatalf("got %d affine sets, want 2", n)
	}
	for i, p := range [][2]float64{{2, 4}, {5, 2}} {
		x, y := c.AffineParams.Apply(2, 4, i)
		if x != p[0] || y != p[1] {
			t.Errorf("set %d: got (%g,%g), want %v", i, x, y, p)
		}
	}
}

// TestLoadJSONErrors проверяет ошибки чтения файла, структуры JSON, значений полей и лишних данных после объекта.
func TestLoadJSONErrors(t *testing.T) {
	t.Run("missing_file", func(t *testing.T) {
		c := Default()
		err := c.LoadJSON(filepath.Join(t.TempDir(), "missing.json"), io.Discard)
		if !errors.Is(err, os.ErrNotExist) {
			t.Fatalf("expected missing file error, got %v", err)
		}
	})
	for _, tc := range []struct{ name, data string }{
		{"empty_file", ""},
		{"invalid_json", "{"},
		{"array", "[]"},
		{"unknown_field", `{"widht":800}`},
		{"unknown_preset", `{"preset":"missing"}`},
		{"second_object", `{"width":800} {}`},
		{"second_scalar", `{} true`},
		{"trailing_garbage", `{} x`},
		{"outside_int", `{"height":9223372036854775808}`},
		{"wrong_type", `{"width":"800"}`},
		{"unknown_function", `{"functions":["missing:1"]}`},
		{"bad_weight", `{"functions":["disc:NaN"]}`},
		{"short_affine", `{"affine_params":[[1,0,0,0,1,0],[1,2]]}`},
		{"long_affine", `{"affine_params":[[1,2,3,4,5,6,7]]}`},
		{"non_finite", `{"affine_params":[[1,0,1e999,0,1,0]]}`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := Default()
			if err := loadSettings(t, &c, tc.data); err == nil {
				t.Errorf("LoadJSON accepted %q", tc.data)
			}
		})
	}
}

// TestInvalidJSONConfig проверяет, что недопустимые параметры отклоняются при загрузке или итоговой валидации.
func TestInvalidJSONConfig(t *testing.T) {
	for _, tc := range []struct{ name, data string }{
		{"zero_width", `{"width":0}`},
		{"negative_height", `{"height":-1}`},
		{"zero_seed", `{"seed":0}`},
		{"palette", `{"palette":"unknown"}`},
		{"empty_functions", `{"functions":[]}`},
		{"empty_affine", `{"affine_params":[]}`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := Default()
			if err := loadSettings(t, &c, tc.data); err == nil && c.Validate() == nil {
				t.Errorf("accepted invalid configuration %s", tc.data)
			}
		})
	}
}

// TestLoadJSONNullCoefficients проверяет, что числовой ноль допустим, а null отклоняется в любой позиции набора.
func TestLoadJSONNullCoefficients(t *testing.T) {
	for _, tc := range []struct {
		name, sets string
		wantErr    bool
		x, y       float64
	}{
		{"identity", "[[1,0,0,0,1,0]]", false, 2, 4},
		{"zeros", "[[0,0,0,0,0,0]]", false, 0, 0},
		{"null_a", "[[null,0,0,0,1,0]]", true, 0, 0},
		{"null_b", "[[1,null,0,0,1,0]]", true, 0, 0},
		{"null_c", "[[1,0,null,0,1,0]]", true, 0, 0},
		{"null_d", "[[1,0,0,null,1,0]]", true, 0, 0},
		{"null_e", "[[1,0,0,0,null,0]]", true, 0, 0},
		{"null_f", "[[1,0,0,0,1,null]]", true, 0, 0},
		{"two_nulls", "[[null,0,0,0,1,null]]", true, 0, 0},
		{"second_set", "[[1,0,0,0,1,0],[1,0,null,0,1,0]]", true, 0, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cfg := Default()
			err := loadSettings(t, &cfg, `{"affine_params":`+tc.sets+`}`)
			if tc.wantErr {
				if err == nil {
					t.Errorf("LoadJSON принял null в %s", tc.sets)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if n := len(cfg.AffineParams.CoefficientsSet); n != 1 {
				t.Fatalf("наборов %d, ожидался один", n)
			}
			x, y := cfg.AffineParams.Apply(2, 4, 0)
			if x != tc.x || y != tc.y {
				t.Errorf("получено (%g, %g), ожидалось (%g, %g)", x, y, tc.x, tc.y)
			}
		})
	}
}
