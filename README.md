<div align="center">
  <a href="https://github.com/rixlhq/snowid-go">
    <picture>
      <source media="(prefers-color-scheme: dark)" srcset="https://raw.githubusercontent.com/rixlhq/snowid-go/main/assets/snowid-icon-dark.svg">
      <img alt="SnowID logo" src="assets/snowid-icon-light.svg" height="88">
    </picture>
  </a>
  <h1>SnowID for Go</h1>
  <p>A Snowflake ID generator with no dependencies.<br>Time-sorted 64-bit IDs, unique across up to 1,024 machines.</p>

<a href="https://rixl.com"><img alt="Made by Rixl" src="https://img.shields.io/badge/MADE%20BY%20RIXL-000000.svg?style=for-the-badge&logo=data%3Aimage%2Fsvg%2Bxml%3Bbase64%2CPHN2ZyB4bWxucz0iaHR0cDovL3d3dy53My5vcmcvMjAwMC9zdmciIHZpZXdCb3g9IjEgMSAzMCAzMCIgZmlsbD0iI2ZmZmZmZiI%2BPHBhdGggZmlsbC1ydWxlPSJldmVub2RkIiBkPSJNNCA0aDE0YTggOCAwIDAgMSAzIDE1LjRsNyA4LjZoLTcuNUwxNCAyMGgtMnEtMiAwLTIgMnY2SDR2LTZhOCA4IDAgMCAxIDgtOGg2YTIgMiAwIDAgMCAwLTRINFoiLz48L3N2Zz4%3D&labelColor=000000" height="28"></a>
<a href="https://github.com/rixlhq/snowid-go/releases/latest"><img alt="Latest release" src="https://img.shields.io/github/v/release/rixlhq/snowid-go?style=for-the-badge&label=release&labelColor=000000&color=336791" height="28"></a>
<a href="https://pkg.go.dev/github.com/rixlhq/snowid-go"><img alt="Go reference" src="https://img.shields.io/badge/go-reference-336791?style=for-the-badge&labelColor=000000" height="28"></a>
<a href="https://github.com/rixlhq/snowid-go/blob/main/LICENSE"><img alt="MIT license" src="https://img.shields.io/badge/license-MIT-336791?style=for-the-badge&labelColor=000000" height="28"></a>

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

	id, err := node.Generate()
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println(id)
}
```

The `1` is the machine ID, from 0 to 1023. Give every node that runs at the same time its own number, because two nodes with the same machine ID can produce the same IDs.

## What's in an ID

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="https://raw.githubusercontent.com/rixlhq/snowid-go/main/assets/snowid-layout-dark.svg">
  <img alt="The uint64 151819733950271234 splits into a 42-bit timestamp, a 10-bit machine ID and a 12-bit sequence. In Base62 the same ID is BDKpYLONVK." src="assets/snowid-layout-light.svg" width="720">
</picture>

The timestamp comes first, so IDs sort by creation time. You can read each part back:

```go
created := node.Time(id)

parts := node.Decompose(id)
fmt.Println(created, parts.MachineID, parts.Sequence)
```

## Goroutines

A node is safe for concurrent use. Create one when your program starts and share it:

```go
var wg sync.WaitGroup

for range 10 {
	wg.Go(func() {
		id, err := node.Generate()
		if err != nil {
			log.Print(err)
			return
		}

		fmt.Println(id)
	})
}

wg.Wait()
```

A node can make 4,096 IDs per millisecond, or about 4 million per second. After that, `Generate` waits for the next millisecond. It doesn't allocate memory.

## Storing and sending IDs

- **Databases:** IDs fit in a signed 64-bit column, such as PostgreSQL's `bigint`, until 2093.
- **JSON:** JavaScript rounds numbers this large, so send IDs as strings:

```go
type User struct {
	ID uint64 `json:"id,string"`
}
```

## Custom epoch

Timestamps count from 2024-01-01 UTC and last until 2163. To count from another date, pass your own epoch:

```go
epoch := time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC)
node, err := snowid.NewNodeWithEpoch(1, epoch)
```

Use the same epoch everywhere. IDs made with different epochs can't be compared, and `Time` returns the wrong date for them.

## Errors

| Error | Returned by | Cause |
| --- | --- | --- |
| `ErrMachineIDTooLarge` | `NewNode`, `NewNodeWithEpoch` | The machine ID isn't between 0 and 1023 |
| `ErrInvalidEpoch` | `NewNodeWithEpoch` | The epoch is in the future |
| `ErrTimeMovedBackwards` | `Generate` | The system clock went back by more than 5 ms |

If the clock goes back by 5 ms or less, the node carries on from its last timestamp and IDs stay in order.

## Related projects

SnowID is built by [Rixl](https://rixl.com), media infrastructure for video, images and feeds. The same ID format is available for [PostgreSQL](https://github.com/rixlhq/snowid-postgres) and [Rust](https://github.com/rixlhq/snowid-rust).

More: [API reference](https://pkg.go.dev/github.com/rixlhq/snowid-go), [example program](https://github.com/rixlhq/snowid-go/blob/main/examples/main.go) and [changelog](https://github.com/rixlhq/snowid-go/blob/main/CHANGELOG.md).

Released under the [MIT License](https://github.com/rixlhq/snowid-go/blob/main/LICENSE).
