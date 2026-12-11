package bioma

import "testing"

var heuristicaRomero = HeuristicaFloracion{lluviaMinimaOtono: 200, temperaturaMinimaFloracion: 16}

func TestCondicionesAdecuadas(t *testing.T) {
	otono := meteorologiaDe(t, 250, 0, 0)
	floracion := meteorologiaDe(t, 0, 8, 22)

	if !heuristicaRomero.AdmiteMeteorologia(otono, floracion) {
		t.Errorf("con 250 mm en otoño y máximas de 22 °C el romero debería florecer")
	}
}

func TestCondicionesEnElLimite(t *testing.T) {
	otono := meteorologiaDe(t, 200, 0, 0)
	floracion := meteorologiaDe(t, 0, 5, 16)

	if !heuristicaRomero.AdmiteMeteorologia(otono, floracion) {
		t.Errorf("con 200 mm en otoño y máximas de 16 °C el romero debería florecer")
	}
}

func TestPocaLluviaEnOtono(t *testing.T) {
	otono := meteorologiaDe(t, 199.9, 0, 0)
	floracion := meteorologiaDe(t, 0, 8, 22)

	if heuristicaRomero.AdmiteMeteorologia(otono, floracion) {
		t.Errorf("con menos de 200 mm en otoño el romero no debería florecer")
	}
}

func TestDemasiadoFrio(t *testing.T) {
	otono := meteorologiaDe(t, 250, 0, 0)
	floracion := meteorologiaDe(t, 0, 5, 15.9)

	if heuristicaRomero.AdmiteMeteorologia(otono, floracion) {
		t.Errorf("con máximas por debajo de 16 °C el romero no debería florecer")
	}
}

func TestDemasiadoCalor(t *testing.T) {
	otono := meteorologiaDe(t, 250, 0, 0)
	floracion := meteorologiaDe(t, 0, 15, 30)

	if heuristicaRomero.AdmiteMeteorologia(otono, floracion) {
		t.Errorf("con máximas de 30 °C la flor del romero se pasa enseguida")
	}
}
