package bioma

import (
	"errors"
	"fmt"
)

var ErrLluviaNegativa = errors.New("lluvia negativa")

type Meteorologia struct {
	aguaLlovida    float64
	temperaturaMax float64
}

func NewMeteorologia(aguaLlovida, temperaturaMax float64) (Meteorologia, error) {
	if aguaLlovida < 0 {
		return Meteorologia{}, fmt.Errorf("%w: %v", ErrLluviaNegativa, aguaLlovida)
	}
	return Meteorologia{
		aguaLlovida:    aguaLlovida,
		temperaturaMax: temperaturaMax,
	}, nil
}
