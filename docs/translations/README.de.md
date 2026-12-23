<div align="center">
  <a href="https://github.com/rixlhq/snowid-go">
    <picture>
      <source media="(prefers-color-scheme: dark)" srcset="https://raw.githubusercontent.com/rixlhq/snowid-go/main/assets/snowid-icon-dark.svg">
      <img alt="SnowID-Logo" src="../../assets/snowid-icon-light.svg" height="88">
    </picture>
  </a>
  <h1>SnowID für Go</h1>
  <p>Ein lock-freier Snowflake-ID-Generator ohne Abhängigkeiten.<br>Zeitsortierte 64-Bit-IDs, standardmäßig eindeutig über bis zu 1.024 Knoten hinweg.</p>

<a href="https://rixl.com"><img alt="Made by Rixl" src="https://img.shields.io/badge/MADE%20BY%20RIXL-000000.svg?style=for-the-badge&logo=data%3Aimage%2Fsvg%2Bxml%3Bbase64%2CPHN2ZyB4bWxucz0iaHR0cDovL3d3dy53My5vcmcvMjAwMC9zdmciIHZpZXdCb3g9IjEgMSAzMCAzMCIgZmlsbD0iI2ZmZmZmZiI%2BPHBhdGggZmlsbC1ydWxlPSJldmVub2RkIiBkPSJNNCA0aDE0YTggOCAwIDAgMSAzIDE1LjRsNyA4LjZoLTcuNUwxNCAyMGgtMnEtMiAwLTIgMnY2SDR2LTZhOCA4IDAgMCAxIDgtOGg2YTIgMiAwIDAgMCAwLTRINFoiLz48L3N2Zz4%3D&labelColor=000000" height="28"></a>
<a href="https://github.com/rixlhq/snowid-go/releases/latest"><img alt="Latest release" src="https://img.shields.io/github/v/release/rixlhq/snowid-go?style=for-the-badge&label=release&labelColor=000000&color=336791" height="28"></a>
<a href="https://pkg.go.dev/github.com/rixlhq/snowid-go"><img alt="Go reference" src="https://img.shields.io/badge/go-reference-336791?style=for-the-badge&labelColor=000000" height="28"></a>
<a href="https://github.com/rixlhq/snowid-go/blob/main/LICENSE"><img alt="MIT license" src="https://img.shields.io/badge/license-MIT-336791?style=for-the-badge&labelColor=000000" height="28"></a>

<p>
  <a href="../../README.md">English</a> ·
  <a href="README.zh-CN.md">简体中文</a> ·
  <a href="README.pt-BR.md">Português</a> ·
  <a href="README.es.md">Español</a> ·
  <a href="README.ja.md">日本語</a> ·
  <a href="README.ko.md">한국어</a> ·
  <a href="README.ru.md">Русский</a> ·
  <a href="README.tr.md">Türkçe</a> ·
  <a href="README.fr.md">Français</a> ·
  <b>Deutsch</b> ·
  <a href="README.id.md">Indonesia</a>
</p>

</div>

## Schnellstart

Erfordert Go 1.27 oder neuer.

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

Die `1` ist die Knoten-ID. Gib jedem Knoten, der gleichzeitig läuft, eine eigene Nummer, denn zwei Knoten mit derselben Knoten-ID können dieselben IDs erzeugen.

## Was eine ID enthält

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="https://raw.githubusercontent.com/rixlhq/snowid-go/main/assets/snowid-layout-dark.svg">
  <img alt="Der uint64 151819733950271234 besteht aus einem 42-Bit-Zeitstempel, einer 10-Bit-Knoten-ID und einer 12-Bit-Sequenz. In Base62 ist dieselbe ID BDKpYLONVK." src="../../assets/snowid-layout-light.svg" width="720">
</picture>

Der Zeitstempel steht vorne, sodass sich IDs nach Erstellungszeitpunkt sortieren. Du kannst jeden Teil wieder auslesen:

```go
created := node.Time(id)

parts := node.Decompose(id)
fmt.Println(created, parts.NodeID, parts.Sequence)
```

Zeitstempel zählen ab 2024-01-01 UTC und reichen bis 2163.

## Einen Knoten gemeinsam nutzen

Ein Knoten ist sicher für die nebenläufige Nutzung und kommt ohne Locks aus. Erstelle einen beim Start deines Programms und nutze ihn in deinen Goroutinen gemeinsam:

```go
var wg sync.WaitGroup

for range 10 {
	wg.Go(func() {
		fmt.Println(node.Generate())
	})
}

wg.Wait()
```

IDs eines einzelnen Knotens steigen immer an, selbst wenn die Systemuhr zurückspringt.

## Base62

Base62 wandelt eine ID für URLs und APIs in einen kurzen String aus Buchstaben und Ziffern um:

```go
text := node.GenerateBase62()

id, err := snowid.DecodeBase62(text)
```

Die Strings sind heute 10 Zeichen lang, 2030 wachsen sie auf 11. Um eine bereits vorhandene ID zu kodieren, verwende `EncodeBase62`. Um die Heap-Allokation zu vermeiden, hänge sie an einen eigenen Puffer an:

```go
buf := make([]byte, 0, snowid.MaxBase62Len)
buf = snowid.AppendBase62(buf, id)
```

## Batches

Fülle ein Slice mit einem einzigen Aufruf, wenn du viele IDs brauchst:

```go
ids := make([]uint64, 1024)
node.GenerateBatch(ids)
```

## Wenn eine Millisekunde voll ist

Standardmäßig stehen einem Knoten pro Millisekunde 4.096 IDs zur Verfügung. Sind sie aufgebraucht, wechseln `Generate` und `GenerateBatch` ohne zu warten zur nächsten Millisekunde. Die IDs bleiben eindeutig und sortiert, aber unter anhaltender Last können ihre Zeitstempel der Uhr vorauseilen.

Wenn das nicht akzeptabel ist, verwende die `Try`-Methoden. Damit eilen Zeitstempel nie voraus:

```go
id, ok := node.TryGenerate()
if !ok {
	fmt.Println("this millisecond is full, try again shortly")
}

ids := make([]uint64, 1024)
written := node.TryGenerateBatch(ids)
```

## IDs speichern und senden

- **Datenbanken:** IDs passen bis 2093 in eine vorzeichenbehaftete 64-Bit-Spalte wie `bigint` in PostgreSQL.
- **JSON:** JavaScript rundet Zahlen dieser Größe, übertrage IDs daher als Strings:

```go
type User struct {
	ID uint64 `json:"id,string"`
}
```

## Konfiguration

Knoten und Sequenz teilen sich 22 Bit. Mehr Bits für Knoten bedeuten weniger IDs pro Millisekunde:

| Knoten-Bits | Knoten | IDs pro Millisekunde und Knoten |
| --- | --- | --- |
| 6 | 64 | 65.536 |
| 8 | 256 | 16.384 |
| **10 (Standard)** | 1.024 | 4.096 |
| 12 | 4.096 | 1.024 |
| 16 | 65.536 | 64 |

```go
epoch := time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC)

node, err := snowid.NewNode(1, snowid.WithNodeBits(8), snowid.WithEpoch(epoch))
```

Verwende überall dieselbe Konfiguration. IDs, die mit einer anderen Epoche oder Anzahl von Knoten-Bits erzeugt wurden, lassen sich nicht korrekt vergleichen oder dekodieren.

## Fehler

Das Erzeugen einer ID schlägt nie fehl. Diese Fehler entstehen durch Einstellungen und Eingaben:

| Fehler | Zurückgegeben von | Ursache |
| --- | --- | --- |
| `ErrInvalidNodeID` | `NewNode` | Die Knoten-ID ist negativ oder passt nicht in die Knoten-Bits |
| `ErrInvalidNodeBits` | `NewNode` | Die Anzahl der Knoten-Bits liegt nicht zwischen 6 und 16 |
| `ErrInvalidEpoch` | `NewNode` | Die Epoche liegt in der Zukunft oder mehr als 139 Jahre zurück |
| `ErrBase62Empty` | `DecodeBase62` | Der String ist leer |
| `ErrBase62Character` | `DecodeBase62` | Ein Zeichen ist weder Buchstabe noch Ziffer |
| `ErrBase62Overflow` | `DecodeBase62` | Der Wert passt nicht in ein `uint64` |

Prüfe mit `errors.Is` auf diese Fehler.

## Performance

| Methode | Zeit | Allokationen |
| --- | --- | --- |
| `Generate` | 33 ns | 0 |
| `TryGenerate` | 34 ns | 0 |
| `AppendBase62` mit `Generate` | 37 ns | 0 |
| `GenerateBase62` | 41 ns | 1 |
| `GenerateBatch`, 1.024 IDs | 310 ns | 0 |

<sub>Go 1.27.5 auf einem Apple M3 Pro, eine Goroutine.</sub>

Von jedem Aufruf entfallen etwa 29 ns auf das Auslesen der Uhr. Ein Batch liest sie nur einmal.

Goroutinen, die sich einen Knoten teilen, konkurrieren um ihn. Bei 8 Goroutinen, die jeweils 1.024 IDs erzeugen, brauchte ein gemeinsam genutzter Knoten 390 µs; mit einem Knoten pro Goroutine waren es 89 µs. Wenn du diese Geschwindigkeit brauchst, gib jeder Goroutine einen eigenen Knoten und eine eigene Knoten-ID.

Mit `go test -bench .` misst du die Werte auf deiner eigenen Hardware.

## Verwandte Projekte

SnowID wird von [Rixl](https://rixl.com) entwickelt, einer Medieninfrastruktur für Videos, Bilder und Feeds. Dasselbe ID-Format gibt es auch für [PostgreSQL](https://github.com/rixlhq/snowid-postgres) und [Rust](https://github.com/rixlhq/snowid-rust).

Mehr: [API-Referenz](https://pkg.go.dev/github.com/rixlhq/snowid-go), [Beispielprogramm](https://github.com/rixlhq/snowid-go/blob/main/examples/main.go) und [Changelog](https://github.com/rixlhq/snowid-go/blob/main/CHANGELOG.md).

Veröffentlicht unter der [MIT-Lizenz](https://github.com/rixlhq/snowid-go/blob/main/LICENSE).

Dies ist eine Übersetzung; die [englische README](../../README.md) ist die aktuellste Version.
