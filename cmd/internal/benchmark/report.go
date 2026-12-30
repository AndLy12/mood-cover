package benchmark

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// milliseconds сохраняет доли миллисекунды для коротких запусков.
func milliseconds(d time.Duration) string {
	if d <= 0 {
		return "—"
	}
	return fmt.Sprintf("%.6f", float64(d)/float64(time.Millisecond))
}

// cell не даёт сообщениям об ошибках разорвать строку Markdown.
func cell(s string) string {
	return strings.NewReplacer("|", "\\|", "\r", " ", "\n", " ").Replace(s)
}

// writeReport выводит строки в порядке --threads. Пути к PNG указаны относительно отчёта.
func writeReport(cfg Config, results map[int]Result) error {
	var b strings.Builder
	c := cfg.RenderConfig
	base := results[1]
	fmt.Fprintf(&b, "# Mood Cover — benchmark\n\n- Размер %d × %d\n- Итерации %d\n- Seed %d\n- Палитра %s\n- Автокадрирование по точкам в диапазоне от −5 до 5 по обеим осям\n", c.Width, c.Height, c.Iterations, c.Seed, c.Palette)
	var functions []string
	for _, f := range c.Functions.FunctionsWeights {
		functions = append(functions, fmt.Sprintf("%s:%g", f.Name, f.Weight))
	}
	fmt.Fprintf(&b, "- Функции %s\n- Аффинные коэффициенты (a, b, c, d, e, f)\n", strings.Join(functions, ", "))
	for _, set := range c.AffineParams.CoefficientsSet {
		fmt.Fprintf(&b, "  - %v\n", set)
	}
	fmt.Fprintf(&b, "\nБазовое время с одним воркером — %s мс.\n", milliseconds(base.Duration))
	if base.Err != nil {
		fmt.Fprintf(&b, "\nОшибка базового запуска — %s\n", cell(base.Err.Error()))
	}
	b.WriteString("\n| Threads | Active | Time (ms) | Speedup | Output | Error |\n|---:|---:|---:|---:|---|---|\n")
	for _, n := range cfg.Threads {
		r, ok := results[n]
		if !ok {
			continue
		}
		speed, path, message := "—", "—", "—"
		if r.Speedup > 0 {
			speed = fmt.Sprintf("%.2f", r.Speedup)
		}
		if r.ImagePath != "" {
			path = filepath.Base(r.ImagePath)
		}
		if r.Err != nil {
			message = cell(r.Err.Error())
		}
		fmt.Fprintf(&b, "| %d | %d | %s | %s | %s | %s |\n", n, min(n, c.Iterations), milliseconds(r.Duration), speed, path, message)
	}
	if base.Duration == 0 {
		b.WriteString("\nСерия остановлена. Базовое время недоступно.\n")
	}
	// #nosec G304 -- Путь локального Markdown-отчёта выбран флагом --output.
	if err := os.WriteFile(cfg.Output, []byte(b.String()), 0o600); err != nil {
		return fmt.Errorf("write report %s: %w", cfg.Output, err)
	}
	return nil
}
