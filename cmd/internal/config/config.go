// Package config задаёт параметры генерации изображения, их начальные значения и пресеты.
// Пакет загружает настройки из JSON и проверяет итоговую конфигурацию перед рендером.
package config

import (
	"fmt"
	"math"
	"moodcover/cmd/internal/palette"
	"moodcover/cmd/internal/transformation"
	"path/filepath"
)

// Config хранит итоговые параметры рендера и путь к PNG.
type Config struct {
	Width        int
	Height       int
	Iterations   int
	Threads      int
	Seed         int
	Output       string
	Palette      string
	Functions    transformation.NonLinear
	AffineParams transformation.Affine
}

// Default возвращает базовую конфигурацию с уже применённым пресетом chill.
func Default() Config {
	defaultConfig := Config{
		Width:        1920,
		Height:       1080,
		Iterations:   2500,
		Threads:      1,
		Seed:         5,
		Output:       "result.png",
		Palette:      "warm",
		Functions:    transformation.NonLinear{},
		AffineParams: transformation.Affine{},
	}
	_ = defaultConfig.ApplyPreset("chill")
	return defaultConfig
}

// Validate проверяет итоговые параметры запуска, размер буфера RGBA и наличие обоих видов преобразований.
// Имена функций и веса проверяются при разборе списка функций.
func (c *Config) Validate() error {
	if c.Width <= 0 || c.Height <= 0 {
		return fmt.Errorf("width and height must be greater then 0: %d, %d", c.Width, c.Height)
	}
	if c.Iterations <= 0 {
		return fmt.Errorf("iterations must be greater then 0: %d", c.Iterations)
	}
	if c.Threads <= 0 {
		return fmt.Errorf("threads must be greater then 0: %d", c.Threads)
	}
	if c.Seed <= 0 {
		return fmt.Errorf("seed must be greater then 0: %d", c.Seed)
	}
	if filepath.Ext(c.Output) != ".png" {
		return fmt.Errorf("output must be png: %s", c.Output)
	}
	if _, ok := palette.Palettes[c.Palette]; !ok {
		return fmt.Errorf("unknown palette: %s", c.Palette)
	}
	if c.Width >= math.MaxInt/c.Height/4 {
		return fmt.Errorf("width and height are too big: %d", c.Width)
	}
	if len(c.Functions.FunctionsWeights) == 0 {
		return fmt.Errorf("functions weight must not be empty")
	}
	if len(c.AffineParams.CoefficientsSet) == 0 {
		return fmt.Errorf("affine parameters must not be empty")
	}
	return nil
}
