package bioma

import (
	"errors"
	"testing"
)

// Valores provisionales: sustituir por los de un día real.
const (
	lluviaDiaReal         = 2.4
	temperaturaMinDiaReal = 4.1
	temperaturaMaxDiaReal = 16.8
)

func TestMeteorologiaValida(t *testing.T) {
	meteorologia, err := NuevaMeteorologia(lluviaDiaReal, temperaturaMinDiaReal, temperaturaMaxDiaReal)

	if err != nil {
		t.Fatalf("no esperaba error: %v", err)
	}
	if meteorologia.aguaLlovida != lluviaDiaReal ||
		meteorologia.temperaturaMin != temperaturaMinDiaReal ||
		meteorologia.temperaturaMax != temperaturaMaxDiaReal {
		t.Errorf("meteorología incorrecta: %+v", meteorologia)
	}
}

func TestMeteorologiaSinLluviaYTemperaturaConstante(t *testing.T) {
	_, err := NuevaMeteorologia(0, temperaturaMinDiaReal, temperaturaMinDiaReal)

	if err != nil {
		t.Errorf("un día sin lluvia y con la misma mínima y máxima debería ser válido: %v", err)
	}
}

func TestLluviaNegativa(t *testing.T) {
	_, err := NuevaMeteorologia(-1, temperaturaMinDiaReal, temperaturaMaxDiaReal)

	if !errors.Is(err, ErrLluviaNegativa) {
		t.Errorf("esperaba ErrLluviaNegativa, obtuve %v", err)
	}
}

func TestTemperaturasInvertidas(t *testing.T) {
	_, err := NuevaMeteorologia(lluviaDiaReal, temperaturaMaxDiaReal, temperaturaMinDiaReal)

	if !errors.Is(err, ErrTemperaturasInvertidas) {
		t.Errorf("esperaba ErrTemperaturasInvertidas, obtuve %v", err)
	}
}
