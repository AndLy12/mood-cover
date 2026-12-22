// Package cli разбирает аргументы командной строки и применяет их поверх настроек из JSON.
// Переданная конфигурация обновляется только после успешной проверки итоговых параметров.
package cli

import (
	"flag"
	"fmt"
	"io"
	"math"
	"moodcover/cmd/internal/config"
	"moodcover/cmd/internal/transformation"
	"os"
	"strconv"
	"strings"
)

// ParseTo применяет к cfg настройки из JSON, затем пресет CLI и явно переданные флаги.
// Порядок флагов не влияет на их приоритет. При ошибке исходная конфигурация сохраняется.
// Вызывающий код передаёт ненулевой указатель и задаёт исходные значения, обычно через config.Default.
func ParseTo(args []string, diagnostics io.Writer, cfg *config.Config) error {
	// Копии структуры достаточно, пока списки заменяются целиком и их элементы не меняются.
	tmpConfig := *cfg
	var width, height, iterations, seed int
	var output, JSONConfig, preset, palette string
	var threads int
	var functions *transformation.NonLinear
	var affineParams transformation.Affine

	fs := flag.NewFlagSet("", flag.ContinueOnError)
	fs.SetOutput(diagnostics)

	fs.IntVar(&width, "width", 0, "width of pixels")
	fs.IntVar(&height, "height", 0, "height of pixels")
	fs.IntVar(&iterations, "iterations", 0, "number of iterations")
	fs.IntVar(&seed, "seed", 0, "random seed")
	fs.IntVar(&threads, "threads", 0, "number of threads")
	fs.StringVar(&preset, "preset", "", "preset name")
	fs.StringVar(&palette, "palette", "", "palette name")
	fs.StringVar(&output, "output", "", "output file name")
	fs.StringVar(&JSONConfig, "config", "", "json config file")

	fs.Func("functions", "Nonlinear functions and their weights. For example swirl:1,eyefish:0.5",
		func(s string) error {
			var err error
			fields := strings.Split(s, ",")
			functions, err = transformation.NewNonLinear(fields)
			if err != nil {
				return err
			}
			return nil
		})
	fs.Func("affine-params", "Affine parameters a,b,c,d,e,f. For example 1,0,0.3,0,1,0.6;0,0.3,0,1,0.6,2", func(s string) error {
		fields := make([][6]float64, 0)
		for parametersStr := range strings.SplitSeq(s, ";") {
			p := strings.Split(strings.TrimSpace(parametersStr), ",")
			if len(p) != 6 {
				return fmt.Errorf("the number of affine parameters must be equal to 6: %s", parametersStr)
			}
			var parametersSixFloat [6]float64
			var err error
			for j, field := range p {
				parametersSixFloat[j], err = strconv.ParseFloat(strings.TrimSpace(field), 64)
				if err != nil || math.IsNaN(parametersSixFloat[j]) || math.IsInf(parametersSixFloat[j], 0) {
					return fmt.Errorf("the affine parameters must be a number: %s", field)
				}
			}
			fields = append(fields, parametersSixFloat)
		}
		affineParams = *transformation.NewAffine(fields)
		return nil
	})
	err := fs.Parse(args)
	if err != nil {
		_, errPrint := fmt.Fprintln(diagnostics, err.Error())
		if errPrint != nil {
			return errPrint
		}
		return err
	}

	// Visit отличает явно переданный --seed 0 от отсутствующего флага.
	visited := make(map[string]bool)
	fs.Visit(func(f *flag.Flag) {
		visited[f.Name] = true
	})

	if visited["config"] && JSONConfig != "" {
		LoadJSONConfigErr := tmpConfig.LoadJSON(JSONConfig, os.Stderr)
		if LoadJSONConfigErr != nil {
			return LoadJSONConfigErr
		}
	} else if visited["config"] {
		return fmt.Errorf("json config file not specified")
	}

	if visited["preset"] && preset != "" {
		presetErr := tmpConfig.ApplyPreset(preset)
		if presetErr != nil {
			return presetErr
		}
	} else if visited["preset"] {
		return fmt.Errorf("preset must be specified")
	}

	if visited["width"] {
		tmpConfig.Width = width
	}
	if visited["height"] {
		tmpConfig.Height = height
	}
	if visited["iterations"] {
		tmpConfig.Iterations = iterations
	}
	if visited["seed"] {
		tmpConfig.Seed = seed
	}
	if visited["threads"] {
		tmpConfig.Threads = threads
	}
	if visited["output"] {
		tmpConfig.Output = output
	}
	if visited["palette"] {
		tmpConfig.Palette = palette
	}
	if visited["functions"] {
		tmpConfig.Functions = *functions
	}
	if visited["affine-params"] {
		tmpConfig.AffineParams = affineParams
	}

	err = tmpConfig.Validate()
	if err != nil {
		return err
	}
	*cfg = tmpConfig
	return nil
}
