// Command mood-cover создаёт фрактальное изображение и сохраняет его в формате PNG.
// Параметры генерации можно задать пресетом, файлом JSON и флагами командной строки.
package main

import (
	"image/png"
	"log"
	"math/rand/v2"
	"moodcover/cmd/internal/cli"
	"moodcover/cmd/internal/config"
	"moodcover/cmd/internal/render"
	"os"
	"time"
)

// main собирает конфигурацию, запускает рендер с заданным seed и сохраняет PNG.
func main() {
	start := time.Now()

	args := os.Args[1:]

	resultConfig := config.Default()
	err := cli.ParseTo(args, os.Stderr, &resultConfig)
	if err != nil {
		log.Fatal(err)
	}

	log.Printf("Начинаю генерацию %d×%d, итераций: %d", resultConfig.Width, resultConfig.Height, resultConfig.Iterations)

	Weights := make([]float64, len(resultConfig.Functions.FunctionsWeights))
	for i, w := range resultConfig.Functions.FunctionsWeights {
		Weights[i] = w.Weight
	}
	// #nosec G115 -- Положительность seed гарантирована методом Config.Validate.
	Rand := rand.New(rand.NewPCG(uint64(resultConfig.Seed), 1))
	img, err := render.Render(resultConfig, Rand)
	if err != nil {
		log.Fatal(err)
	}

	log.Print("Рендер завершён, записываю PNG")
	file, err := os.Create(resultConfig.Output)
	if err != nil {
		log.Fatal(err)
	}

	err = png.Encode(file, img)
	closeErr := file.Close()
	if err != nil {
		log.Fatal(err)
	}
	if closeErr != nil {
		log.Fatal(closeErr)
	}
	log.Printf("PNG сохранён в %s. Общее время работы: %s", resultConfig.Output, time.Since(start))
}

//resultConfig := config.Config{
//	Width:      1000,
//	Height:     1000,
//	Iterations: 30_000_000,
//	Output:     "test.png",
//	Threads:    1,
//	Seed:       1,
//	Functions: transformation.NonLinear{FunctionsWeights: []transformation.FunctionsWeights{
//		{"swirl", 1},
//	},
//	},
//	AffineParams: *transformation.NewAffine([][6]float64{
//		{0.50, -0.20, -1.20, 0.20, 0.50, 0.90},  // влево и вверх
//		{0.45, 0.25, 1.20, -0.25, 0.45, 0.90},   // вправо и вверх
//		{0.55, 0.10, -1.10, -0.10, 0.55, -0.90}, // влево и вниз
//		{0.45, -0.30, 1.10, 0.30, 0.45, -0.90},  // вправо и вниз
//		{0.00, -0.60, 0.00, 0.60, 0.00, 0.00},   // поворот на 90° вокруг центра и сжатие
//	}),
//	Palette: "warm",
//}
