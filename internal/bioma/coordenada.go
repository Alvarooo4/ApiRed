package bioma

import (
	"errors"
	"fmt"
	"math"
)

var (
	ErrLatitudFueraDeRango  = errors.New("latitud fuera de [-90, 90]")
	ErrLongitudFueraDeRango = errors.New("longitud fuera de [-180, 180]")
)

const centesimas = 100

type CoordenadaDecimal struct{ latitudY, longitudX float64 }

func NewCoordenadaDecimal(latitud, longitud float64) (CoordenadaDecimal, error) {
	if latitud < -90 || latitud > 90 {
		return CoordenadaDecimal{}, fmt.Errorf("%w: %v", ErrLatitudFueraDeRango, latitud)
	}
	if longitud < -180 || longitud > 180 {
		return CoordenadaDecimal{}, fmt.Errorf("%w: %v", ErrLongitudFueraDeRango, longitud)
	}
	return CoordenadaDecimal{
		latitudY:  redondearACentesimas(latitud),
		longitudX: redondearACentesimas(longitud),
	}, nil
}

func redondearACentesimas(grados float64) float64 {
	return math.Round(grados*centesimas) / centesimas
}
