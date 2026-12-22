package transformation

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

// FractalsFunc связывает имена нелинейных преобразований с функциями вычисления координат.
var FractalsFunc = map[string]func(float64, float64) (float64, float64, error){
	"handkerchief": HandkerchiefApply,
	"swirl":        SwirlApply,
	"disc":         DiscApply,
	"hyperbolic":   HyperbolicApply,
	"eyefish":      EyeFishApply,
}

// FunctionsWeights хранит имя нелинейного преобразования и его относительный вес при выборе.
type FunctionsWeights struct {
	Name   string
	Weight float64
}

// NonLinear хранит нелинейные преобразования и их веса в порядке, заданном в конфигурации.
type NonLinear struct {
	FunctionsWeights []FunctionsWeights
}

// NewNonLinear разбирает записи «имя:вес» в порядке их передачи.
// Для каждой записи проверяет, что функция известна, а вес конечен и строго положителен.
func NewNonLinear(fields []string) (*NonLinear, error) {
	funcWeights := make([]FunctionsWeights, 0)
	for _, fieldStr := range fields {
		field := strings.Split(fieldStr, ":")
		if len(field) != 2 {
			return nil, fmt.Errorf("invalid field: %s", fieldStr)
		}
		name := strings.TrimSpace(field[0])
		if _, ok := FractalsFunc[name]; !ok {
			return nil, fmt.Errorf("unknown function: %s", name)
		}
		weight, err := strconv.ParseFloat(field[1], 64)
		if err != nil {
			return &NonLinear{}, err
		}
		if weight <= 0 || math.IsNaN(weight) || math.IsInf(weight, 0) {
			return &NonLinear{}, fmt.Errorf("invalid function weight: %s", field[1])
		}

		funcWeights = append(funcWeights, FunctionsWeights{name, weight})
	}
	return &NonLinear{
		FunctionsWeights: funcWeights,
	}, nil
}

// Apply вызывает функцию по индексу в исходном списке и передаёт её ошибку вызывающему коду.
func (nl *NonLinear) Apply(x, y float64, index int) (float64, float64, error) {
	funcName := nl.FunctionsWeights[index].Name
	newX, newY, err := FractalsFunc[funcName](x, y)
	if err != nil {
		return 0, 0, err
	}
	return newX, newY, nil
}

// HandkerchiefApply смещает угол точки на её радиус в противоположных направлениях для X и Y.
func HandkerchiefApply(x, y float64) (float64, float64, error) {
	r := math.Hypot(x, y)
	O := math.Atan2(x, y)
	return r * math.Sin(O+r), r * math.Cos(O-r), nil
}

// SwirlApply смешивает координаты с помощью синуса и косинуса квадрата радиуса.
// В этой версии вклад слагаемых с косинусом уменьшен вдвое.
func SwirlApply(x, y float64) (float64, float64, error) {
	r := math.Hypot(x, y)
	return x*math.Sin(r*r) - y*math.Cos(r*r)/2, x*math.Cos(r*r)/2 + y*math.Sin(r*r), nil
}

// DiscApply задаёт направление результата через радиус исходной точки, а масштаб — через её угол.
func DiscApply(x, y float64) (float64, float64, error) {
	r := math.Hypot(x, y)
	O := math.Atan2(x, y)
	return O / math.Pi * math.Sin(math.Pi*r) * 3 / 2, O / math.Pi * math.Cos(math.Pi*r) * 3 / 2, nil
}

// HyperbolicApply делит синус угла на радиус и умножает косинус на радиус.
// В начале координат возвращает ошибку из-за деления на ноль.
func HyperbolicApply(x, y float64) (float64, float64, error) {
	r := math.Hypot(x, y)
	if r == 0 {
		return 0.0, 0.0, fmt.Errorf("divide by zero")
	}
	O := math.Atan2(x, y)
	return math.Sin(O) / r, r * math.Cos(O), nil
}

// EyeFishApply сохраняет направление точки и меняет её радиус с r на 3r/(1+r).
func EyeFishApply(x, y float64) (float64, float64, error) {
	r := math.Hypot(x, y)
	return x / (r + 1) * 3, y / (r + 1) * 3, nil
}
