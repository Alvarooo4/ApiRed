package bioma

const temperaturaMaximaFloracion = 30.0

type HeuristicaFloracion struct {
	aguaIdeal        float64
	temperaturaIdeal float64
}

func (h HeuristicaFloracion) AdmiteMeteorologia(otono, floracion Meteorologia) bool {
	llovioEnOtono := otono.aguaLlovida >= h.aguaIdeal
	floreceConElCalor := floracion.temperaturaMax >= h.temperaturaIdeal
	noSePasaLaFlor := floracion.temperaturaMax < temperaturaMaximaFloracion
	return llovioEnOtono && floreceConElCalor && noSePasaLaFlor
}
