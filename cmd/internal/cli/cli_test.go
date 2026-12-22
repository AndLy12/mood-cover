package cli

import (
	"bytes"
	"errors"
	"flag"
	"io"
	"math"
	"moodcover/cmd/internal/config"
	"moodcover/cmd/internal/transformation"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

const settings = `{"preset":"energy","width":800,"threads":2,"seed":42,"output":"file.png"}`

// writeSettings записывает содержимое конфигурации во временный файл и возвращает его путь.
func writeSettings(t *testing.T, data string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "settings.json")
	if err := os.WriteFile(path, []byte(data), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

// parseArgs применяет аргументы к новой конфигурации по умолчанию и отмечает панику как сбой подтеста.
func parseArgs(t *testing.T, args []string, diagnostics *bytes.Buffer) (config.Config, error) {
	t.Helper()
	// Паника проваливает текущий подтест, остальные случаи продолжат выполняться.
	defer func() {
		if p := recover(); p != nil {
			t.Fatalf("ParseTo(%q): паника: %v", args, p)
		}
	}()
	cfg := config.Default()
	err := ParseTo(args, diagnostics, &cfg)
	return cfg, err
}

// mustParse возвращает конфигурацию или прерывает тест с диагностикой разбора аргументов.
func mustParse(t *testing.T, args ...string) config.Config {
	t.Helper()
	var diagnostics bytes.Buffer
	cfg, err := parseArgs(t, args, &diagnostics)
	if err != nil {
		t.Fatalf("ParseTo(%q): %v\n%s", args, err, diagnostics.String())
	}
	return cfg
}

// checkField сравнивает значения поля и при расхождении указывает его имя.
func checkField[T comparable](t *testing.T, name string, got, want T) {
	t.Helper()
	if got != want {
		t.Errorf("%s: получено %v, ожидалось %v", name, got, want)
	}
}

// customConfig создаёт конфигурацию с нестандартными значениями, чтобы заметить случайный сброс настроек.
func customConfig() config.Config {
	cfg := config.Default()
	cfg.Width = 900
	cfg.Height = 720
	cfg.Seed = 42
	cfg.Output = "custom.png"
	return cfg
}

// TestParseToUpdatesProvidedConfig проверяет, что вызывающий код видит изменения ширины и seed.
func TestParseToUpdatesProvidedConfig(t *testing.T) {
	cfg := customConfig()
	var diagnostics bytes.Buffer
	if err := ParseTo([]string{"--width", "640", "--seed", "7"}, &diagnostics, &cfg); err != nil {
		t.Fatalf("ParseTo: %v\n%s", err, diagnostics.String())
	}
	checkField(t, "Width", cfg.Width, 640)
	checkField(t, "Seed", cfg.Seed, 7)
	checkField(t, "Height", cfg.Height, 720)
	checkField(t, "Output", cfg.Output, "custom.png")
}

// checkConfig сравнивает конфигурации целиком, включая содержимое вложенных слайсов.
func checkConfig(t *testing.T, got, want config.Config) {
	t.Helper()
	if !reflect.DeepEqual(got, want) {
		t.Errorf("%s\nожидалось %+v\nполучено %+v", t.Name(), want, got)
	}
}

// TestParseToDoesNotModifyConfigOnError проверяет сохранность исходных настроек при ошибках на разных этапах разбора.
func TestParseToDoesNotModifyConfigOnError(t *testing.T) {
	for _, tc := range []struct {
		name, data string
		args       []string
	}{
		{"size", "", []string{"--width", "800", "--height", "0"}},
		{"preset", "", []string{"--preset", "party", "--threads", "0"}},
		{"functions", "", []string{"--functions", "swirl:2", "--width", "0"}},
		{"affine", "", []string{"--affine-params", "1,0,0,0,1,0", "--height", "0"}},
		{"json_then_preset", `{"width":800}`, []string{"--preset", "missing"}},
		{"json_then_palette", `{"preset":"energy"}`, []string{"--palette", "unknown"}},
		{"second_object", `{"width":800} {}`, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, want := customConfig(), customConfig()
			args := tc.args
			if tc.data != "" {
				args = append([]string{"--config", writeSettings(t, tc.data)}, args...)
			}
			if err := ParseTo(args, io.Discard, &got); err == nil {
				t.Error("ожидалась ошибка ParseTo")
			}
			checkConfig(t, got, want)
		})
	}
}

// TestParseToRepeatedCalls проверяет, что после ошибки следующий вызов использует последнее успешное состояние.
func TestParseToRepeatedCalls(t *testing.T) {
	got, want := config.Default(), config.Default()
	for i, step := range []struct {
		args                         []string
		wantErr                      bool
		width, height, seed, threads int
	}{
		{[]string{"--width", "800"}, false, 800, 1080, 5, 1},
		{[]string{"--height", "600"}, false, 800, 600, 5, 1},
		{[]string{"--seed", "42"}, false, 800, 600, 42, 1},
		{[]string{"--width", "0"}, true, 800, 600, 42, 1},
		{[]string{"--threads", "4"}, false, 800, 600, 42, 4},
	} {
		err := ParseTo(step.args, io.Discard, &got)
		if (err != nil) != step.wantErr {
			t.Errorf("шаг %d %q: ошибка %v, ожидалась ошибка: %t", i+1, step.args, err, step.wantErr)
		}
		want.Width, want.Height = step.width, step.height
		want.Seed, want.Threads = step.seed, step.threads
		if !reflect.DeepEqual(got, want) {
			t.Errorf("шаг %d %q\nожидалось %+v\nполучено %+v", i+1, step.args, want, got)
		}
	}
}

// TestParseToWithoutArguments проверяет сохранение пользовательских настроек при пустом списке аргументов и nil.
func TestParseToWithoutArguments(t *testing.T) {
	for _, tc := range []struct {
		name string
		args []string
	}{{"empty", []string{}}, {"nil", nil}} {
		t.Run(tc.name, func(t *testing.T) {
			got, want := customConfig(), customConfig()
			got.Palette, want.Palette = "cold", "cold"
			if err := ParseTo(tc.args, io.Discard, &got); err != nil {
				t.Fatal(err)
			}
			checkConfig(t, got, want)
		})
	}
}

// TestParseToEmptyConfig проверяет, каких параметров достаточно для заполнения нулевой конфигурации.
func TestParseToEmptyConfig(t *testing.T) {
	for _, tc := range []struct {
		name    string
		args    []string
		wantErr bool
	}{
		{"no_args", nil, true},
		{"width_only", []string{"--width", "800"}, true},
		{"focus", []string{"--preset", "focus", "--threads", "1", "--seed", "1", "--output", "cover.png"}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var got, want config.Config
			err := ParseTo(tc.args, io.Discard, &got)
			if (err != nil) != tc.wantErr {
				t.Errorf("ParseTo: %v, ожидалась ошибка: %t", err, tc.wantErr)
			}
			if !tc.wantErr {
				if err := want.ApplyPreset("focus"); err != nil {
					t.Fatal(err)
				}
				want.Threads, want.Seed, want.Output = 1, 1, "cover.png"
				if err := got.Validate(); err != nil {
					t.Errorf("Validate: %v", err)
				}
			}
			checkConfig(t, got, want)
		})
	}
}

// TestParseToPreservesTransformations проверяет независимую замену списков преобразований и их смену при выборе пресета.
func TestParseToPreservesTransformations(t *testing.T) {
	party := config.Default()
	if err := party.ApplyPreset("party"); err != nil {
		t.Fatal(err)
	}
	width, functions, affine := config.Default(), config.Default(), config.Default()
	width.Width = 800
	functions.Functions.FunctionsWeights = []transformation.FunctionsWeights{{Name: "swirl", Weight: 2}}
	affine.AffineParams = *transformation.NewAffine([][6]float64{{1, 0, 3, 0, 1, -2}})
	for _, tc := range []struct {
		name string
		args []string
		want config.Config
	}{
		{"width", []string{"--width", "800"}, width},
		{"functions", []string{"--functions", "swirl:2"}, functions},
		{"affine", []string{"--affine-params", "1,0,3,0,1,-2"}, affine},
		{"party", []string{"--preset", "party"}, party},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := config.Default()
			if err := ParseTo(tc.args, io.Discard, &got); err != nil {
				t.Fatal(err)
			}
			checkConfig(t, got, tc.want)
			if tc.name == "affine" {
				if n := len(got.AffineParams.CoefficientsSet); n != 1 {
					t.Fatalf("наборов %d, ожидался один", n)
				}
				x, y := got.AffineParams.Apply(2, 4, 0)
				checkFloat(t, "X", x, 5)
				checkFloat(t, "Y", y, 2)
			}
		})
	}
}

// TestParsePriority проверяет приоритет флагов над JSON и различие между пропущенным и явно заданным seed.
func TestParsePriority(t *testing.T) {
	path := writeSettings(t, settings)
	for _, tc := range []struct {
		name  string
		extra []string
		seed  int
	}{
		{"explicit_seed", []string{"--seed", "5"}, 5},
		{"omitted_seed", nil, 42},
	} {
		t.Run(tc.name, func(t *testing.T) {
			args := append([]string{"--config", path, "--threads", "4"}, tc.extra...)
			cfg := mustParse(t, args...)
			checkField(t, "Width", cfg.Width, 800)
			checkField(t, "Height", cfg.Height, 1080)
			checkField(t, "Palette", cfg.Palette, "neon")
			checkField(t, "Output", cfg.Output, "file.png")
			checkField(t, "Threads", cfg.Threads, 4)
			checkField(t, "Seed", cfg.Seed, tc.seed)
		})
	}
}

// TestParseFlags проверяет настройки запуска и приоритет явных флагов независимо от их порядка относительно пресета.
func TestParseFlags(t *testing.T) {
	for _, tc := range []struct {
		name                      string
		args                      []string
		width, height, iterations int
		palette, output           string
	}{
		// Без аргументов применяется chill с 10 000 итераций.
		{"defaults", nil, 1920, 1080, 10000, "warm", "result.png"},
		{"size", []string{"--width", "800", "--height", "600", "--iterations", "500"}, 800, 600, 500, "warm", "result.png"},
		{"output", []string{"--output", "cover.png", "--palette", "cold"}, 1920, 1080, 10000, "cold", "cover.png"},
		{"explicit_warm", []string{"--preset", "energy", "--palette", "warm"}, 1080, 1080, 25000, "warm", "result.png"},
		{"width_first", []string{"--width", "640", "--preset", "party"}, 640, 1080, 40000, "pastel", "result.png"},
		{"preset_first", []string{"--preset", "party", "--width", "640"}, 640, 1080, 40000, "pastel", "result.png"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cfg := mustParse(t, tc.args...)
			checkField(t, "Width", cfg.Width, tc.width)
			checkField(t, "Height", cfg.Height, tc.height)
			checkField(t, "Iterations", cfg.Iterations, tc.iterations)
			checkField(t, "Palette", cfg.Palette, tc.palette)
			checkField(t, "Output", cfg.Output, tc.output)
			checkField(t, "Threads", cfg.Threads, 1)
			checkField(t, "Seed", cfg.Seed, 5)
			if len(cfg.Functions.FunctionsWeights) == 0 {
				t.Error("пустой список функций")
			}
			if len(cfg.AffineParams.CoefficientsSet) == 0 {
				t.Error("пустой список аффинных преобразований")
			}
		})
	}
}

// TestParseLayers проверяет, какие поля JSON сохраняются после применения пресета и отдельных флагов CLI.
func TestParseLayers(t *testing.T) {
	path := writeSettings(t, settings)
	for _, tc := range []struct {
		name            string
		extra           []string
		width           int
		palette, output string
	}{
		{"preset", []string{"--preset", "party"}, 1920, "pastel", "file.png"},
		{"preset_and_width", []string{"--preset", "party", "--width", "640"}, 640, "pastel", "file.png"},
		{"palette_and_output", []string{"--palette", "mono", "--output", "cli.png"}, 800, "mono", "cli.png"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			args := append([]string{"--config", path}, tc.extra...)
			cfg := mustParse(t, args...)
			checkField(t, "Width", cfg.Width, tc.width)
			checkField(t, "Palette", cfg.Palette, tc.palette)
			checkField(t, "Threads", cfg.Threads, 2)
			checkField(t, "Seed", cfg.Seed, 42)
			checkField(t, "Output", cfg.Output, tc.output)
		})
	}
}

// checkFloat проверяет конечность числа и сравнивает его с ожидаемым значением с абсолютной точностью 1e-9.
func checkFloat(t *testing.T, name string, got, want float64) {
	t.Helper()
	if math.IsNaN(got) || math.IsInf(got, 0) || math.Abs(got-want) > 1e-9 {
		t.Errorf("%s: получено %g, ожидалось %g", name, got, want)
	}
}

// TestParseTransformations проверяет разбор списков из CLI и полную замену соответствующих списков из JSON.
func TestParseTransformations(t *testing.T) {
	functions := writeSettings(t, `{"functions":["swirl:4","disc:1"]}`)
	for _, tc := range []struct {
		name string
		args []string
		want []transformation.FunctionsWeights
	}{
		{"functions_cli", []string{"--functions", "swirl:4,disc:0.5"}, []transformation.FunctionsWeights{{Name: "swirl", Weight: 4}, {Name: "disc", Weight: 0.5}}},
		{"replace_functions", []string{"--config", functions, "--functions", "eyefish:2"}, []transformation.FunctionsWeights{{Name: "eyefish", Weight: 2}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := mustParse(t, tc.args...).Functions.FunctionsWeights
			if len(got) != len(tc.want) {
				t.Fatalf("функций %d, ожидалось %d", len(got), len(tc.want))
			}
			for i, want := range tc.want {
				checkField(t, "Name", got[i].Name, want.Name)
				checkFloat(t, want.Name, got[i].Weight, want.Weight)
			}
		})
	}

	affine := writeSettings(t, `{"affine_params":[[1,0,0,0,1,0],[1,0,3,0,1,-2]]}`)
	for _, tc := range []struct {
		name string
		args []string
		x, y float64
		want [][2]float64
	}{
		{"affine_cli", []string{"--affine-params", "1,0,0,0,1,0;1,0,3,0,1,-2"}, 2, 4, [][2]float64{{2, 4}, {5, 2}}},
		{"replace_affine", []string{"--config", affine, "--affine-params", "1,0,7,0,1,8"}, 0, 0, [][2]float64{{7, 8}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := mustParse(t, tc.args...).AffineParams
			if n := len(got.CoefficientsSet); n != len(tc.want) {
				t.Fatalf("наборов %d, ожидалось %d", n, len(tc.want))
			}
			for i, want := range tc.want {
				x, y := got.Apply(tc.x, tc.y, i)
				checkFloat(t, "X", x, want[0])
				checkFloat(t, "Y", y, want[1])
			}
		})
	}
}

// TestParseErrors проверяет отказ при неверных аргументах и ошибках файла, а также вывод справки.
func TestParseErrors(t *testing.T) {
	for _, args := range [][]string{
		{"--unknown"},
		{"--width"},
		{"--height", "abc"},
		{"--seed", "-1"},
		{"--seed", "0"},
		{"--width", "-1"},
		{"--height", "-1"},
		{"--iterations", "-1"},
		{"--threads", "-1"},
		{"--width", "0"},
		{"--height", "0"},
		{"--iterations", "0"},
		{"--threads", "0"},
		{"--output", "cover.jpg"},
		{"--output="},
		{"--preset", "missing"},
		{"--preset="},
		{"--config="},
		{"--palette", "missing"},
		{"--functions", "missing:1"},
		{"--functions", "swirl"},
		{"--functions", "swirl:abc"},
		{"--functions", "swirl:0"},
		{"--functions", "swirl:-1"},
		{"--functions", "swirl:NaN"},
		{"--functions", "swirl:+Inf"},
		{"--affine-params", "1,2,3,4,5"},
		{"--affine-params", "1,2,3,4,5,6,7"},
		{"--affine-params", "1,0,NaN,0,1,0"},
		{"--affine-params", "1,0,0,0,1,abc"},
	} {
		t.Run(strings.Join(args, " "), func(t *testing.T) {
			var diagnostics bytes.Buffer
			_, err := parseArgs(t, args, &diagnostics)
			if err == nil {
				t.Errorf("ожидалась ошибка для %q, диагностика: %s", args, diagnostics.String())
			}
			if args[0] == "--unknown" && !strings.Contains(diagnostics.String(), "unknown") {
				t.Errorf("нет имени флага в диагностике: %s", diagnostics.String())
			}
		})
	}
	t.Run("config_error", func(t *testing.T) {
		path := writeSettings(t, `{"widht":800}`)
		var diagnostics bytes.Buffer
		if _, err := parseArgs(t, []string{"--config", path, "--width", "640"}, &diagnostics); err == nil {
			t.Error("ParseTo пропустил ошибку в файле конфигурации")
		}
	})
	t.Run("help", func(t *testing.T) {
		var diagnostics bytes.Buffer
		_, err := parseArgs(t, []string{"--help"}, &diagnostics)
		if !errors.Is(err, flag.ErrHelp) {
			t.Errorf("получено %v, ожидалось flag.ErrHelp", err)
		}
		if !strings.Contains(diagnostics.String(), "width") {
			t.Errorf("нет width в справке: %s", diagnostics.String())
		}
	})
}
