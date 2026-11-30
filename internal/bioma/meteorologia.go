package bioma

import "errors"

var (
	ErrLluviaNegativa         = errors.New("la lluvia no puede ser negativa")
	ErrTemperaturasInvertidas = errors.New("la temperatura mínima no puede ser mayor que la máxima")
)

type Meteorologia struct {
	aguaLlovida    float64
	temperaturaMin float64
	temperaturaMax float64
}

func NuevaMeteorologia(aguaLlovida, temperaturaMin, temperaturaMax float64) (Meteorologia, error) {
	if aguaLlovida < 0 {
		return Meteorologia{}, ErrLluviaNegativa
	}
	if temperaturaMin > temperaturaMax {
		return Meteorologia{}, ErrTemperaturasInvertidas
	}
	return Meteorologia{
		aguaLlovida:    aguaLlovida,
		temperaturaMin: temperaturaMin,
		temperaturaMax: temperaturaMax,
	}, nil
}
