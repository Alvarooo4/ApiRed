package bioma

import "errors"

var ErrFlorSinHeuristica = errors.New("no hay heurística registrada para esa flor")

type ApiRed struct {
	climaPorCoordenada map[CoordenadaDecimal]Clima
	heuristicaPorFlor  map[string]HeuristicaFloracion
}

func (a ApiRed) HeuristicaDe(flor string) (HeuristicaFloracion, error) {
	heuristica, existe := a.heuristicaPorFlor[flor]
	if !existe {
		return HeuristicaFloracion{}, ErrFlorSinHeuristica
	}
	return heuristica, nil
}
