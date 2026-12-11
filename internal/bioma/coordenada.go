package bioma

import (
	"errors"
	"math"
)

var (
	ErrLatitudFueraDeRango  = errors.New("la latitud debe estar entre -90 y 90")
	ErrLongitudFueraDeRango = errors.New("la longitud debe estar entre -180 y 180")
)

const centesimas = 100

type CoordenadaDecimal struct{ latitudY, longitudX float64 }

func NuevaCoordenadaDecimal(latitud, longitud float64) (CoordenadaDecimal, error) {
	if latitud < -90 || latitud > 90 {
		return CoordenadaDecimal{}, ErrLatitudFueraDeRango
	}
	if longitud < -180 || longitud > 180 {
		return CoordenadaDecimal{}, ErrLongitudFueraDeRango
	}
	return CoordenadaDecimal{
		latitudY:  redondearACentesimas(latitud),
		longitudX: redondearACentesimas(longitud),
	}, nil
}

func redondearACentesimas(grados float64) float64 {
	return math.Round(grados*centesimas) / centesimas
}
