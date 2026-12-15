package bioma

import (
	"errors"
	"fmt"
	"time"
)

var (
	ErrFlorSinHeuristica = errors.New("flor sin heurística registrada")
	ErrUbicacionSinClima = errors.New("ubicación sin datos de clima")
)

const (
	inicioOtono     = time.October
	finOtono        = time.December
	inicioPrimavera = time.March
	finPrimavera    = time.April
	inicioFloracion = time.March
	finFloracion    = time.June
)

type ApiRed struct {
	climaPorCoordenada map[CoordenadaDecimal]Clima
	heuristicaPorFlor  map[string]HeuristicaFloracion
}

func NewApiRed(climaPorCoordenada map[CoordenadaDecimal]Clima, heuristicaPorFlor map[string]HeuristicaFloracion) ApiRed {
	return ApiRed{
		climaPorCoordenada: climaPorCoordenada,
		heuristicaPorFlor:  heuristicaPorFlor,
	}
}

func (a ApiRed) HeuristicaDe(flor string) (HeuristicaFloracion, error) {
	heuristica, existe := a.heuristicaPorFlor[flor]
	if !existe {
		return HeuristicaFloracion{}, fmt.Errorf("%w: %s", ErrFlorSinHeuristica, flor)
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
		return false, fmt.Errorf("%w: %v, %v", ErrUbicacionSinClima, coordenada.latitudY, coordenada.longitudX)
	}
	otono, err := clima.MeteorologiaEntre(
		time.Date(anio-1, inicioOtono, 1, 0, 0, 0, 0, time.UTC),
		time.Date(anio-1, finOtono, 31, 0, 0, 0, 0, time.UTC),
	)
	if err != nil {
		return false, err
	}
	primavera, err := clima.MeteorologiaEntre(
		time.Date(anio, inicioPrimavera, 1, 0, 0, 0, 0, time.UTC),
		time.Date(anio, finPrimavera, 30, 0, 0, 0, 0, time.UTC),
	)
	if err != nil {
		return false, err
	}
	floracion, err := clima.MeteorologiaEntre(
		time.Date(anio, inicioFloracion, 1, 0, 0, 0, 0, time.UTC),
		time.Date(anio, finFloracion, 30, 0, 0, 0, 0, time.UTC),
	)
	if err != nil {
		return false, err
	}
	return heuristica.AdmiteMeteorologia(otono, primavera, floracion), nil
}
