package bioma

import "errors"

var ErrLluviaNegativa = errors.New("la lluvia no puede ser negativa")

type Meteorologia struct {
	aguaLlovida    float64
	temperaturaMax float64
}

func NuevaMeteorologia(aguaLlovida, temperaturaMax float64) (Meteorologia, error) {
	if aguaLlovida < 0 {
		return Meteorologia{}, ErrLluviaNegativa
	}
	return Meteorologia{
		aguaLlovida:    aguaLlovida,
		temperaturaMax: temperaturaMax,
	}, nil
}
