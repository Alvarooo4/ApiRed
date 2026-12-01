package bioma

import (
	"errors"
	"testing"
)

// Valores provisionales
var heuristicaJara = HeuristicaFloracion{aguaIdeal: 50, temperaturaIdeal: 18}

func apiRedConFlores() ApiRed {
	return ApiRed{heuristicaPorFlor: map[string]HeuristicaFloracion{
		"romero": heuristicaRomero,
		"jara":   heuristicaJara,
	}}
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
