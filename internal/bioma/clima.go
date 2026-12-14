package bioma

import (
	"errors"
	"fmt"
	"time"
)

var (
	ErrPeriodoInvertido  = errors.New("periodo con el inicio posterior al fin")
	ErrSinDatosEnPeriodo = errors.New("periodo sin datos meteorológicos")
)

type Clima struct {
	meteorologiaPorFecha map[time.Time]Meteorologia
}

func NewClima(meteorologiaPorFecha map[time.Time]Meteorologia) Clima {
	return Clima{meteorologiaPorFecha: meteorologiaPorFecha}
}

func (c Clima) MeteorologiaEntre(inicio, fin time.Time) (Meteorologia, error) {
	if inicio.After(fin) {
		return Meteorologia{}, fmt.Errorf("%w: %s - %s", ErrPeriodoInvertido, inicio.Format(time.DateOnly), fin.Format(time.DateOnly))
	}

	var lluviaAcumulada, sumaMaximas float64
	dias := 0
	for fecha, meteorologia := range c.meteorologiaPorFecha {
		if fecha.Before(inicio) || fecha.After(fin) {
			continue
		}
		lluviaAcumulada += meteorologia.aguaLlovida
		sumaMaximas += meteorologia.temperaturaMax
		dias++
	}

	if dias == 0 {
		return Meteorologia{}, fmt.Errorf("%w: %s - %s", ErrSinDatosEnPeriodo, inicio.Format(time.DateOnly), fin.Format(time.DateOnly))
	}
	return NewMeteorologia(lluviaAcumulada, sumaMaximas/float64(dias))
}
