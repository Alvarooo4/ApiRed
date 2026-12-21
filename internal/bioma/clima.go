package bioma

import (
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"
)

var (
	ErrPeriodoInvertido  = errors.New("periodo con el inicio posterior al fin")
	ErrSinDatosEnPeriodo = errors.New("periodo sin datos meteorológicos")
)

type Clima struct {
	meteorologiaPorFecha map[time.Time]Meteorologia
}

func NewClima(registrosDeAEMET ...[]byte) (Clima, error) {
	clima := Clima{meteorologiaPorFecha: make(map[time.Time]Meteorologia)}
	for _, registros := range registrosDeAEMET {
		var dias []map[string]string
		if err := json.Unmarshal(registros, &dias); err != nil {
			return Clima{}, err
		}
		for _, dia := range dias {
			if err := clima.anotarDia(dia); err != nil {
				return Clima{}, fmt.Errorf("día %s: %w", dia["fecha"], err)
			}
		}
	}
	return clima, nil
}

func (c Clima) anotarDia(dia map[string]string) error {
	if dia["prec"] == "" || dia["tmax"] == "" {
		return nil
	}
	fecha, errFecha := time.Parse(time.DateOnly, dia["fecha"])
	lluvia, errLluvia := strconv.ParseFloat(strings.Replace(dia["prec"], ",", ".", 1), 64)
	maxima, errMaxima := strconv.ParseFloat(strings.Replace(dia["tmax"], ",", ".", 1), 64)
	if err := errors.Join(errFecha, errLluvia, errMaxima); err != nil {
		return err
	}
	meteorologia, err := NewMeteorologia(lluvia, maxima)
	if err != nil {
		return err
	}
	c.meteorologiaPorFecha[fecha] = meteorologia
	return nil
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
