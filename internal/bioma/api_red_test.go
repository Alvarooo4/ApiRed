package bioma

import (
	"errors"
	"testing"
	"time"
)

// Valores provisionales
var (
	heuristicaJara = HeuristicaFloracion{aguaIdeal: 50, temperaturaIdeal: 18}
	chillon        = CoordenadaDecimal{latitudY: 38.79, longitudX: -4.87}
	madrid         = CoordenadaDecimal{latitudY: 40.42, longitudX: -3.70}
)

func apiRedConFlores() ApiRed {
	return ApiRed{heuristicaPorFlor: map[string]HeuristicaFloracion{
		"romero": heuristicaRomero,
		"jara":   heuristicaJara,
	}}
}

func apiRedDeChillon(t *testing.T) ApiRed {
	apiRed := apiRedConFlores()
	apiRed.climaPorCoordenada = map[CoordenadaDecimal]Clima{
		chillon: {meteorologiaPorFecha: map[time.Time]Meteorologia{
			dia10Marzo: meteorologiaDe(t, 20, 10, 20),
			dia11Marzo: meteorologiaDe(t, 15, 9, 21),
		}},
	}
	return apiRed
}

func TestHeuristicaDeFlorRegistrada(t *testing.T) {
	heuristica, err := apiRedConFlores().HeuristicaDe("jara")

	if err != nil {
		t.Fatalf("no esperaba error: %v", err)
	}
	if heuristica != heuristicaJara {
		t.Errorf("esperaba la heurística de la jara, obtuve %+v", heuristica)
	}
}

func TestFlorSinHeuristica(t *testing.T) {
	_, err := apiRedConFlores().HeuristicaDe("lavanda")

	if !errors.Is(err, ErrFlorSinHeuristica) {
		t.Errorf("esperaba ErrFlorSinHeuristica, obtuve %v", err)
	}
}

func TestViableParaElRomero(t *testing.T) {
	viable, err := apiRedDeChillon(t).EsViable(chillon, "romero", dia10Marzo, dia11Marzo)

	if err != nil {
		t.Fatalf("no esperaba error: %v", err)
	}
	if !viable {
		t.Errorf("con 35 mm y una media de 15 °C el romero debería tener condiciones adecuadas")
	}
}

func TestNoViableParaLaJara(t *testing.T) {
	viable, err := apiRedDeChillon(t).EsViable(chillon, "jara", dia10Marzo, dia11Marzo)

	if err != nil {
		t.Fatalf("no esperaba error: %v", err)
	}
	if viable {
		t.Errorf("con 35 mm la jara, que necesita 50 mm, no debería tener condiciones adecuadas")
	}
}

func TestViabilidadDeFlorSinHeuristica(t *testing.T) {
	_, err := apiRedDeChillon(t).EsViable(chillon, "lavanda", dia10Marzo, dia11Marzo)

	if !errors.Is(err, ErrFlorSinHeuristica) {
		t.Errorf("esperaba ErrFlorSinHeuristica, obtuve %v", err)
	}
}

func TestViabilidadDeUbicacionSinClima(t *testing.T) {
	_, err := apiRedDeChillon(t).EsViable(madrid, "romero", dia10Marzo, dia11Marzo)

	if !errors.Is(err, ErrUbicacionSinClima) {
		t.Errorf("esperaba ErrUbicacionSinClima, obtuve %v", err)
	}
}

func TestViabilidadDePeriodoSinDatos(t *testing.T) {
	_, err := apiRedDeChillon(t).EsViable(chillon, "romero", dia20Marzo, dia20Marzo)

	if !errors.Is(err, ErrSinDatosEnPeriodo) {
		t.Errorf("esperaba ErrSinDatosEnPeriodo, obtuve %v", err)
	}
}
