package transformation

type Coefficients struct {
	a float64
	b float64
	c float64
	d float64
	e float64
	f float64
}

type Affine struct {
	CoefficientsSet []Coefficients
}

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

func (a *Affine) Apply(x, y float64, IndexTransformation int) (float64, float64) {
	t := a.CoefficientsSet[IndexTransformation]
	return x*t.a + y*t.b + t.c, x*t.d + y*t.e + t.f
}
