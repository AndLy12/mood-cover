// Command mood-cover generates fractal flame PNG images.
package main

import (
	"image/png"
	"log"
	"math/rand/v2"
	"moodcover/cmd/internal/config"
	"moodcover/cmd/internal/render"
	"moodcover/cmd/internal/transformation"
	"os"
)

func main() {

	testConfig := config.Config{
		Width:      1000,
		Height:     1000,
		Iterations: 30_000_000,
		Output:     "test.png",
		Threads:    1,
		Seed:       1,
		Functions: transformation.NonLinear{FunctionsWeights: []transformation.FunctionsWeights{
			{"swirl", 1},
		},
		},
		AffineParams: *transformation.NewAffine([][6]float64{
			{0.50, -0.20, -1.20, 0.20, 0.50, 0.90},  // влево и вверх
			{0.45, 0.25, 1.20, -0.25, 0.45, 0.90},   // вправо и вверх
			{0.55, 0.10, -1.10, -0.10, 0.55, -0.90}, // влево и вниз
			{0.45, -0.30, 1.10, 0.30, 0.45, -0.90},  // вправо и вниз
			{0.00, -0.60, 0.00, 0.60, 0.00, 0.00},   // поворот на 90° вокруг центра и сжатие
		}),
		Palette: "warm",
	}

	Weights := make([]float64, len(testConfig.Functions.FunctionsWeights))
	for i, w := range testConfig.Functions.FunctionsWeights {
		Weights[i] = w.Weight
	}

	Rand := rand.New(rand.NewPCG(testConfig.Seed, 1))
	img, err := render.Render(testConfig, Rand)
	if err != nil {
		log.Fatal(err)
	}

	file, err := os.Create(testConfig.Output)
	if err != nil {
		log.Fatal(err)
	}
	defer func() {
		ErrFileClose := file.Close()
		if ErrFileClose != nil {
			log.Fatal(ErrFileClose)
		}
	}()

	err = png.Encode(file, img)
	if err != nil {
		log.Fatal(err)
	}
}
