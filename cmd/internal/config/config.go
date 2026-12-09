package config

import "moodcover/cmd/internal/transformation"

type Config struct {
	Width        int
	Height       int
	Iterations   uint64
	Output       string
	Threads      uint64
	Seed         uint64
	Functions    transformation.NonLinear
	AffineParams transformation.Affine
	Palette      string
}
