<div align="center">
  <a href="https://github.com/rixlhq/snowid-go">
    <picture>
      <source media="(prefers-color-scheme: dark)" srcset="https://raw.githubusercontent.com/rixlhq/snowid-go/main/assets/snowid-icon-dark.svg">
      <img alt="SnowID logo" src="assets/snowid-icon-light.svg" height="88">
    </picture>
  </a>
  <h1>SnowID for Go</h1>
  <p>A lock-free Snowflake ID generator with no dependencies.<br>Time-sorted 64-bit IDs, unique across up to 1,024 nodes by default.</p>

<a href="https://rixl.com"><img alt="Made by Rixl" src="https://img.shields.io/badge/MADE%20BY%20RIXL-000000.svg?style=for-the-badge&logo=data%3Aimage%2Fsvg%2Bxml%3Bbase64%2CPHN2ZyB4bWxucz0iaHR0cDovL3d3dy53My5vcmcvMjAwMC9zdmciIHZpZXdCb3g9IjEgMSAzMCAzMCIgZmlsbD0iI2ZmZmZmZiI%2BPHBhdGggZmlsbC1ydWxlPSJldmVub2RkIiBkPSJNNCA0aDE0YTggOCAwIDAgMSAzIDE1LjRsNyA4LjZoLTcuNUwxNCAyMGgtMnEtMiAwLTIgMnY2SDR2LTZhOCA4IDAgMCAxIDgtOGg2YTIgMiAwIDAgMCAwLTRINFoiLz48L3N2Zz4%3D&labelColor=000000" height="28"></a>
<a href="https://github.com/rixlhq/snowid-go/releases/latest"><img alt="Latest release" src="https://img.shields.io/github/v/release/rixlhq/snowid-go?style=for-the-badge&label=release&labelColor=000000&color=336791" height="28"></a>
<a href="https://pkg.go.dev/github.com/rixlhq/snowid-go"><img alt="Go reference" src="https://img.shields.io/badge/go-reference-336791?style=for-the-badge&labelColor=000000" height="28"></a>
<a href="https://github.com/rixlhq/snowid-go/blob/main/LICENSE"><img alt="MIT license" src="https://img.shields.io/badge/license-MIT-336791?style=for-the-badge&labelColor=000000" height="28"></a>

<p>
  <b>English</b> ·
  <a href="docs/translations/README.zh-CN.md">简体中文</a> ·
  <a href="docs/translations/README.pt-BR.md">Português</a> ·
  <a href="docs/translations/README.es.md">Español</a> ·
  <a href="docs/translations/README.ja.md">日本語</a> ·
  <a href="docs/translations/README.ko.md">한국어</a> ·
  <a href="docs/translations/README.ru.md">Русский</a> ·
  <a href="docs/translations/README.tr.md">Türkçe</a> ·
  <a href="docs/translations/README.fr.md">Français</a> ·
  <a href="docs/translations/README.de.md">Deutsch</a> ·
  <a href="docs/translations/README.id.md">Indonesia</a>
</p>

</div>

## Quick start

Requires Go 1.27 or newer.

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

The `1` is the node ID. Give every node that runs at the same time its own number, because two nodes with the same node ID can produce the same IDs.

## What's in an ID

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="https://raw.githubusercontent.com/rixlhq/snowid-go/main/assets/snowid-layout-dark.svg">
  <img alt="The uint64 151819733950271234 splits into a 42-bit timestamp, a 10-bit node ID and a 12-bit sequence. In Base62 the same ID is BDKpYLONVK." src="assets/snowid-layout-light.svg" width="720">
</picture>

The timestamp comes first, so IDs sort by creation time. You can read each part back:

```go
created := node.Time(id)

parts := node.Decompose(id)
fmt.Println(created, parts.NodeID, parts.Sequence)
```

Timestamps count from 2024-01-01 UTC and last until 2163.

## Sharing a node

A node is safe for concurrent use and needs no lock. Create one when your program starts and share it between goroutines:

```go
var wg sync.WaitGroup

for range 10 {
	wg.Go(func() {
		fmt.Println(node.Generate())
	})
}

wg.Wait()
```

IDs from one node always increase, even when the system clock goes back.

## Base62

Base62 turns an ID into a short string of letters and digits for URLs and APIs:

```go
text := node.GenerateBase62()

id, err := snowid.DecodeBase62(text)
```

Strings are 10 characters long today and grow to 11 in 2030. To encode an ID you already have, use `EncodeBase62`. To skip the heap allocation, append to a buffer of your own:

```go
buf := make([]byte, 0, snowid.MaxBase62Len)
buf = snowid.AppendBase62(buf, id)
```

## Batches

Fill a slice in one call when you need many IDs:

```go
ids := make([]uint64, 1024)
node.GenerateBatch(ids)
```

## When a millisecond is full

By default, a node has 4,096 IDs for each millisecond. After that, `Generate` and `GenerateBatch` move on to the next millisecond without waiting. IDs stay unique and in order, but under sustained load their timestamps can run ahead of the clock.

If that isn't acceptable, use the `Try` methods. They never run ahead:

```go
id, ok := node.TryGenerate()
if !ok {
	fmt.Println("this millisecond is full, try again shortly")
}

ids := make([]uint64, 1024)
written := node.TryGenerateBatch(ids)
```

## Storing and sending IDs

- **Databases:** IDs fit in a signed 64-bit column, such as PostgreSQL's `bigint`, until 2093.
- **JSON:** JavaScript rounds numbers this large, so send IDs as strings:

```go
type User struct {
	ID uint64 `json:"id,string"`
}
```

## Configuration

Node and sequence share 22 bits. More bits for nodes means fewer IDs per millisecond:

| Node bits | Nodes | IDs per millisecond, per node |
| --- | --- | --- |
| 6 | 64 | 65,536 |
| 8 | 256 | 16,384 |
| **10 (default)** | 1,024 | 4,096 |
| 12 | 4,096 | 1,024 |
| 16 | 65,536 | 64 |

```go
epoch := time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC)

node, err := snowid.NewNode(1, snowid.WithNodeBits(8), snowid.WithEpoch(epoch))
```

Use the same configuration everywhere. IDs made with a different epoch or node size can't be compared or decoded correctly.

## Errors

Generating an ID never fails. These errors come from settings and input:

| Error | Returned by | Cause |
| --- | --- | --- |
| `ErrInvalidNodeID` | `NewNode` | The node ID is negative or doesn't fit in the node bits |
| `ErrInvalidNodeBits` | `NewNode` | The number of node bits isn't between 6 and 16 |
| `ErrInvalidEpoch` | `NewNode` | The epoch is in the future or more than 139 years ago |
| `ErrBase62Empty` | `DecodeBase62` | The string is empty |
| `ErrBase62Character` | `DecodeBase62` | A character isn't a letter or digit |
| `ErrBase62Overflow` | `DecodeBase62` | The value doesn't fit in a `uint64` |

Check for them with `errors.Is`.

## Performance

| Method | Time | Allocations |
| --- | --- | --- |
| `Generate` | 33 ns | 0 |
| `TryGenerate` | 34 ns | 0 |
| `AppendBase62` with `Generate` | 37 ns | 0 |
| `GenerateBase62` | 41 ns | 1 |
| `GenerateBatch`, 1,024 IDs | 310 ns | 0 |

<sub>Go 1.27.5 on an Apple M3 Pro, one goroutine.</sub>

Reading the clock takes about 29 ns of each call. A batch reads it only once.

Goroutines sharing a node compete for it. With 8 goroutines making 1,024 IDs each, one shared node took 390 µs, and a node per goroutine took 89 µs. If you need that speed, give each goroutine its own node and node ID.

Run `go test -bench .` to measure your own hardware.

## Related projects

SnowID is built by [Rixl](https://rixl.com), media infrastructure for video, images and feeds. The same ID format is available for [PostgreSQL](https://github.com/rixlhq/snowid-postgres) and [Rust](https://github.com/rixlhq/snowid-rust).

More: [API reference](https://pkg.go.dev/github.com/rixlhq/snowid-go), [example program](https://github.com/rixlhq/snowid-go/blob/main/examples/main.go) and [changelog](https://github.com/rixlhq/snowid-go/blob/main/CHANGELOG.md).

Released under the [MIT License](https://github.com/rixlhq/snowid-go/blob/main/LICENSE).
