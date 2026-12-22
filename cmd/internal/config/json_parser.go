package config

import (
	"encoding/json"
	"fmt"
	"io"
	"moodcover/cmd/internal/transformation"
	"os"
)

// JSONConfig описывает настройки из JSON-файла. Указатели на числа и строки
// позволяют отличить пропущенное поле от явно заданного нуля или пустой строки.
type JSONConfig struct {
	Preset     *string  `json:"preset"`
	Width      *int     `json:"width"`
	Height     *int     `json:"height"`
	Iterations *int     `json:"iterations"`
	Threads    *int     `json:"threads"`
	Seed       *int     `json:"seed"`
	Output     *string  `json:"output"`
	Palette    *string  `json:"palette"`
	Functions  []string `json:"functions"`
	// Указатели позволяют отличить null от числового нуля в каждой позиции набора.
	AffineParams [][]*float64 `json:"affine_params"`
}

// LoadJSON читает один объект конфигурации и применяет его пресет до остальных полей.
// Переданные списки преобразований заменяют прежние целиком. При ошибке часть полей уже может измениться.
// Итоговую конфигурацию нужно проверить методом Validate после применения всех настроек.
func (c *Config) LoadJSON(filename string, diagnostic io.Writer) error {
	// #nosec G304 -- Путь к конфигу задаётся пользователем локального CLI-приложения.
	file, err := os.Open(filename)
	if err != nil {
		return err
	}
	defer func() {
		closeErr := file.Close()
		if closeErr != nil {
			_, _ = fmt.Fprintf(diagnostic, "Error closing file %s: %s", filename, closeErr)
		}
	}()

	fileStat, err := file.Stat()
	if err != nil {
		return err
	}
	if !fileStat.Mode().IsRegular() {
		return fmt.Errorf("config path does not point to a regular file: %s", filename)
	}

	var cfg JSONConfig
	decoder := json.NewDecoder(file)
	decoder.DisallowUnknownFields()
	err = decoder.Decode(&cfg)
	if err != nil {
		return err
	}

	if cfg.Preset != nil {
		err = c.ApplyPreset(*cfg.Preset)
		if err != nil {
			_, _ = fmt.Fprintf(diagnostic, "Error applying preset JSON: %s", err)
			return err
		}
	}

	if cfg.Width != nil {
		c.Width = *cfg.Width
	}
	if cfg.Height != nil {
		c.Height = *cfg.Height
	}
	if cfg.Iterations != nil {
		c.Iterations = *cfg.Iterations
	}
	if cfg.Threads != nil {
		c.Threads = *cfg.Threads
	}
	if cfg.Seed != nil {
		c.Seed = *cfg.Seed
	}
	if cfg.Output != nil {
		c.Output = *cfg.Output
	}
	if cfg.Palette != nil {
		c.Palette = *cfg.Palette
	}
	if cfg.Functions != nil {
		functions, err := transformation.NewNonLinear(cfg.Functions)
		if err != nil {
			return err
		}
		c.Functions = *functions
	}
	if cfg.AffineParams != nil {
		coefs := make([][6]float64, len(cfg.AffineParams))
		for i, coefficients := range cfg.AffineParams {
			if len(coefficients) != 6 ||
				coefficients[0] == nil ||
				coefficients[1] == nil ||
				coefficients[2] == nil ||
				coefficients[3] == nil ||
				coefficients[4] == nil ||
				coefficients[5] == nil {
				return fmt.Errorf("invalid affine params: %v", coefficients)
			}
			coefs[i] = [6]float64{*coefficients[0], *coefficients[1], *coefficients[2], *coefficients[3], *coefficients[4], *coefficients[5]}
		}
		affine := transformation.NewAffine(coefs)
		c.AffineParams = *affine
	}

	// После первого объекта допускаются только пробельные символы до конца файла.
	if secondObjectErr := decoder.Decode(&cfg); secondObjectErr == io.EOF {
		return nil
	}
	return fmt.Errorf("unexpected extra JSON value after configuration object:%s", filename)
}
