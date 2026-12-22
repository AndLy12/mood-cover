// Package transformation реализует аффинные и нелинейные преобразования точек для Chaos Game.
// Аффинные наборы выбираются равновероятно, а нелинейные функции — пропорционально их весам.
package transformation

import (
	"math/rand/v2"
)

// ChaosGame выбирает аффинные преобразования равновероятно, а нелинейные — с учётом их весов.
type ChaosGame struct {
	Generator         Random
	cumulativeWeights []float64
}

// Random задаёт методы генератора случайных чисел, которые нужны для выбора преобразований.
type Random interface {
	IntN(n int) int
	Float64() float64
}

// NewChaosGame вычисляет накопленные суммы весов для повторного выбора нелинейной функции.
// Список весов должен быть непустым, а веса — положительными и конечными.
func NewChaosGame(weights []float64, random *rand.Rand) *ChaosGame {
	prefix := make([]float64, len(weights)+1)
	for i := 1; i < len(prefix); i++ {
		prefix[i] = weights[i-1] + prefix[i-1]
	}
	return &ChaosGame{random, prefix}
}

// AffineRand равновероятно выбирает индекс одного из заданных аффинных преобразований.
// Количество преобразований должно быть положительным.
func (c *ChaosGame) AffineRand(amountAffineTransformation int) int {
	return c.Generator.IntN(amountAffineTransformation)
}

// NonLinearRand выбирает индекс функции с вероятностью, пропорциональной её весу.
// На общей границе двух интервалов выбирается следующий интервал.
func (c *ChaosGame) NonLinearRand() int {
	r := c.Generator.Float64() * c.cumulativeWeights[len(c.cumulativeWeights)-1]
	for i, num := range c.cumulativeWeights {
		if r < num {
			return i - 1
		}
	}
	return len(c.cumulativeWeights) - 2
}
