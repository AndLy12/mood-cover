package benchmark

import (
	"errors"
	"fmt"
	"image"
	"image/png"
	"moodcover/cmd/internal/config"
	"moodcover/cmd/internal/render"
	"os"
	"path/filepath"
	"time"
)

// Result сохраняет замер даже при ошибке записи изображения.
type Result struct {
	Threads   int
	Duration  time.Duration
	Speedup   float64
	ImagePath string
	Err       error
}

type renderer func(config.Config) (*image.RGBA, error)

// Run выполняет серию последовательно и записывает отчёт, включая ошибки отдельных запусков.
func Run(cfg Config, timer Timer) error {
	return run(cfg, timer, render.Render)
}

// run выполняет базовый запуск один раз, независимо от его позиции в списке.
func run(cfg Config, timer Timer, draw renderer) error {
	if err := cfg.validate(); err != nil {
		return err
	}
	dir := filepath.Dir(cfg.Output)
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return fmt.Errorf("create report directory: %w", err)
	}
	results := make(map[int]Result, len(cfg.Threads))
	var failures []error
	for _, n := range append([]int{1}, cfg.Threads...) {
		if _, done := results[n]; done {
			continue
		}
		settings := cfg.RenderConfig
		settings.Threads = n
		settings.Output = filepath.Join(dir, fmt.Sprintf("result_%d.png", n))
		r := measure(settings, timer, draw)
		if r.Err != nil {
			failures = append(failures, fmt.Errorf("%d worker(s): %w", n, r.Err))
		}
		if n == 1 && r.Duration > 0 {
			r.Speedup = 1
		}
		if n != 1 && r.Duration > 0 {
			r.Speedup = float64(results[1].Duration) / float64(r.Duration)
		}
		results[n] = r
		if n == 1 && r.Duration == 0 {
			break
		}
	}
	if err := writeReport(cfg, results); err != nil {
		failures = append(failures, err)
	}
	return errors.Join(failures...)
}

// measure исключает кодирование и запись PNG из времени рендера.
func measure(cfg config.Config, timer Timer, draw renderer) Result {
	r := Result{Threads: cfg.Threads}
	start := timer.Now()
	img, err := draw(cfg)
	elapsed := timer.Since(start)
	if err != nil {
		r.Err = fmt.Errorf("render: %w", err)
		return r
	}
	if elapsed <= 0 {
		r.Err = errors.New("non-positive render time")
	} else {
		r.Duration = elapsed
	}
	if err = savePNG(cfg.Output, img); err != nil {
		r.Err = errors.Join(r.Err, fmt.Errorf("save PNG: %w", err))
	} else {
		r.ImagePath = cfg.Output
	}
	return r
}

// savePNG сообщает об успехе только после закрытия файла.
func savePNG(path string, img image.Image) error {
	// #nosec G304 -- Имя PNG формируется в выбранном пользователем каталоге отчёта.
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	encodeErr := png.Encode(f, img)
	return errors.Join(encodeErr, f.Close())
}
