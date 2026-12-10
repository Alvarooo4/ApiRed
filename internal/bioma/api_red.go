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

func (a ApiRed) EsViable(coordenada CoordenadaDecimal, flor string, anio int) (bool, error) {
	heuristica, err := a.HeuristicaDe(flor)
	if err != nil {
		return false, err
	}
	clima, existe := a.climaPorCoordenada[coordenada]
	if !existe {
		return false, ErrUbicacionSinClima
	}
	otono, err := clima.MeteorologiaEntre(
		time.Date(anio-1, time.September, 1, 0, 0, 0, 0, time.UTC),
		time.Date(anio-1, time.November, 30, 0, 0, 0, 0, time.UTC),
	)
	if err != nil {
		return false, err
	}
	floracion, err := clima.MeteorologiaEntre(
		time.Date(anio, time.March, 1, 0, 0, 0, 0, time.UTC),
		time.Date(anio, time.June, 30, 0, 0, 0, 0, time.UTC),
	)
	if err != nil {
		return false, err
	}
	return heuristica.AdmiteMeteorologia(otono, floracion), nil
}
