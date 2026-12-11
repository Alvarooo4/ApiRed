package bioma

import (
	"errors"
	"testing"
)

func TestCoordenadaValida(t *testing.T) {
	coordenada, err := NuevaCoordenadaDecimal(38.79, -4.87)

	if err != nil {
		t.Fatalf("no esperaba error: %v", err)
	}
	if coordenada.latitudY != 38.79 || coordenada.longitudX != -4.87 {
		t.Errorf("coordenada incorrecta: %+v", coordenada)
	}
}

func TestCoordenadaRedondeadaACentesimas(t *testing.T) {
	coordenada, err := NuevaCoordenadaDecimal(38.7900001, -4.8699999)

	if err != nil {
		t.Fatalf("no esperaba error: %v", err)
	}
	if coordenada != (CoordenadaDecimal{latitudY: 38.79, longitudX: -4.87}) {
		t.Errorf("esperaba la coordenada redondeada a 38.79, -4.87, obtuve %+v", coordenada)
	}
}

func TestCoordenadaFueraDeRango(t *testing.T) {
	casos := []struct {
		nombre            string
		latitud, longitud float64
		esperado          error
	}{
		{"latitud mayor que 90", 91, 0, ErrLatitudFueraDeRango},
		{"latitud menor que -90", -91, 0, ErrLatitudFueraDeRango},
		{"longitud mayor que 180", 0, 181, ErrLongitudFueraDeRango},
		{"longitud menor que -180", 0, -181, ErrLongitudFueraDeRango},
	}

	for _, caso := range casos {
		t.Run(caso.nombre, func(t *testing.T) {
			_, err := NuevaCoordenadaDecimal(caso.latitud, caso.longitud)

			if !errors.Is(err, caso.esperado) {
				t.Errorf("esperaba %v, obtuve %v", caso.esperado, err)
			}
		})
	}
}
