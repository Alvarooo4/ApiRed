package bioma

import (
	"errors"
	"time"
)

var (
	ErrPeriodoInvertido  = errors.New("la fecha de inicio no puede ser posterior a la de fin")
	ErrSinDatosEnPeriodo = errors.New("no hay datos meteorológicos en el periodo indicado")
)

type Clima struct {
	meteorologiaPorFecha map[time.Time]Meteorologia
}

func (c Clima) MeteorologiaEntre(inicio, fin time.Time) (Meteorologia, error) {
	if inicio.After(fin) {
		return Meteorologia{}, ErrPeriodoInvertido
	}

	var lluviaAcumulada, sumaMinimas, sumaMaximas float64
	dias := 0
	for fecha, meteorologia := range c.meteorologiaPorFecha {
		if fecha.Before(inicio) || fecha.After(fin) {
			continue
		}
		lluviaAcumulada += meteorologia.aguaLlovida
		sumaMinimas += meteorologia.temperaturaMin
		sumaMaximas += meteorologia.temperaturaMax
		dias++
	}

	if dias == 0 {
		return Meteorologia{}, ErrSinDatosEnPeriodo
	}
	return NuevaMeteorologia(lluviaAcumulada, sumaMinimas/float64(dias), sumaMaximas/float64(dias))
}
