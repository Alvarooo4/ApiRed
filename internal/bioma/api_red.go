package bioma

import (
	"errors"
	"time"
)

var (
	ErrFlorSinHeuristica = errors.New("no hay heurística registrada para esa flor")
	ErrUbicacionSinClima = errors.New("no hay datos de clima para esa ubicación")
)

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

func (a ApiRed) EsViable(coordenada CoordenadaDecimal, flor string, inicio, fin time.Time) (bool, error) {
	heuristica, err := a.HeuristicaDe(flor)
	if err != nil {
		return false, err
	}
	clima, existe := a.climaPorCoordenada[coordenada]
	if !existe {
		return false, ErrUbicacionSinClima
	}
	periodo, err := clima.MeteorologiaEntre(inicio, fin)
	if err != nil {
		return false, err
	}
	return heuristica.AdmiteMeteorologia(periodo), nil
}
