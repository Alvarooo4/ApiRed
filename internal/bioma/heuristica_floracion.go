package bioma

const temperaturaMaximaFloracion = 30.0

type HeuristicaFloracion struct {
	lluviaMinimaOtono          float64
	temperaturaMinimaFloracion float64
}

func (h HeuristicaFloracion) AdmiteMeteorologia(otono, floracion Meteorologia) bool {
	llovioEnOtono := otono.aguaLlovida >= h.lluviaMinimaOtono
	floreceConElCalor := floracion.temperaturaMax >= h.temperaturaMinimaFloracion
	noSePasaLaFlor := floracion.temperaturaMax < temperaturaMaximaFloracion
	return llovioEnOtono && floreceConElCalor && noSePasaLaFlor
}
