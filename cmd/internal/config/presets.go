package config

import (
	"fmt"
	"moodcover/cmd/internal/transformation"
)

// Presets связывает имена пресетов с функциями настройки конфигурации.
var Presets = map[string]func(*Config){
	"chill":  (*Config).chillPreset,
	"energy": (*Config).energyPreset,
	"focus":  (*Config).focusPreset,
	"party":  (*Config).partyPreset,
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
