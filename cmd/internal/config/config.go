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

// Presets связывает имена пресетов с функциями, которые применяют их настройки к конфигурации.
var Presets = map[string]func(*Config){
	"chill":  (*Config).chillPreset,
	"energy": (*Config).energyPreset,
	"focus":  (*Config).focusPreset,
	"party":  (*Config).partyPreset,
}

// Config содержит параметры генерации изображения и путь к выходному PNG-файлу.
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

// ApplyPreset заменяет размеры, число итераций, палитру и оба списка преобразований.
// Seed, число потоков и путь к файлу сохраняются. Неизвестный пресет возвращает ошибку.
func (c *Config) ApplyPreset(name string) error {
	preset, ok := Presets[name]
	if !ok {
		return fmt.Errorf("unknown preset: %s", name)
	}
	preset(c)
	return nil
}

// chillPreset сочетает eyefish и handkerchief с двумя аффинными преобразованиями и палитрой warm.
func (c *Config) chillPreset() {
	c.Width = 1920
	c.Height = 1080
	c.Iterations = 10_000
	c.Palette = "warm"
	functions, _ := transformation.NewNonLinear([]string{"eyefish:4", "handkerchief:1"})
	c.Functions = *functions
	c.AffineParams = *transformation.NewAffine([][6]float64{
		{0.55, -0.10, -0.7, 0.10, 0.55, 0},
		{0.55, 0.10, 0.7, -0.10, 0.55, 0},
	})
}

// energyPreset задаёт квадратный кадр с палитрой neon и функциями swirl и disc.
func (c *Config) energyPreset() {
	c.Width = 1080
	c.Height = 1080
	c.Iterations = 25_000
	c.Palette = "neon"
	functions, _ := transformation.NewNonLinear([]string{"swirl:4", "disc:1"})
	c.Functions = *functions
	c.AffineParams = *transformation.NewAffine([][6]float64{
		{0.45, -0.35, -0.6, 0.35, 0.45, 0.3},
		{0.45, 0.35, 0.6, -0.35, 0.45, -0.3},
		{0, -0.55, 0, 0.55, 0, 0.5},
	})
}

// focusPreset задаёт три аффинных преобразования и одну функцию eyefish с палитрой mono.
func (c *Config) focusPreset() {
	c.Width = 1080
	c.Height = 1080
	c.Iterations = 15_000
	c.Palette = "mono"
	functions, _ := transformation.NewNonLinear([]string{"eyefish:1"})
	c.Functions = *functions
	c.AffineParams = *transformation.NewAffine([][6]float64{
		{0.45, 0, -0.6, 0, 0.45, -0.4},
		{0.45, 0, 0.6, 0, 0.45, -0.4},
		{0.45, 0, 0, 0, 0.45, 0.6},
	})
}

// partyPreset сочетает четыре аффинных преобразования с тремя нелинейными функциями и палитрой pastel.
func (c *Config) partyPreset() {
	c.Width = 1920
	c.Height = 1080
	c.Iterations = 40_000
	c.Palette = "pastel"
	functions, _ := transformation.NewNonLinear([]string{"swirl:2", "handkerchief:2", "disc:1"})
	c.Functions = *functions
	c.AffineParams = *transformation.NewAffine([][6]float64{
		{0.45, -0.2, -0.7, 0.2, 0.45, 0.4},
		{0.45, 0.2, 0.7, -0.2, 0.45, 0.4},
		{0.4, -0.3, 0.5, 0.3, 0.4, -0.5},
		{0.4, 0.3, -0.5, -0.3, 0.4, -0.5},
	})
}
