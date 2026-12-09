package transformation

import (
	"fmt"
	"math"
)

var AllFunctions = []string{
	"handkerchief",
	"swirl",
	"disc",
	"hyperbolic",
	"eyefish",
}

var FractalsFunc = map[string]func(float64, float64) (float64, float64, error){
	"handkerchief": HandkerchiefApply,
	"swirl":        SwirlApply,
	"disc":         DiscApply,
	"hyperbolic":   HyperbolicApply,
	"eyefish":      EyeFishApply,
}

type FunctionsWeights struct {
	Name   string
	Weight float64
}

type NonLinear struct {
	FunctionsWeights []FunctionsWeights
}

func (nl *NonLinear) Apply(x, y float64, Index int) (float64, float64, error) {
	funcName := nl.FunctionsWeights[Index].Name
	newX, newY, err := FractalsFunc[funcName](x, y)
	if err != nil {
		return 0, 0, err
	}
	return newX, newY, nil
}

func HandkerchiefApply(x, y float64) (float64, float64, error) {
	r := math.Hypot(x, y)
	O := math.Atan2(x, y)
	return r * math.Sin(O+r), r * math.Cos(O-r), nil
}

func SwirlApply(x, y float64) (float64, float64, error) {
	r := math.Hypot(x, y)
	return x*math.Sin(r*r) - y*math.Cos(r*r)/2, x*math.Cos(r*r)/2 + y*math.Sin(r*r), nil
}

func DiscApply(x, y float64) (float64, float64, error) {
	r := math.Hypot(x, y)
	O := math.Atan2(x, y)
	return O / math.Pi * math.Sin(math.Pi*r) * 3 / 2, O / math.Pi * math.Cos(math.Pi*r) * 3 / 2, nil
}

func HyperbolicApply(x, y float64) (float64, float64, error) {
	r := math.Hypot(x, y)
	if r == 0 {
		return 0.0, 0.0, fmt.Errorf("divide by zero")
	}
	O := math.Atan2(x, y)
	return math.Sin(O) / r, r * math.Cos(O), nil
}

func EyeFishApply(x, y float64) (float64, float64, error) {
	r := math.Hypot(x, y)
	return x / (r + 1) * 3, y / (r + 1) * 3, nil
}
