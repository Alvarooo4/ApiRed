# Elección de las herramientas de test

## Dónde hemos buscado

- En la documentación oficial de Go (go.dev).
- En la sección *Testing* de la lista [awesome-go](https://github.com/avelino/awesome-go#testing).
- En pkg.go.dev, para ver qué funciones ofrece cada biblioteca para comparar decimales y errores.

Las pruebas se hacen con un test del proyecto, `TestMeteorologiaDeUnPeriodo`, escrito con cada opción en una copia del proyecto fuera del repositorio, para no añadir dependencias. Los tiempos se miden con hyperfine sobre `go test -count=1`, con 3 ejecuciones de calentamiento y 30 de medida. `-count=1` hace que Go no use la caché y ejecute el test de verdad cada vez. Para el test runner se lanzan todos los tests del paquete `internal/bioma`, porque lo que se compara es la orden que los ejecuta.

## Biblioteca de aserciones

### Criterios

1. **Que el propio test marque el fallo (la S de F.I.R.S.T.):** si algo no coincide, el test tiene que quedar como fallido sin mirar nada a mano.
2. **Comparar decimales con margen:** la meteorología de un periodo saca la media de las máximas, y al sumar decimales la última cifra puede variar. Hay que poder comprobar que dos números son casi iguales, no idénticos.
3. **Saber qué error ha salido:** las funciones devuelven errores como `ErrUbicacionSinClima` con el dato que falla añadido, y el test tiene que reconocer el error aunque lleve ese dato.
4. **Lo que tarda el test (la F de F.I.R.S.T.):** decide entre las que cumplan los tres primeros.

### Opciones

- **Ninguna, solo lo que trae Go ([testing](https://pkg.go.dev/testing)):** el fallo se marca con `t.Errorf`, los decimales se comparan con [math.Abs](https://pkg.go.dev/math#Abs) y un margen, y los errores con [errors.Is](https://pkg.go.dev/errors#Is). Cumple los tres primeros.
- **[testify/assert](https://github.com/stretchr/testify):** tiene `assert.InDelta` y `assert.ErrorIs`. Cumple los tres primeros.
- **[Gomega](https://github.com/onsi/gomega):** con `BeNumerically("~", ...)` y `MatchError`, y se puede usar sin Ginkgo con `NewWithT(t)`. Cumple los tres primeros.
- **[matryer/is](https://github.com/matryer/is):** `is.Equal` solo mira si son exactamente iguales, así que no cumple el segundo.

### Prueba

![Tiempo sin biblioteca, con testify y con Gomega](../media/medicion-aserciones.png)

- **Sin biblioteca:** 1,331 ± 0,106 s.
- **testify:** 1,765 ± 0,035 s.
- **Gomega:** 1,839 ± 0,034 s.

### Elección

**No usar ninguna biblioteca.** Es la más rápida: tarda 0,43 s menos que testify, la siguiente, y la diferencia es mayor que lo que varía cada medida. Los errores se comprueban con `errors.Is` y los decimales con `casiIgual`, una función de tres líneas con un margen de 1e-9.

## Framework de test

### Criterios

1. **Que cada test se pueda lanzar solo y en paralelo con los demás (la I de F.I.R.S.T.):** así se comprueba que ningún test depende de otro.
2. **Lo que tarda el test (la F de F.I.R.S.T.):** decide entre los que cumplan el primero.

### Opciones

- **[testing](https://pkg.go.dev/testing):** viene con Go. Lanza tests sueltos con `go test -run` y en paralelo con `t.Parallel()`. Cumple el primero.
- **[Ginkgo](https://github.com/onsi/ginkgo):** tests en estilo BDD con `Describe` e `It`. Se lanzan con `go test` o con su orden `ginkgo`, que los ejecuta en paralelo con `ginkgo -p`. Cumple el primero.
- **[testify/suite](https://pkg.go.dev/github.com/stretchr/testify/suite):** agrupa los tests en suites con preparación y limpieza comunes, pero no admite tests en paralelo ([issue #934](https://github.com/stretchr/testify/issues/934)). No cumple el primero.

### Prueba

![Tiempo de testing y Ginkgo](../media/medicion-framework.png)

- **testing:** 1,324 ± 0,098 s.
- **Ginkgo:** 1,906 ± 0,355 s.

### Elección

**`testing`.** Es el más rápido: tarda 0,58 s menos que Ginkgo, y la diferencia es mayor que lo que varía cada medida.

## Test runner

### Criterios

1. **Lo que tarda en lanzar los tests (la F de F.I.R.S.T.).**

### Opciones

- **[go test](https://pkg.go.dev/cmd/go#hdr-Test_packages):** viene con Go; busca, compila y lanza los tests escritos con `testing`.
- **La orden [ginkgo](https://onsi.github.io/ginkgo/#ginkgo-cli-overview):** pensada para las suites de Ginkgo, pero también lanza los tests escritos con `testing` sin cambiarlos.

### Prueba

![Tiempo de go test y ginkgo](../media/medicion-runner.png)

- **go test:** 1,643 ± 0,113 s.
- **ginkgo:** 2,577 ± 0,551 s.

### Elección

**`go test`, lanzado con `just test`.** Es el más rápido: tarda 0,93 s menos que `ginkgo`, y la diferencia es mayor que lo que varía cada medida.

## En resumen

- **Aserciones:** ninguna biblioteca; comprobamos con `if`, `t.Errorf` y `errors.Is`.
- **Framework:** el paquete `testing`.
- **Test runner:** `go test`, lanzado con `just test`.