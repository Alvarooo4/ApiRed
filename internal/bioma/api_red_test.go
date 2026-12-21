package bioma

import (
	"errors"
	"testing"
)

var (
	heuristicaJara = NewHeuristicaFloracion(300, 20)
	almaden        = CoordenadaDecimal{latitudY: 38.78, longitudX: -4.85}
	madrid         = CoordenadaDecimal{latitudY: 40.42, longitudX: -3.70}
)

func apiRedConFlores() ApiRed {
	return NewApiRed(nil, map[string]HeuristicaFloracion{
		"romero": heuristicaRomero,
		"jara":   heuristicaJara,
	})
}

func apiRedDeAlmaden(t *testing.T, temporadas ...string) ApiRed {
	t.Helper()
	climaPorCoordenada := map[CoordenadaDecimal]Clima{
		almaden: climaDeAlmaden(t, temporadas...),
	}
	return NewApiRed(climaPorCoordenada, apiRedConFlores().heuristicaPorFlor)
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

func TestViableEnUnAnioLluvioso(t *testing.T) {
	apiRed := apiRedDeAlmaden(t, "otono-2009", "invierno-2010", "floracion-2010")

	for _, flor := range []string{"romero", "jara"} {
		t.Run(flor, func(t *testing.T) {
			viable, err := apiRed.EsViable(almaden, flor, 2010)

			if err != nil {
				t.Fatalf("no esperaba error: %v", err)
			}
			if !viable {
				t.Errorf("con los 319 mm de la temporada 2009/10 debería florecer")
			}
		})
	}
}

func TestNoViableEnUnAnioSeco(t *testing.T) {
	apiRed := apiRedDeAlmaden(t, "otono-2022", "invierno-2023", "floracion-2023")

	for _, flor := range []string{"romero", "jara"} {
		t.Run(flor, func(t *testing.T) {
			viable, err := apiRed.EsViable(almaden, flor, 2023)

			if err != nil {
				t.Fatalf("no esperaba error: %v", err)
			}
			if viable {
				t.Errorf("con los 74,4 mm de la temporada 2022/23 no debería florecer")
			}
		})
	}
}

func TestViableConCoordenadasCasiIguales(t *testing.T) {
	apiRed := apiRedDeAlmaden(t, "otono-2009", "invierno-2010", "floracion-2010")
	cercaDeAlmaden, err := NewCoordenadaDecimal(38.7800001, -4.8499999)
	if err != nil {
		t.Fatalf("no esperaba error: %v", err)
	}

	viable, err := apiRed.EsViable(cercaDeAlmaden, "romero", 2010)

	if err != nil {
		t.Fatalf("debería encontrar el clima de Almadén: %v", err)
	}
	if !viable {
		t.Errorf("debería dar el mismo resultado que en Almadén")
	}
}

func TestViabilidadDeFlorSinHeuristica(t *testing.T) {
	_, err := apiRedDeAlmaden(t, "floracion-2010").EsViable(almaden, "lavanda", 2010)

	if !errors.Is(err, ErrFlorSinHeuristica) {
		t.Errorf("esperaba ErrFlorSinHeuristica, obtuve %v", err)
	}
}

func TestViabilidadDeUbicacionSinClima(t *testing.T) {
	_, err := apiRedDeAlmaden(t, "floracion-2010").EsViable(madrid, "romero", 2010)

	if !errors.Is(err, ErrUbicacionSinClima) {
		t.Errorf("esperaba ErrUbicacionSinClima, obtuve %v", err)
	}
}

func TestViabilidadSinDatosDeOtono(t *testing.T) {
	_, err := apiRedDeAlmaden(t, "floracion-2010").EsViable(almaden, "romero", 2010)

	if !errors.Is(err, ErrSinDatosEnPeriodo) {
		t.Errorf("esperaba ErrSinDatosEnPeriodo, obtuve %v", err)
	}
}

func TestViabilidadSinDatosDeFloracion(t *testing.T) {
	_, err := apiRedDeAlmaden(t, "otono-2009").EsViable(almaden, "romero", 2010)

	if !errors.Is(err, ErrSinDatosEnPeriodo) {
		t.Errorf("esperaba ErrSinDatosEnPeriodo, obtuve %v", err)
	}
}
