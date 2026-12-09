package transformation

import (
	"math/rand/v2"
)

type ChaosGame struct {
	Generator         Random
	cumulativeWeights []float64
}
type Random interface {
	IntN(n int) int
	Float64() float64
}

func NewChaosGame(Weights []float64, Random *rand.Rand) *ChaosGame {
	prefix := make([]float64, len(Weights)+1)
	for i := 1; i < len(prefix); i++ {
		prefix[i] = Weights[i-1] + prefix[i-1]
	}
	return &ChaosGame{Random, prefix}
}

func (c *ChaosGame) AffineRand(AmountAffineTransformation int) int {
	return c.Generator.IntN(AmountAffineTransformation)
}

func (c *ChaosGame) NonLinearRand() int {
	r := c.Generator.Float64() * c.cumulativeWeights[len(c.cumulativeWeights)-1]
	for i, num := range c.cumulativeWeights {
		if r < num {
			return i - 1
		}
	}
	return len(c.cumulativeWeights) - 2
}
