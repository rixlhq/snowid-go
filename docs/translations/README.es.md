<div align="center">
  <a href="https://github.com/rixlhq/snowid-go">
    <picture>
      <source media="(prefers-color-scheme: dark)" srcset="https://raw.githubusercontent.com/rixlhq/snowid-go/main/assets/snowid-icon-dark.svg">
      <img alt="Logotipo de SnowID" src="../../assets/snowid-icon-light.svg" height="88">
    </picture>
  </a>
  <h1>SnowID para Go</h1>
  <p>Un generador de IDs Snowflake sin bloqueos y sin dependencias.<br>IDs de 64 bits ordenados por tiempo, únicos en hasta 1.024 nodos por defecto.</p>

<a href="https://rixl.com"><img alt="Made by Rixl" src="https://img.shields.io/badge/MADE%20BY%20RIXL-000000.svg?style=for-the-badge&logo=data%3Aimage%2Fsvg%2Bxml%3Bbase64%2CPHN2ZyB4bWxucz0iaHR0cDovL3d3dy53My5vcmcvMjAwMC9zdmciIHZpZXdCb3g9IjEgMSAzMCAzMCIgZmlsbD0iI2ZmZmZmZiI%2BPHBhdGggZmlsbC1ydWxlPSJldmVub2RkIiBkPSJNNCA0aDE0YTggOCAwIDAgMSAzIDE1LjRsNyA4LjZoLTcuNUwxNCAyMGgtMnEtMiAwLTIgMnY2SDR2LTZhOCA4IDAgMCAxIDgtOGg2YTIgMiAwIDAgMCAwLTRINFoiLz48L3N2Zz4%3D&labelColor=000000" height="28"></a>
<a href="https://github.com/rixlhq/snowid-go/releases/latest"><img alt="Latest release" src="https://img.shields.io/github/v/release/rixlhq/snowid-go?style=for-the-badge&label=release&labelColor=000000&color=336791" height="28"></a>
<a href="https://pkg.go.dev/github.com/rixlhq/snowid-go"><img alt="Go reference" src="https://img.shields.io/badge/go-reference-336791?style=for-the-badge&labelColor=000000" height="28"></a>
<a href="https://github.com/rixlhq/snowid-go/blob/main/LICENSE"><img alt="MIT license" src="https://img.shields.io/badge/license-MIT-336791?style=for-the-badge&labelColor=000000" height="28"></a>

<p>
  <a href="../../README.md">English</a> ·
  <a href="README.zh-CN.md">简体中文</a> ·
  <a href="README.pt-BR.md">Português</a> ·
  <b>Español</b> ·
  <a href="README.ja.md">日本語</a> ·
  <a href="README.ko.md">한국어</a> ·
  <a href="README.ru.md">Русский</a> ·
  <a href="README.tr.md">Türkçe</a> ·
  <a href="README.fr.md">Français</a> ·
  <a href="README.de.md">Deutsch</a> ·
  <a href="README.id.md">Indonesia</a>
</p>

</div>

## Inicio rápido

Requiere Go 1.27 o posterior.

```bash
go get github.com/rixlhq/snowid-go
```

```go
package main

import (
	"fmt"
	"log"

	"github.com/rixlhq/snowid-go"
)

func main() {
	node, err := snowid.NewNode(1)
	if err != nil {
		log.Fatal(err)
	}

	id := node.Generate()

	fmt.Println(id)
}
```

El `1` es el ID de nodo. Asigna un número distinto a cada nodo que se ejecute al mismo tiempo, porque dos nodos con el mismo ID de nodo pueden producir los mismos IDs.

## Qué contiene un ID

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="https://raw.githubusercontent.com/rixlhq/snowid-go/main/assets/snowid-layout-dark.svg">
  <img alt="El uint64 151819733950271234 se divide en una marca de tiempo de 42 bits, un ID de nodo de 10 bits y una secuencia de 12 bits. En Base62, el mismo ID es BDKpYLONVK." src="../../assets/snowid-layout-light.svg" width="720">
</picture>

La marca de tiempo va primero, así que los IDs se ordenan por fecha de creación. Puedes recuperar cada una de sus partes:

```go
created := node.Time(id)

parts := node.Decompose(id)
fmt.Println(created, parts.NodeID, parts.Sequence)
```

Las marcas de tiempo cuentan desde el 2024-01-01 UTC y llegan hasta el año 2163.

## Compartir un nodo

Un nodo es seguro para uso concurrente y no necesita bloqueos. Crea uno al arrancar el programa y compártelo entre goroutines:

```go
var wg sync.WaitGroup

for range 10 {
	wg.Go(func() {
		fmt.Println(node.Generate())
	})
}

wg.Wait()
```

Los IDs de un mismo nodo siempre aumentan, incluso cuando el reloj del sistema retrocede.

## Base62

Base62 convierte un ID en una cadena corta de letras y dígitos para URLs y APIs:

```go
text := node.GenerateBase62()

id, err := snowid.DecodeBase62(text)
```

Actualmente las cadenas tienen 10 caracteres y en 2030 pasarán a tener 11. Para codificar un ID que ya tienes, usa `EncodeBase62`. Para evitar la asignación en el heap, añádelo a un buffer propio:

```go
buf := make([]byte, 0, snowid.MaxBase62Len)
buf = snowid.AppendBase62(buf, id)
```

## Lotes

Llena un slice en una sola llamada cuando necesites muchos IDs:

```go
ids := make([]uint64, 1024)
node.GenerateBatch(ids)
```

## Cuando un milisegundo se llena

Por defecto, un nodo dispone de 4.096 IDs por cada milisegundo. Pasado ese límite, `Generate` y `GenerateBatch` pasan al milisegundo siguiente sin esperar. Los IDs se mantienen únicos y en orden, pero bajo carga sostenida sus marcas de tiempo pueden adelantarse al reloj.

Si eso no es aceptable, usa los métodos `Try`. Nunca se adelantan:

```go
id, ok := node.TryGenerate()
if !ok {
	fmt.Println("this millisecond is full, try again shortly")
}

ids := make([]uint64, 1024)
written := node.TryGenerateBatch(ids)
```

## Almacenar y enviar IDs

- **Bases de datos:** los IDs caben en una columna de 64 bits con signo, como el `bigint` de PostgreSQL, hasta el año 2093.
- **JSON:** JavaScript redondea los números tan grandes, así que envía los IDs como cadenas:

```go
type User struct {
	ID uint64 `json:"id,string"`
}
```

## Configuración

El nodo y la secuencia comparten 22 bits. Más bits para nodos implican menos IDs por milisegundo:

| Bits de nodo | Nodos | IDs por milisegundo, por nodo |
| --- | --- | --- |
| 6 | 64 | 65.536 |
| 8 | 256 | 16.384 |
| **10 (por defecto)** | 1.024 | 4.096 |
| 12 | 4.096 | 1.024 |
| 16 | 65.536 | 64 |

```go
epoch := time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC)

node, err := snowid.NewNode(1, snowid.WithNodeBits(8), snowid.WithEpoch(epoch))
```

Usa la misma configuración en todas partes. Los IDs creados con un epoch o un tamaño de nodo distintos no se pueden comparar ni decodificar correctamente.

## Errores

Generar un ID nunca falla. Estos errores provienen de la configuración y de los datos de entrada:

| Error | Devuelto por | Causa |
| --- | --- | --- |
| `ErrInvalidNodeID` | `NewNode` | El ID de nodo es negativo o no cabe en los bits de nodo |
| `ErrInvalidNodeBits` | `NewNode` | El número de bits de nodo no está entre 6 y 16 |
| `ErrInvalidEpoch` | `NewNode` | El epoch es una fecha futura o de hace más de 139 años |
| `ErrBase62Empty` | `DecodeBase62` | La cadena está vacía |
| `ErrBase62Character` | `DecodeBase62` | Un carácter no es una letra ni un dígito |
| `ErrBase62Overflow` | `DecodeBase62` | El valor no cabe en un `uint64` |

Compruébalos con `errors.Is`.

## Rendimiento

| Método | Tiempo | Asignaciones |
| --- | --- | --- |
| `Generate` | 33 ns | 0 |
| `TryGenerate` | 34 ns | 0 |
| `AppendBase62` con `Generate` | 37 ns | 0 |
| `GenerateBase62` | 41 ns | 1 |
| `GenerateBatch`, 1.024 IDs | 310 ns | 0 |

<sub>Go 1.27.5 en un Apple M3 Pro, una goroutine.</sub>

La lectura del reloj supone unos 29 ns de cada llamada. Un lote solo lo lee una vez.

Las goroutines que comparten un nodo compiten por él. Con 8 goroutines generando 1.024 IDs cada una, un nodo compartido tardó 390 µs, y un nodo por goroutine, 89 µs. Si necesitas esa velocidad, asigna a cada goroutine su propio nodo y su propio ID de nodo.

Ejecuta `go test -bench .` para medir el rendimiento en tu propio hardware.

## Proyectos relacionados

SnowID está desarrollado por [Rixl](https://rixl.com), infraestructura multimedia para video, imágenes y feeds. El mismo formato de ID está disponible para [PostgreSQL](https://github.com/rixlhq/snowid-postgres) y [Rust](https://github.com/rixlhq/snowid-rust).

Más información: [referencia de la API](https://pkg.go.dev/github.com/rixlhq/snowid-go), [programa de ejemplo](https://github.com/rixlhq/snowid-go/blob/main/examples/main.go) y [registro de cambios](https://github.com/rixlhq/snowid-go/blob/main/CHANGELOG.md).

Publicado bajo la [licencia MIT](https://github.com/rixlhq/snowid-go/blob/main/LICENSE).

Este documento es una traducción y el [README en inglés](../../README.md) es la versión más actualizada.
