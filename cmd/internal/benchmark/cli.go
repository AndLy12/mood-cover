// Package benchmark сравнивает время рендера одной конфигурации при разном числе воркеров.
package benchmark

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"moodcover/cmd/internal/config"
	"path/filepath"
	"strconv"
	"strings"
)

// Config разделяет параметры изображения и настройки серии замеров.
type Config struct {
	RenderConfig config.Config
	Threads      []int
	Output       string
}

// Parse читает настройки изображения один раз до начала измерений.
func Parse(args []string, diagnostics io.Writer) (Config, error) {
	fs := flag.NewFlagSet("benchmark", flag.ContinueOnError)
	fs.SetOutput(diagnostics)
	var path string
	fs.Func("config", "JSON с параметрами изображения", func(value string) error {
		if value == "" {
			return errors.New("empty --config path")
		}
		path = value
		return nil
	})
	threads := fs.String("threads", "1,2,4,8", "число воркеров через запятую")
	output := fs.String("output", "benchmark.md", "путь к отчёту Markdown")
	if err := fs.Parse(args); err != nil {
		return Config{}, err
	}
	if fs.NArg() != 0 {
		return Config{}, fmt.Errorf("unexpected argument %q", fs.Arg(0))
	}
	cfg := Config{RenderConfig: config.Default(), Output: *output}
	for item := range strings.SplitSeq(*threads, ",") {
		n, err := strconv.Atoi(strings.TrimSpace(item))
		if err != nil || n <= 0 {
			return Config{}, fmt.Errorf("invalid worker count %q: expected a positive integer", item)
		}
		cfg.Threads = append(cfg.Threads, n)
	}
	if path != "" {
		if err := cfg.RenderConfig.LoadJSON(path, diagnostics); err != nil {
			return Config{}, fmt.Errorf("load %s: %w", path, err)
		}
	}
	return cfg, cfg.validate()
}

// Execute обрабатывает подкоманду benchmark и сообщает, куда записан отчёт.
func Execute(args []string, diagnostics io.Writer) error {
	cfg, err := Parse(args, diagnostics)
	if errors.Is(err, flag.ErrHelp) {
		return nil
	}
	if err != nil {
		return err
	}
	if err = Run(cfg, Clock{}); err != nil {
		return err
	}
	_, err = fmt.Fprintf(diagnostics, "Отчёт сохранён в %s\n", cfg.Output)
	return err
}

// validate исключает повторные запуски с одинаковым именем PNG.
func (cfg Config) validate() error {
	if filepath.Ext(cfg.Output) != ".md" {
		return errors.New("benchmark output must end in .md")
	}
	if len(cfg.Threads) == 0 {
		return errors.New("missing worker counts")
	}
	seen := make(map[int]bool)
	for _, n := range cfg.Threads {
		if n <= 0 || seen[n] {
			return fmt.Errorf("worker counts must be positive and unique: %d", n)
		}
		seen[n] = true
	}
	return cfg.RenderConfig.Validate()
}
