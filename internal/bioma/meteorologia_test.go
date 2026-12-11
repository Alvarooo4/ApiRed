package bioma

import (
	"errors"
	"testing"
)

const (
	lluviaDiaReal         = 2.4
	temperaturaMaxDiaReal = 16.8
)

func TestMeteorologiaValida(t *testing.T) {
	meteorologia, err := NuevaMeteorologia(lluviaDiaReal, temperaturaMaxDiaReal)

	if err != nil {
		t.Fatalf("no esperaba error: %v", err)
	}
	if meteorologia.aguaLlovida != lluviaDiaReal || meteorologia.temperaturaMax != temperaturaMaxDiaReal {
		t.Errorf("meteorología incorrecta: %+v", meteorologia)
	}
}

func TestMeteorologiaSinLluvia(t *testing.T) {
	_, err := NuevaMeteorologia(0, temperaturaMaxDiaReal)

	if err != nil {
		t.Errorf("un día sin lluvia debería ser válido: %v", err)
	}
}

func TestLluviaNegativa(t *testing.T) {
	_, err := NuevaMeteorologia(-1, temperaturaMaxDiaReal)

	if !errors.Is(err, ErrLluviaNegativa) {
		t.Errorf("esperaba ErrLluviaNegativa, obtuve %v", err)
	}
}
