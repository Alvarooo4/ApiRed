package bioma

const temperaturaMaximaFloracion = 30.0

type HeuristicaFloracion struct {
	lluviaMinima               float64
	temperaturaMinimaFloracion float64
}

func NewHeuristicaFloracion(lluviaMinima, temperaturaMinimaFloracion float64) HeuristicaFloracion {
	return HeuristicaFloracion{
		lluviaMinima:               lluviaMinima,
		temperaturaMinimaFloracion: temperaturaMinimaFloracion,
	}
}

func (h HeuristicaFloracion) AdmiteMeteorologia(otono, primavera, floracion Meteorologia) bool {
	llovioSuficiente := otono.aguaLlovida+primavera.aguaLlovida >= h.lluviaMinima
	floreceConElCalor := floracion.temperaturaMax >= h.temperaturaMinimaFloracion
	noSePasaLaFlor := floracion.temperaturaMax < temperaturaMaximaFloracion
	return llovioSuficiente && floreceConElCalor && noSePasaLaFlor
}
