package config

import (
	"math"
	"moodcover/cmd/internal/transformation"
	"reflect"
	"slices"
	"testing"
)

// TestDefault проверяет, что начальная конфигурация соответствует пресету chill и проходит валидацию.
func TestDefault(t *testing.T) {
	got := Default()
	want := Config{Seed: 5, Threads: 1, Output: "result.png"}
	if err := want.ApplyPreset("chill"); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("Default() = %+v, want %+v", got, want)
	}
	if err := got.Validate(); err != nil {
		t.Fatal(err)
	}
}

// TestApplyPreset проверяет состав пресетов, сохранение параметров запуска и отказ при неизвестном имени.
func TestApplyPreset(t *testing.T) {
	for _, tc := range []struct {
		name, palette     string
		width, iterations int
		functions         []transformation.FunctionsWeights
		sets              int
	}{
		{"chill", "warm", 1920, 10000, []transformation.FunctionsWeights{{Name: "eyefish", Weight: 4}, {Name: "handkerchief", Weight: 1}}, 2},
		{"energy", "neon", 1080, 25000, []transformation.FunctionsWeights{{Name: "swirl", Weight: 4}, {Name: "disc", Weight: 1}}, 3},
		{"focus", "mono", 1080, 15000, []transformation.FunctionsWeights{{Name: "eyefish", Weight: 1}}, 3},
		{"party", "pastel", 1920, 40000, []transformation.FunctionsWeights{{Name: "swirl", Weight: 2}, {Name: "handkerchief", Weight: 2}, {Name: "disc", Weight: 1}}, 4},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := Config{Threads: 3, Seed: 42, Output: "file.png"}
			if err := c.ApplyPreset(tc.name); err != nil {
				t.Fatal(err)
			}
			if c.Width != tc.width || c.Height != 1080 || c.Iterations != tc.iterations || c.Palette != tc.palette {
				t.Errorf("unexpected preset settings: %+v", c)
			}
			if c.Threads != 3 || c.Seed != 42 || c.Output != "file.png" {
				t.Errorf("preset overwrote unrelated fields: %+v", c)
			}
			if !slices.Equal(c.Functions.FunctionsWeights, tc.functions) {
				t.Errorf("functions = %v, want %v", c.Functions.FunctionsWeights, tc.functions)
			}
			if n := len(c.AffineParams.CoefficientsSet); n != tc.sets {
				t.Errorf("got %d affine sets, want %d", n, tc.sets)
			}
			if err := c.Validate(); err != nil {
				t.Fatal(err)
			}
		})
	}
	c := Default()
	if err := c.ApplyPreset("missing"); err == nil {
		t.Error("accepted unknown preset")
	}
}

// TestValidate проверяет минимальные допустимые значения, палитры и отклонение недопустимых размеров и параметров.
func TestValidate(t *testing.T) {
	for _, name := range []string{"warm", "cold", "neon", "pastel", "mono"} {
		t.Run(name, func(t *testing.T) {
			c := Default()
			c.Width, c.Height, c.Threads, c.Iterations, c.Seed, c.Palette = 1, 1, 1, 1, 1, name
			if err := c.Validate(); err != nil {
				t.Fatal(err)
			}
		})
	}
	for _, tc := range []struct {
		name   string
		change func(*Config)
	}{
		{"width", func(c *Config) { c.Width = 0 }},
		{"height", func(c *Config) { c.Height = 0 }},
		{"iterations", func(c *Config) { c.Iterations = 0 }},
		{"threads", func(c *Config) { c.Threads = 0 }},
		{"output_empty", func(c *Config) { c.Output = "" }},
		{"output_extension", func(c *Config) { c.Output = "file.jpg" }},
		{"palette", func(c *Config) { c.Palette = "missing" }},
		{"negative_width", func(c *Config) { c.Width = -1 }},
		{"negative_height", func(c *Config) { c.Height = -1 }},
		{"negative_iterations", func(c *Config) { c.Iterations = -1 }},
		{"negative_threads", func(c *Config) { c.Threads = -1 }},
		{"negative_seed", func(c *Config) { c.Seed = -1 }},
		{"zero_seed", func(c *Config) { c.Seed = 0 }},
		// Размеры помещаются в int по отдельности, но для RGBA нужно четыре байта на пиксель.
		{"overflow_area", func(c *Config) { c.Width, c.Height = math.MaxInt/8+1, 2 }},
		{"overflow_int", func(c *Config) { c.Width, c.Height = math.MaxInt/4+1, 1 }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := Default()
			tc.change(&c)
			if err := c.Validate(); err == nil {
				t.Errorf("Validate accepted %+v", c)
			}
		})
	}
}
