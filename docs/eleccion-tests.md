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
- En pkg.go.dev, para ver cuántos proyectos usan cada biblioteca y cuándo sacó su última versión.

## Qué le pedimos a una herramienta

Para darla por buena tiene que cumplir esto:

1. **Que siga viva:** que haya sacado alguna versión en el último año.
2. **Que no escriba en la carpeta del código:** en el objetivo 5 los tests se ejecutarán en un contenedor donde no se puede escribir en la carpeta de los fuentes. Si la herramienta guarda algo, tiene que poder hacerlo en otro sitio.
3. **Que meta pocas dependencias:** cuantas menos añada al proyecto, mejor.
4. **Que se pueda lanzar con Just:** con una sola orden desde la tarea `test`.
5. **Que los fallos se entiendan:** que cuando un test falle se vea claro qué se esperaba y qué ha salido.

## Biblioteca de aserciones

Las opciones que hemos mirado:

- **Ninguna, solo lo que trae Go:** se comprueba con un `if` y, si algo falla, se avisa con `t.Errorf`. Para los errores se usa `errors.Is`. No añade ninguna dependencia.
- **testify/assert:** la más usada. Tiene funciones como `assert.Equal` o `assert.ErrorIs`, pero añade una dependencia al proyecto.
- **matryer/is:** muy pequeña y con pocas funciones, pero no saca versión desde mayo de 2022, así que no cumple el criterio de que siga viva.
- **Gomega:** sigue el estilo BDD, así que se lee casi como una frase (`Expect(x).To(Equal(y))`). Está pensada para ir junto a Ginkgo y trae varias dependencias.

**Elección: no usar ninguna biblioteca.** La propia FAQ de Go explica que el lenguaje no trae aserciones a propósito: prefiere que los resultados se comprueben con código normal y que los mensajes de error sean útiles. Ahora mismo los tests del proyecto hacen comprobaciones sencillas, así que una biblioteca solo nos metería una dependencia sin aportar nada. Además, esta opción cumple todos los criterios. Si más adelante los tests empiezan a repetir muchas comparaciones, nos lo replantearemos, y la candidata sería testify/assert, que es la que mejor cumple los criterios de las demás.

## Framework de test

Las opciones eran el paquete `testing`, Ginkgo y testify/suite.

**Elección: `testing`.** Viene con Go, permite subtests y preparar datos, y es lo que usan `go test` y el resto de herramientas. Ginkgo obliga a usar su propia orden y a meter también Gomega, y testify/suite añade una dependencia que no necesitamos.

## Test runner

Las opciones que hemos mirado:

- **`go test`:** viene con Go.
- **gotestsum:** por debajo usa `go test`, pero muestra la salida más ordenada. Hay que instalarlo aparte y su última versión es de septiembre de 2025, así que se queda justo fuera del criterio de que siga viva.
- **La orden `ginkgo`:** solo tiene sentido si usas Ginkgo como framework.

**Elección: `go test`.** No hay que instalar nada, se lanza con `just test` y no escribe nada en la carpeta del código. Lo que guarda va a una caché cuya ubicación marca la variable `GOCACHE`, y esa ruta se puede cambiar en el contenedor del objetivo 5. gotestsum solo mejoraría cómo se ve la salida, a cambio de instalar una herramienta más que además lleva más de un año sin versión nueva.

## En resumen

- **Aserciones:** ninguna biblioteca; comprobamos con `if`, `t.Errorf` y `errors.Is`.
- **Framework:** el paquete `testing`.
- **Test runner:** `go test`, lanzado con `just test`.

## Cómo cumplen los tests los principios F.I.R.S.T.

- **Fast (rápidos):** ningún test lee ficheros, usa la red ni espera a nada; solo crean datos en memoria y llaman a funciones del paquete. Cada test tarda menos de una centésima de segundo, y `just test` los pasa todos en menos de un segundo, contando la compilación.
- **Independent (independientes):** cada test prepara sus propios datos. Por ejemplo, `climaDeMarzo(t)` y `apiRedDeChillon(t)` crean un clima o una `ApiRed` nuevos en cada llamada. Los valores que comparten varios tests, como `heuristicaRomero` o las fechas de marzo, solo se leen y ningún test los modifica. Así el orden da igual y cualquier test se puede lanzar solo con `go test -run NombreDelTest ./...`.
- **Repeatable (repetibles):** dan siempre el mismo resultado, en cualquier máquina. No usan la fecha actual ni números aleatorios, y las fechas de los datos son fijas y en UTC. Como Go recorre los mapas en un orden distinto cada vez, al sumar decimales puede cambiar la última cifra; por eso esos resultados se comparan con un margen mínimo (`casiIgual`).
- **Self-validating (autoevaluables):** cada test decide por sí mismo si pasa o falla con `t.Errorf` o `t.Fatalf`, y el mensaje dice qué se esperaba y qué ha salido. Los casos de error comprueban con `errors.Is` que sale justo el error esperado, no uno cualquiera. No hace falta mirar ninguna salida a mano.
- **Timely (a tiempo):** cada funcionalidad se ha subido en el mismo commit que sus tests, enlazado a su issue: coordenadas (#56), meteorología (#59), clima de un periodo (#60), heurística (#21), flor sin heurística (#23) y consulta de viabilidad (#18). No se ha seguido TDD estricto, porque los tests no se escribieron antes que el código, pero ninguna función ha llegado al repositorio sin sus tests.