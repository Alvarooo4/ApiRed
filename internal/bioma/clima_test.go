package bioma

import (
	"errors"
	"math"
	"testing"
	"time"
)

// Valores provisionales: sustituir por datos reales.
var (
	dia10Marzo = time.Date(2026, time.March, 10, 0, 0, 0, 0, time.UTC)
	dia11Marzo = time.Date(2026, time.March, 11, 0, 0, 0, 0, time.UTC)
	dia12Marzo = time.Date(2026, time.March, 12, 0, 0, 0, 0, time.UTC)
	dia20Marzo = time.Date(2026, time.March, 20, 0, 0, 0, 0, time.UTC)
)

func meteorologiaDe(t *testing.T, lluvia, temperaturaMin, temperaturaMax float64) Meteorologia {
	t.Helper()
	meteorologia, err := NuevaMeteorologia(lluvia, temperaturaMin, temperaturaMax)
	if err != nil {
		t.Fatalf("datos de prueba incorrectos: %v", err)
	}
	return meteorologia
}

func climaDeMarzo(t *testing.T) Clima {
	return Clima{meteorologiaPorFecha: map[time.Time]Meteorologia{
		dia10Marzo: meteorologiaDe(t, 2.4, 4.1, 16.8),
		dia11Marzo: meteorologiaDe(t, 0, 5.0, 18.0),
		dia12Marzo: meteorologiaDe(t, 7.6, 6.2, 14.0),
	}}
}

func casiIgual(a, b float64) bool {
	return math.Abs(a-b) < 1e-9
}

func TestMeteorologiaDeUnPeriodo(t *testing.T) {
	periodo, err := climaDeMarzo(t).MeteorologiaEntre(dia10Marzo, dia11Marzo)

	if err != nil {
		t.Fatalf("no esperaba error: %v", err)
	}
	if !casiIgual(periodo.aguaLlovida, 2.4) {
		t.Errorf("lluvia acumulada: esperaba 2.4, obtuve %v", periodo.aguaLlovida)
	}
	if !casiIgual(periodo.temperaturaMin, 4.55) {
		t.Errorf("media de las mínimas: esperaba 4.55, obtuve %v", periodo.temperaturaMin)
	}
	if !casiIgual(periodo.temperaturaMax, 17.4) {
		t.Errorf("media de las máximas: esperaba 17.4, obtuve %v", periodo.temperaturaMax)
	}
}

func TestMeteorologiaDeUnSoloDia(t *testing.T) {
	periodo, err := climaDeMarzo(t).MeteorologiaEntre(dia12Marzo, dia12Marzo)

	if err != nil {
		t.Fatalf("no esperaba error: %v", err)
	}
	if !casiIgual(periodo.aguaLlovida, 7.6) ||
		!casiIgual(periodo.temperaturaMin, 6.2) ||
		!casiIgual(periodo.temperaturaMax, 14.0) {
		t.Errorf("meteorología incorrecta: %+v", periodo)
	}
}

func TestPeriodoSinDatos(t *testing.T) {
	_, err := climaDeMarzo(t).MeteorologiaEntre(dia20Marzo, dia20Marzo)

	if !errors.Is(err, ErrSinDatosEnPeriodo) {
		t.Errorf("esperaba ErrSinDatosEnPeriodo, obtuve %v", err)
	}
}

func TestPeriodoInvertido(t *testing.T) {
	_, err := climaDeMarzo(t).MeteorologiaEntre(dia12Marzo, dia10Marzo)

	if !errors.Is(err, ErrPeriodoInvertido) {
		t.Errorf("esperaba ErrPeriodoInvertido, obtuve %v", err)
	}
}
