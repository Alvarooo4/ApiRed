package bioma

import "testing"

var heuristicaRomero = NewHeuristicaFloracion(200, 16)

func TestCondicionesAdecuadas(t *testing.T) {
	otono := meteorologiaDe(t, 150, 0)
	primavera := meteorologiaDe(t, 100, 0)
	floracion := meteorologiaDe(t, 0, 22)

	if !heuristicaRomero.AdmiteMeteorologia(otono, primavera, floracion) {
		t.Errorf("con 250 mm entre otoño y primavera y máximas de 22 °C el romero debería florecer")
	}
}

func TestCondicionesEnElLimite(t *testing.T) {
	otono := meteorologiaDe(t, 150, 0)
	primavera := meteorologiaDe(t, 50, 0)
	floracion := meteorologiaDe(t, 0, 16)

	if !heuristicaRomero.AdmiteMeteorologia(otono, primavera, floracion) {
		t.Errorf("con 200 mm entre otoño y primavera y máximas de 16 °C el romero debería florecer")
	}
}

func TestPocaLluvia(t *testing.T) {
	otono := meteorologiaDe(t, 150, 0)
	primavera := meteorologiaDe(t, 49.9, 0)
	floracion := meteorologiaDe(t, 0, 22)

	if heuristicaRomero.AdmiteMeteorologia(otono, primavera, floracion) {
		t.Errorf("con menos de 200 mm entre otoño y primavera el romero no debería florecer")
	}
}

func TestDemasiadoFrio(t *testing.T) {
	otono := meteorologiaDe(t, 150, 0)
	primavera := meteorologiaDe(t, 100, 0)
	floracion := meteorologiaDe(t, 0, 15.9)

	if heuristicaRomero.AdmiteMeteorologia(otono, primavera, floracion) {
		t.Errorf("con máximas por debajo de 16 °C el romero no debería florecer")
	}
}

func TestDemasiadoCalor(t *testing.T) {
	otono := meteorologiaDe(t, 150, 0)
	primavera := meteorologiaDe(t, 100, 0)
	floracion := meteorologiaDe(t, 0, 30)

	if heuristicaRomero.AdmiteMeteorologia(otono, primavera, floracion) {
		t.Errorf("con máximas de 30 °C la flor del romero se pasa enseguida")
	}
}
