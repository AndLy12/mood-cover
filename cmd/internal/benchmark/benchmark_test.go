package benchmark

import (
	"bytes"
	"errors"
	"image"
	"image/png"
	"io"
	"moodcover/cmd/internal/config"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

// fakeTimer выдаёт по одному заранее известному интервалу на каждый рендер.
type fakeTimer struct{ times []time.Duration }

func (f *fakeTimer) Now() time.Time { return time.Unix(1, 0) }

func (f *fakeTimer) Since(start time.Time) time.Duration {
	d := f.times[0]
	f.times = f.times[1:]
	return f.Now().Add(d).Sub(start)
}

func settings(t *testing.T, threads ...int) Config {
	t.Helper()
	c := config.Default()
	c.Width, c.Height, c.Iterations = 32, 24, 100
	return Config{RenderConfig: c, Threads: threads, Output: filepath.Join(t.TempDir(), "bench.md")}
}

func readReport(t *testing.T, c Config) string {
	t.Helper()
	data, err := os.ReadFile(c.Output)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

// TestParse проверяет список по умолчанию, порядок элементов и ошибки ввода.
func TestParse(t *testing.T) {
	c, err := Parse(nil, io.Discard)
	if err != nil || c.Output != "benchmark.md" || !slices.Equal(c.Threads, []int{1, 2, 4, 8}) {
		t.Fatalf("defaults: %+v, %v", c, err)
	}
	for _, arg := range []string{"--threads=", "--threads=2,2", "--threads=0", "--threads=-1", "--threads=1,,4", "--threads=abc", "--output=a.png", "--config=", "--unknown", "other"} {
		if _, parseErr := Parse([]string{arg}, io.Discard); parseErr == nil {
			t.Errorf("accepted %q", arg)
		}
	}
}

// TestRun проверяет ускорение на дробных миллисекундах и содержимое каждого PNG.
func TestRun(t *testing.T) {
	c := settings(t, 1, 2, 4, 8)
	clock := &fakeTimer{[]time.Duration{850 * time.Microsecond, 425 * time.Microsecond, 300 * time.Microsecond, 1700 * time.Microsecond}}
	if err := Run(c, clock); err != nil {
		t.Fatal(err)
	}
	report := readReport(t, c)
	for _, row := range []string{"1 | 1 | 0.850000 | 1.00 | result_1.png", "2 | 2 | 0.425000 | 2.00 | result_2.png", "4 | 4 | 0.300000 | 2.83 | result_4.png", "8 | 8 | 1.700000 | 0.50 | result_8.png"} {
		if !strings.Contains(report, row) {
			t.Fatalf("missing %s in %s", row, report)
		}
	}
	for _, name := range []string{"result_1.png", "result_2.png", "result_4.png", "result_8.png"} {
		// #nosec G304 -- Фиксированные имена PNG внутри временного каталога теста.
		data, err := os.ReadFile(filepath.Join(filepath.Dir(c.Output), name))
		if err != nil {
			t.Fatal(err)
		}
		img, err := png.Decode(bytes.NewReader(data))
		if err != nil || img.Bounds() != image.Rect(0, 0, 32, 24) {
			t.Fatalf("invalid %s: %v", name, err)
		}
	}
}

// TestOrder проверяет отдельный базовый запуск и сохранение порядка строк отчёта.
func TestOrder(t *testing.T) {
	for _, list := range [][]int{{4, 2}, {4, 1, 2}} {
		c := settings(t, list...)
		clock := &fakeTimer{[]time.Duration{time.Second, time.Second / 4, time.Second / 2}}
		var calls []int
		err := run(c, clock, func(cfg config.Config) (*image.RGBA, error) {
			calls = append(calls, cfg.Threads)
			return image.NewRGBA(image.Rect(0, 0, 1, 1)), nil
		})
		if err != nil || !slices.Equal(calls, []int{1, 4, 2}) {
			t.Fatalf("runs %v, error %v", calls, err)
		}
		report := readReport(t, c)
		if strings.Contains(report, "| 1 | 1 |") != slices.Contains(list, 1) || strings.Index(report, "| 4 | 4 |") >= strings.Index(report, "| 2 | 2 |") || !strings.Contains(report, "4.00 | result_4.png") {
			t.Fatal(report)
		}
	}
}

// TestRenderFailure отличает остановку серии от ошибки одного режима.
func TestRenderFailure(t *testing.T) {
	for _, failed := range []int{1, 2} {
		c := settings(t, 2, 4)
		clock := &fakeTimer{[]time.Duration{time.Second, time.Second, time.Second}}
		failure := errors.New("bad | render")
		err := run(c, clock, func(cfg config.Config) (*image.RGBA, error) {
			if cfg.Threads == failed {
				return nil, failure
			}
			return image.NewRGBA(image.Rect(0, 0, 1, 1)), nil
		})
		report := readReport(t, c)
		if !errors.Is(err, failure) || !strings.Contains(report, "bad \\| render") || strings.Contains(report, "result_4.png") != (failed == 2) {
			t.Fatalf("%v: %s", err, report)
		}
	}
}

// TestSaveFailure сохраняет базовый замер при ошибке записи PNG.
func TestSaveFailure(t *testing.T) {
	c := settings(t, 2)
	if err := os.Mkdir(filepath.Join(filepath.Dir(c.Output), "result_1.png"), 0o700); err != nil {
		t.Fatal(err)
	}
	clock := &fakeTimer{[]time.Duration{time.Second, time.Second / 2}}
	err := Run(c, clock)
	report := readReport(t, c)
	if err == nil || !strings.Contains(report, "save PNG") || !strings.Contains(report, "2.00 | result_2.png") {
		t.Fatalf("%v: %s", err, report)
	}
}

// TestExecute проверяет загрузку JSON и ограничение числа активных воркеров.
func TestExecute(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "settings.json")
	if err := os.WriteFile(path, []byte(`{"iterations":3,"width":32,"height":24,"seed":42}`), 0o600); err != nil {
		t.Fatal(err)
	}
	reportPath := filepath.Join(dir, "results", "bench.md")
	if err := Execute([]string{"--config", path, "--threads", "8, 1", "--output", reportPath}, io.Discard); err != nil {
		t.Fatal(err)
	}
	report := readReport(t, Config{Output: reportPath})
	if !strings.Contains(report, "Seed 42") || !strings.Contains(report, "| 8 | 3 |") {
		t.Fatal(report)
	}
}
