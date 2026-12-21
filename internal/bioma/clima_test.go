package bioma

import (
	"errors"
	"math"
	"os"
	"testing"
	"time"
)

var (
	diaSinRegistro = time.Date(2010, time.March, 30, 0, 0, 0, 0, time.UTC)
	dia12Abril     = time.Date(2010, time.April, 12, 0, 0, 0, 0, time.UTC)
	dia13Abril     = time.Date(2010, time.April, 13, 0, 0, 0, 0, time.UTC)
)

func meteorologiaDe(t *testing.T, lluvia, temperaturaMax float64) Meteorologia {
	t.Helper()
	meteorologia, err := NewMeteorologia(lluvia, temperaturaMax)
	if err != nil {
		t.Fatalf("datos de prueba incorrectos: %v", err)
	}
	return meteorologia
}

func climaDeAlmaden(t *testing.T, temporadas ...string) Clima {
	t.Helper()
	var registros [][]byte
	for _, temporada := range temporadas {
		contenido, err := os.ReadFile("testdata/almaden-" + temporada + ".json")
		if err != nil {
			t.Fatalf("no se puede leer el fichero de AEMET: %v", err)
		}
		registros = append(registros, contenido)
	}
	clima, err := NewClima(registros...)
	if err != nil {
		t.Fatalf("no esperaba error: %v", err)
	}
	return clima
}

func casiIgual(a, b float64) bool {
	return math.Abs(a-b) < 1e-9
}

func TestMeteorologiaDeUnPeriodo(t *testing.T) {
	periodo, err := climaDeAlmaden(t, "floracion-2010").MeteorologiaEntre(dia12Abril, dia13Abril)

	if err != nil {
		t.Fatalf("no esperaba error: %v", err)
	}
	if !casiIgual(periodo.aguaLlovida, 3.4) {
		t.Errorf("lluvia acumulada: esperaba 3.4, obtuve %v", periodo.aguaLlovida)
	}
	if !casiIgual(periodo.temperaturaMax, 20.25) {
		t.Errorf("media de las máximas: esperaba 20.25, obtuve %v", periodo.temperaturaMax)
	}
}

func TestMeteorologiaDeUnSoloDia(t *testing.T) {
	periodo, err := climaDeAlmaden(t, "floracion-2010").MeteorologiaEntre(dia13Abril, dia13Abril)

	if err != nil {
		t.Fatalf("no esperaba error: %v", err)
	}
	if !casiIgual(periodo.aguaLlovida, 2.4) ||
		!casiIgual(periodo.temperaturaMax, 16.9) {
		t.Errorf("meteorología incorrecta: %+v", periodo)
	}
}

func TestPeriodoSinDatos(t *testing.T) {
	_, err := climaDeAlmaden(t, "floracion-2010").MeteorologiaEntre(diaSinRegistro, diaSinRegistro)

	if !errors.Is(err, ErrSinDatosEnPeriodo) {
		t.Errorf("esperaba ErrSinDatosEnPeriodo, obtuve %v", err)
	}
}

func TestPeriodoInvertido(t *testing.T) {
	_, err := climaDeAlmaden(t, "floracion-2010").MeteorologiaEntre(dia13Abril, dia12Abril)

	if !errors.Is(err, ErrPeriodoInvertido) {
		t.Errorf("esperaba ErrPeriodoInvertido, obtuve %v", err)
	}
}

func TestRegistrosIncorrectos(t *testing.T) {
	casos := map[string]string{
		"no es JSON":        `sin datos`,
		"fecha incorrecta":  `[{"fecha": "13/04/2010", "prec": "2,4", "tmax": "16,9"}]`,
		"lluvia sin número": `[{"fecha": "2010-04-13", "prec": "mucha", "tmax": "16,9"}]`,
		"lluvia negativa":   `[{"fecha": "2010-04-13", "prec": "-2,4", "tmax": "16,9"}]`,
		"máxima sin número": `[{"fecha": "2010-04-13", "prec": "2,4", "tmax": "calor"}]`,
	}
	for nombre, registros := range casos {
		t.Run(nombre, func(t *testing.T) {
			_, err := NewClima([]byte(registros))

			if err == nil {
				t.Errorf("esperaba un error con los registros %s", registros)
			}
		})
	}
}
