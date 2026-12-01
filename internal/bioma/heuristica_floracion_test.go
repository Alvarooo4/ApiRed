package bioma

import "testing"

// Valores provisionales: sustituir por la heurística real del romero.
var heuristicaRomero = HeuristicaFloracion{aguaIdeal: 30, temperaturaIdeal: 15}

func TestCondicionesAdecuadas(t *testing.T) {
	periodo := meteorologiaDe(t, 40, 10, 20)

	if !heuristicaRomero.AdmiteMeteorologia(periodo) {
		t.Errorf("con suficiente lluvia y temperatura media de 15 °C debería ser adecuado")
	}
}

func TestCondicionesEnElLimite(t *testing.T) {
	periodo := meteorologiaDe(t, 30, 16, 20)

	if !heuristicaRomero.AdmiteMeteorologia(periodo) {
		t.Errorf("con la lluvia justa y la temperatura media a 3 °C de la ideal debería ser adecuado")
	}
}

func TestLluviaInsuficiente(t *testing.T) {
	periodo := meteorologiaDe(t, 29.9, 10, 20)

	if heuristicaRomero.AdmiteMeteorologia(periodo) {
		t.Errorf("con menos lluvia de la necesaria no debería ser adecuado")
	}
}

func TestDemasiadoFrio(t *testing.T) {
	periodo := meteorologiaDe(t, 40, 5, 17)

	if heuristicaRomero.AdmiteMeteorologia(periodo) {
		t.Errorf("con una temperatura media de 11 °C no debería ser adecuado")
	}
}

func TestDemasiadoCalor(t *testing.T) {
	periodo := meteorologiaDe(t, 40, 14, 24)

	if heuristicaRomero.AdmiteMeteorologia(periodo) {
		t.Errorf("con una temperatura media de 19 °C no debería ser adecuado")
	}
}
