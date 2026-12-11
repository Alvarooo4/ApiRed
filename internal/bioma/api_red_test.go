package bioma

import (
	"errors"
	"testing"
	"time"
)

var (
	heuristicaJara = HeuristicaFloracion{lluviaMinimaOtono: 200, temperaturaMinimaFloracion: 20}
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
			time.Date(2025, time.October, 15, 0, 0, 0, 0, time.UTC):  meteorologiaDe(t, 120, 10, 22),
			time.Date(2025, time.November, 10, 0, 0, 0, 0, time.UTC): meteorologiaDe(t, 100, 6, 15),
			time.Date(2026, time.March, 10, 0, 0, 0, 0, time.UTC):    meteorologiaDe(t, 0, 5, 17),
			time.Date(2026, time.April, 15, 0, 0, 0, 0, time.UTC):    meteorologiaDe(t, 4, 9, 21),
			time.Date(2026, time.October, 1, 0, 0, 0, 0, time.UTC):   meteorologiaDe(t, 50, 12, 25),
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
	viable, err := apiRedDeChillon(t).EsViable(chillon, "romero", 2026)

	if err != nil {
		t.Fatalf("no esperaba error: %v", err)
	}
	if !viable {
		t.Errorf("con 220 mm en otoño y máximas de 19 °C el romero debería florecer")
	}
}

func TestNoViableParaLaJara(t *testing.T) {
	viable, err := apiRedDeChillon(t).EsViable(chillon, "jara", 2026)

	if err != nil {
		t.Fatalf("no esperaba error: %v", err)
	}
	if viable {
		t.Errorf("con máximas de 19 °C la jara, que necesita 20 °C, no debería florecer")
	}
}

func TestViabilidadDeFlorSinHeuristica(t *testing.T) {
	_, err := apiRedDeChillon(t).EsViable(chillon, "lavanda", 2026)

	if !errors.Is(err, ErrFlorSinHeuristica) {
		t.Errorf("esperaba ErrFlorSinHeuristica, obtuve %v", err)
	}
}

func TestViabilidadDeUbicacionSinClima(t *testing.T) {
	_, err := apiRedDeChillon(t).EsViable(madrid, "romero", 2026)

	if !errors.Is(err, ErrUbicacionSinClima) {
		t.Errorf("esperaba ErrUbicacionSinClima, obtuve %v", err)
	}
}

func TestViabilidadDeAnioSinDatos(t *testing.T) {
	_, err := apiRedDeChillon(t).EsViable(chillon, "romero", 2030)

	if !errors.Is(err, ErrSinDatosEnPeriodo) {
		t.Errorf("esperaba ErrSinDatosEnPeriodo, obtuve %v", err)
	}
}

func TestViabilidadSinDatosDeFloracion(t *testing.T) {
	_, err := apiRedDeChillon(t).EsViable(chillon, "romero", 2027)

	if !errors.Is(err, ErrSinDatosEnPeriodo) {
		t.Errorf("esperaba ErrSinDatosEnPeriodo, obtuve %v", err)
	}
}
