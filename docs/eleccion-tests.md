# Elección de las herramientas de test

## Qué necesitamos

Cuando hablamos de herramientas de test en realidad hay tres cosas distintas, y conviene no mezclarlas:

- **Biblioteca de aserciones:** son las funciones que comparan lo que sale con lo que esperábamos y, si no coincide, avisan con un mensaje. Por ejemplo, `assert.Equal` de testify o `Expect(...).To(...)` de Gomega.
- **Framework de test:** es lo que organiza los tests: permite agruparlos en subtests, preparar datos antes de cada uno (*fixtures*) y marcar cuál ha fallado. En Go esto lo hace el paquete `testing`, que viene de serie, con `t.Run`, `t.Cleanup` o `TestMain`.
- **Test runner:** es la orden que busca los tests, los compila, los lanza y te enseña el resultado. Por ejemplo, `go test`.

## Dónde hemos buscado

- En la documentación oficial de Go (go.dev), incluida su FAQ.
- En la sección *Testing* de la lista awesome-go.
- En la documentación de herramientas que se apoyan en `go test`, para los test runners alternativos como gotestsum.
- En pkg.go.dev, para ver qué funciones ofrece cada biblioteca para comparar decimales y errores.

## Qué le pedimos a una herramienta

Los criterios salen de lo que comprueban nuestros tests:

1. **Comparar decimales con margen:** la meteorología de un periodo saca medias de temperaturas, y al sumar decimales la última cifra puede variar. Hay que poder comprobar que dos números son casi iguales, no idénticos.
2. **Saber qué error ha salido:** varias funciones devuelven un error concreto, como `ErrUbicacionSinClima`, y el test tiene que distinguirlo de cualquier otro.

## Biblioteca de aserciones

Las opciones que hemos mirado:

- **Ninguna, solo lo que trae Go ([testing](https://pkg.go.dev/testing)):** los decimales se comparan con [math.Abs](https://pkg.go.dev/math#Abs) y un margen, y los errores con [errors.Is](https://pkg.go.dev/errors#Is). Cumple los dos.
- **[testify/assert](https://github.com/stretchr/testify):** tiene `assert.InDelta` y `assert.ErrorIs`. Cumple los dos.
- **[go-cmp](https://github.com/google/go-cmp):** con `cmpopts.EquateApprox` y `cmpopts.EquateErrors`. Cumple los dos.
- **[Gomega](https://github.com/onsi/gomega):** con `BeNumerically("~", ...)` y `MatchError`. Cumple los dos, pero está pensada para ir con Ginkgo.
- **[matryer/is](https://github.com/matryer/is):** `is.Equal` solo mira si son exactamente iguales, así que no sirve para los decimales.

**Elección: no usar ninguna biblioteca.** Todas menos matryer/is cubren lo que necesitamos, así que ninguna nos da algo que no tengamos ya. Nuestros tests solo hacen esos dos tipos de comprobación: los errores se miran con `errors.Is` y los decimales con `casiIgual`, una función de tres líneas que usa un margen de 1e-9.

## Framework de test

Las opciones eran el paquete [testing](https://pkg.go.dev/testing), [Ginkgo](https://github.com/onsi/ginkgo) y [testify/suite](https://pkg.go.dev/github.com/stretchr/testify/suite).

**Elección: `testing`.** Nuestros tests crean sus datos en memoria al empezar y no tienen nada que deshacer al acabar, así que no nos hacen falta las suites de testify/suite, que sirven para preparar y limpiar un estado compartido. Ginkgo obliga a escribir los tests en estilo BDD y a usar su propia orden. Con `testing` basta con funciones de ayuda como `climaDeMarzo(t)`, que con `t.Helper()` hacen que un fallo apunte a la línea del test.

## Test runner

Las opciones que hemos mirado:

- **[go test](https://pkg.go.dev/cmd/go#hdr-Test_packages):** busca, compila y lanza los tests del paquete `testing`.
- **[gotestsum](https://github.com/gotestyourself/gotestsum):** en realidad no lanza los tests por su cuenta: ejecuta `go test` y muestra su salida más ordenada.
- **La orden `ginkgo`:** solo tiene sentido si se usa Ginkgo como framework.

**Elección: `go test`.** Al usar `testing` como framework, es el que ejecuta los tests de verdad: gotestsum solo le cambia la presentación a su salida, y `ginkgo` es para otro framework. Se lanza con `just test`.

## En resumen

- **Aserciones:** ninguna biblioteca; comprobamos con `if`, `t.Errorf` y `errors.Is`.
- **Framework:** el paquete `testing`.
- **Test runner:** `go test`, lanzado con `just test`.

## Decisiones tomadas por F.I.R.S.T.

- **Fast:** los datos de los tests se crean en memoria, sin leer ficheros ni usar la red. Los 23 tests pasan en menos de un segundo con `just test`.
- **Independent:** cada test crea su propio clima o su propia `ApiRed` con `climaDeMarzo(t)` o `apiRedDeChillon(t)`, así que se puede lanzar cualquiera suelto con `go test -run`.
- **Repeatable:** las fechas son fijas y en UTC, y no se usa la fecha actual. Como Go recorre los mapas en un orden distinto cada vez, las medias se comparan con `casiIgual` para que la última cifra decimal no haga fallar el test.
- **Self-validating:** cada test termina en `t.Errorf` o `t.Fatalf` diciendo qué esperaba y qué salió, y los errores se comprueban con `errors.Is` para asegurar que es justo el esperado.
- **Timely:** cada función se subió en el mismo commit que sus tests. No fue TDD estricto, porque los tests no se escribieron antes que el código.