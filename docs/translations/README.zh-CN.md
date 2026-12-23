<div align="center">
  <a href="https://github.com/rixlhq/snowid-go">
    <picture>
      <source media="(prefers-color-scheme: dark)" srcset="https://raw.githubusercontent.com/rixlhq/snowid-go/main/assets/snowid-icon-dark.svg">
      <img alt="SnowID 徽标" src="../../assets/snowid-icon-light.svg" height="88">
    </picture>
  </a>
  <h1>Go 版 SnowID</h1>
  <p>无锁、零依赖的 Snowflake ID 生成器。<br>时间有序的 64 位 ID，默认在最多 1,024 个节点间保持唯一。</p>

<a href="https://rixl.com"><img alt="Made by Rixl" src="https://img.shields.io/badge/MADE%20BY%20RIXL-000000.svg?style=for-the-badge&logo=data%3Aimage%2Fsvg%2Bxml%3Bbase64%2CPHN2ZyB4bWxucz0iaHR0cDovL3d3dy53My5vcmcvMjAwMC9zdmciIHZpZXdCb3g9IjEgMSAzMCAzMCIgZmlsbD0iI2ZmZmZmZiI%2BPHBhdGggZmlsbC1ydWxlPSJldmVub2RkIiBkPSJNNCA0aDE0YTggOCAwIDAgMSAzIDE1LjRsNyA4LjZoLTcuNUwxNCAyMGgtMnEtMiAwLTIgMnY2SDR2LTZhOCA4IDAgMCAxIDgtOGg2YTIgMiAwIDAgMCAwLTRINFoiLz48L3N2Zz4%3D&labelColor=000000" height="28"></a>
<a href="https://github.com/rixlhq/snowid-go/releases/latest"><img alt="Latest release" src="https://img.shields.io/github/v/release/rixlhq/snowid-go?style=for-the-badge&label=release&labelColor=000000&color=336791" height="28"></a>
<a href="https://pkg.go.dev/github.com/rixlhq/snowid-go"><img alt="Go reference" src="https://img.shields.io/badge/go-reference-336791?style=for-the-badge&labelColor=000000" height="28"></a>
<a href="https://github.com/rixlhq/snowid-go/blob/main/LICENSE"><img alt="MIT license" src="https://img.shields.io/badge/license-MIT-336791?style=for-the-badge&labelColor=000000" height="28"></a>

<p>
  <a href="../../README.md">English</a> ·
  <b>简体中文</b> ·
  <a href="README.pt-BR.md">Português</a> ·
  <a href="README.es.md">Español</a> ·
  <a href="README.ja.md">日本語</a> ·
  <a href="README.ko.md">한국어</a> ·
  <a href="README.ru.md">Русский</a> ·
  <a href="README.tr.md">Türkçe</a> ·
  <a href="README.fr.md">Français</a> ·
  <a href="README.de.md">Deutsch</a> ·
  <a href="README.id.md">Indonesia</a>
</p>

</div>

## 快速开始

需要 Go 1.27 或更高版本。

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

这里的 `1` 是节点 ID。请给同时运行的每个节点分配不同的编号，因为节点 ID 相同的两个节点可能生成重复的 ID。

## ID 的构成

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="https://raw.githubusercontent.com/rixlhq/snowid-go/main/assets/snowid-layout-dark.svg">
  <img alt="uint64 类型的 151819733950271234 拆分为 42 位时间戳、10 位节点 ID 和 12 位序列号。同一个 ID 用 Base62 表示为 BDKpYLONVK。" src="../../assets/snowid-layout-light.svg" width="720">
</picture>

时间戳排在前面，因此 ID 会按创建时间排序。你可以从 ID 中解析出各个部分：

```go
created := node.Time(id)

parts := node.Decompose(id)
fmt.Println(created, parts.NodeID, parts.Sequence)
```

时间戳从 2024-01-01 UTC 起算，可用到 2163 年。

## 共享节点

节点是并发安全的，无需加锁。在程序启动时创建一个节点，并在多个 goroutine 之间共享：

```go
var wg sync.WaitGroup

for range 10 {
	wg.Go(func() {
		fmt.Println(node.Generate())
	})
}

wg.Wait()
```

同一个节点产生的 ID 始终保持递增，即使系统时钟回拨也一样。

## Base62

Base62 会把 ID 转换成一串由字母和数字组成的短字符串，便于用在 URL 和 API 中：

```go
text := node.GenerateBase62()

id, err := snowid.DecodeBase62(text)
```

目前字符串长度为 10 个字符，到 2030 年会增长到 11 个。要编码已有的 ID，请使用 `EncodeBase62`。如需避免堆分配，可以追加到自己的缓冲区中：

```go
buf := make([]byte, 0, snowid.MaxBase62Len)
buf = snowid.AppendBase62(buf, id)
```

## 批量生成

需要大量 ID 时，一次调用即可填满整个切片：

```go
ids := make([]uint64, 1024)
node.GenerateBatch(ids)
```

## 一毫秒内的 ID 用完时

默认情况下，每个节点每毫秒有 4,096 个可用 ID。用完后，`Generate` 和 `GenerateBatch` 不会等待，而是直接进入下一毫秒。ID 仍然唯一且有序，但在持续高负载下，它们的时间戳可能会超前于系统时钟。

如果无法接受这一点，请使用 `Try` 系列方法。它们绝不会超前于系统时钟：

```go
id, ok := node.TryGenerate()
if !ok {
	fmt.Println("this millisecond is full, try again shortly")
}

ids := make([]uint64, 1024)
written := node.TryGenerateBatch(ids)
```

## 存储和传输 ID

- **数据库：** 在 2093 年之前，ID 都能存入有符号 64 位列（例如 PostgreSQL 的 `bigint`）。
- **JSON：** JavaScript 会对这么大的数字做舍入，因此请以字符串形式传输 ID：

```go
type User struct {
	ID uint64 `json:"id,string"`
}
```

## 配置

节点和序列号共用 22 位。分配给节点的位越多，每毫秒可生成的 ID 就越少：

| 节点位数 | 节点数 | 每节点每毫秒 ID 数 |
| --- | --- | --- |
| 6 | 64 | 65,536 |
| 8 | 256 | 16,384 |
| **10（默认）** | 1,024 | 4,096 |
| 12 | 4,096 | 1,024 |
| 16 | 65,536 | 64 |

```go
epoch := time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC)

node, err := snowid.NewNode(1, snowid.WithNodeBits(8), snowid.WithEpoch(epoch))
```

请在各处使用相同的配置。使用不同 epoch 或节点位数生成的 ID 无法正确比较或解码。

## 错误

生成 ID 永远不会失败。下面这些错误来自配置和输入：

| 错误 | 返回该错误的函数 | 原因 |
| --- | --- | --- |
| `ErrInvalidNodeID` | `NewNode` | 节点 ID 为负数，或超出节点位数所能表示的范围 |
| `ErrInvalidNodeBits` | `NewNode` | 节点位数不在 6 到 16 之间 |
| `ErrInvalidEpoch` | `NewNode` | epoch 在未来，或距今超过 139 年 |
| `ErrBase62Empty` | `DecodeBase62` | 字符串为空 |
| `ErrBase62Character` | `DecodeBase62` | 包含字母和数字以外的字符 |
| `ErrBase62Overflow` | `DecodeBase62` | 数值超出 `uint64` 的范围 |

请使用 `errors.Is` 判断这些错误。

## 性能

| 方法 | 耗时 | 分配次数 |
| --- | --- | --- |
| `Generate` | 33 ns | 0 |
| `TryGenerate` | 34 ns | 0 |
| `AppendBase62` 配合 `Generate` | 37 ns | 0 |
| `GenerateBase62` | 41 ns | 1 |
| `GenerateBatch`（1,024 个 ID） | 310 ns | 0 |

<sub>Go 1.27.5，Apple M3 Pro，单个 goroutine。</sub>

每次调用的耗时中，读取时钟约占 29 ns。批量生成只需读取一次时钟。

多个 goroutine 共享一个节点时会相互争用。8 个 goroutine 各生成 1,024 个 ID 时，共享一个节点耗时 390 µs，而每个 goroutine 各用一个节点耗时 89 µs。如果需要达到这样的速度，请为每个 goroutine 分配独立的节点和节点 ID。

运行 `go test -bench .` 可以测试在你自己硬件上的性能。

## 相关项目

SnowID 由 [Rixl](https://rixl.com) 开发，Rixl 是面向视频、图片和信息流的媒体基础设施。同样的 ID 格式也有 [PostgreSQL](https://github.com/rixlhq/snowid-postgres) 和 [Rust](https://github.com/rixlhq/snowid-rust) 版本。

更多信息：[API 参考](https://pkg.go.dev/github.com/rixlhq/snowid-go)、[示例程序](https://github.com/rixlhq/snowid-go/blob/main/examples/main.go)和[更新日志](https://github.com/rixlhq/snowid-go/blob/main/CHANGELOG.md)。

基于 [MIT 许可证](https://github.com/rixlhq/snowid-go/blob/main/LICENSE)发布。

本文档是翻译版本，最新内容请以[英文 README](../../README.md) 为准。
