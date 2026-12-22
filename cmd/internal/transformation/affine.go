package transformation

// Coefficients задаёт аффинное преобразование точки (x, y) в (ax + by + c, dx + ey + f).
type Coefficients struct {
	a float64
	b float64
	c float64
	d float64
	e float64
	f float64
}

// Affine хранит упорядоченный набор аффинных преобразований для выбора по индексу.
type Affine struct {
	CoefficientsSet []Coefficients
}

// NewAffine сохраняет наборы коэффициентов в исходном порядке. В каждом наборе
// первые три коэффициента задают новую координату X, оставшиеся три — Y.
func NewAffine(coefs [][6]float64) *Affine {
	CoeffsSet := make([]Coefficients, 0)
	for _, coefficients := range coefs {
		CoeffsSet = append(CoeffsSet, Coefficients{
			coefficients[0],
			coefficients[1],
			coefficients[2],
			coefficients[3],
			coefficients[4],
			coefficients[5],
		})
	}
	return &Affine{
		CoefficientsSet: CoeffsSet,
	}
}

// Apply вычисляет (ax + by + c, dx + ey + f) для набора с указанным индексом.
func (a *Affine) Apply(x, y float64, indexTransformation int) (float64, float64) {
	t := a.CoefficientsSet[indexTransformation]
	return x*t.a + y*t.b + t.c, x*t.d + y*t.e + t.f
}
