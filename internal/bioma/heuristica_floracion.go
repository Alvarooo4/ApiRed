package bioma

import "math"

// Valor provisional
const margenTemperatura = 3.0

type HeuristicaFloracion struct {
	aguaIdeal        float64
	temperaturaIdeal float64
}

func (h HeuristicaFloracion) AdmiteMeteorologia(periodo Meteorologia) bool {
	temperaturaMedia := (periodo.temperaturaMin + periodo.temperaturaMax) / 2
	hayAguaSuficiente := periodo.aguaLlovida >= h.aguaIdeal
	temperaturaAdecuada := math.Abs(temperaturaMedia-h.temperaturaIdeal) <= margenTemperatura
	return hayAguaSuficiente && temperaturaAdecuada
}
