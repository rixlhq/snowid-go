<div align="center">
  <a href="https://github.com/rixlhq/snowid-go">
    <picture>
      <source media="(prefers-color-scheme: dark)" srcset="https://raw.githubusercontent.com/rixlhq/snowid-go/main/assets/snowid-icon-dark.svg">
      <img alt="SnowID ロゴ" src="../../assets/snowid-icon-light.svg" height="88">
    </picture>
  </a>
  <h1>Go 用 SnowID</h1>
  <p>外部依存のないロックフリーの Snowflake ID ジェネレーター。<br>時刻順にソートされる 64 ビット ID。デフォルトで最大 1,024 ノード間で一意です。</p>

<a href="https://rixl.com"><img alt="Made by Rixl" src="https://img.shields.io/badge/MADE%20BY%20RIXL-000000.svg?style=for-the-badge&logo=data%3Aimage%2Fsvg%2Bxml%3Bbase64%2CPHN2ZyB4bWxucz0iaHR0cDovL3d3dy53My5vcmcvMjAwMC9zdmciIHZpZXdCb3g9IjEgMSAzMCAzMCIgZmlsbD0iI2ZmZmZmZiI%2BPHBhdGggZmlsbC1ydWxlPSJldmVub2RkIiBkPSJNNCA0aDE0YTggOCAwIDAgMSAzIDE1LjRsNyA4LjZoLTcuNUwxNCAyMGgtMnEtMiAwLTIgMnY2SDR2LTZhOCA4IDAgMCAxIDgtOGg2YTIgMiAwIDAgMCAwLTRINFoiLz48L3N2Zz4%3D&labelColor=000000" height="28"></a>
<a href="https://github.com/rixlhq/snowid-go/releases/latest"><img alt="Latest release" src="https://img.shields.io/github/v/release/rixlhq/snowid-go?style=for-the-badge&label=release&labelColor=000000&color=336791" height="28"></a>
<a href="https://pkg.go.dev/github.com/rixlhq/snowid-go"><img alt="Go reference" src="https://img.shields.io/badge/go-reference-336791?style=for-the-badge&labelColor=000000" height="28"></a>
<a href="https://github.com/rixlhq/snowid-go/blob/main/LICENSE"><img alt="MIT license" src="https://img.shields.io/badge/license-MIT-336791?style=for-the-badge&labelColor=000000" height="28"></a>

<p>
  <a href="../../README.md">English</a> ·
  <a href="README.zh-CN.md">简体中文</a> ·
  <a href="README.pt-BR.md">Português</a> ·
  <a href="README.es.md">Español</a> ·
  <b>日本語</b> ·
  <a href="README.ko.md">한국어</a> ·
  <a href="README.ru.md">Русский</a> ·
  <a href="README.tr.md">Türkçe</a> ·
  <a href="README.fr.md">Français</a> ·
  <a href="README.de.md">Deutsch</a> ·
  <a href="README.id.md">Indonesia</a>
</p>

</div>

## クイックスタート

Go 1.27 以降が必要です。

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

`1` はノード ID です。同じノード ID を持つ 2 つのノードは同じ ID を生成する可能性があるため、同時に稼働するノードにはそれぞれ異なる番号を割り当ててください。

## ID の構造

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="https://raw.githubusercontent.com/rixlhq/snowid-go/main/assets/snowid-layout-dark.svg">
  <img alt="uint64 の 151819733950271234 は、42 ビットのタイムスタンプ、10 ビットのノード ID、12 ビットのシーケンスに分解されます。同じ ID を Base62 で表すと BDKpYLONVK です。" src="../../assets/snowid-layout-light.svg" width="720">
</picture>

タイムスタンプが先頭に来るため、ID は作成時刻の順にソートされます。各部分は ID から取り出せます。

```go
created := node.Time(id)

parts := node.Decompose(id)
fmt.Println(created, parts.NodeID, parts.Sequence)
```

タイムスタンプは 2024-01-01 UTC を起点とし、2163 年まで使えます。

## ノードの共有

ノードは並行に使っても安全で、ロックは不要です。プログラムの起動時に 1 つ作成し、goroutine 間で共有してください。

```go
var wg sync.WaitGroup

for range 10 {
	wg.Go(func() {
		fmt.Println(node.Generate())
	})
}

wg.Wait()
```

1 つのノードから生成される ID は、システムクロックが巻き戻った場合でも常に増加します。

## Base62

Base62 は、ID を URL や API 向けの短い英数字の文字列に変換します。

```go
text := node.GenerateBase62()

id, err := snowid.DecodeBase62(text)
```

文字列の長さは現時点では 10 文字ですが、2030 年に 11 文字になります。手元にある ID をエンコードするには `EncodeBase62` を使います。ヒープアロケーションを避けるには、自前のバッファーに追記します。

```go
buf := make([]byte, 0, snowid.MaxBase62Len)
buf = snowid.AppendBase62(buf, id)
```

## バッチ生成

大量の ID が必要な場合は、1 回の呼び出しでスライスをまとめて埋められます。

```go
ids := make([]uint64, 1024)
node.GenerateBatch(ids)
```

## 1 ミリ秒の上限に達したとき

デフォルトでは、1 つのノードが発行できる ID は 1 ミリ秒あたり 4,096 個です。それを超えると、`Generate` と `GenerateBatch` は待たずに次のミリ秒へ進みます。ID の一意性と順序は保たれますが、高負荷が続くと、タイムスタンプが現在時刻より先に進むことがあります。

それが許容できない場合は、`Try` 系のメソッドを使ってください。こちらは現在時刻より先に進むことはありません。

```go
id, ok := node.TryGenerate()
if !ok {
	fmt.Println("this millisecond is full, try again shortly")
}

ids := make([]uint64, 1024)
written := node.TryGenerateBatch(ids)
```

## ID の保存と送信

- **データベース:** 2093 年までは、PostgreSQL の `bigint` のような符号付き 64 ビットの列に ID が収まります。
- **JSON:** JavaScript はこれほど大きな数値を丸めるため、ID は文字列として送信してください。

```go
type User struct {
	ID uint64 `json:"id,string"`
}
```

## 設定

ノードとシーケンスで 22 ビットを分け合います。ノードのビット数を増やすと、1 ミリ秒あたりの ID 数は減ります。

| ノードビット数 | ノード数 | ID 数（1 ノード・1 ミリ秒あたり） |
| --- | --- | --- |
| 6 | 64 | 65,536 |
| 8 | 256 | 16,384 |
| **10 (デフォルト)** | 1,024 | 4,096 |
| 12 | 4,096 | 1,024 |
| 16 | 65,536 | 64 |

```go
epoch := time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC)

node, err := snowid.NewNode(1, snowid.WithNodeBits(8), snowid.WithEpoch(epoch))
```

どこでも同じ設定を使ってください。エポックやノードのビット数が異なる設定で生成した ID は、正しく比較することもデコードすることもできません。

## エラー

ID の生成自体が失敗することはありません。以下のエラーは、設定や入力が原因で発生します。

| エラー | 返す関数 | 原因 |
| --- | --- | --- |
| `ErrInvalidNodeID` | `NewNode` | ノード ID が負の値か、ノードビット数に収まらない |
| `ErrInvalidNodeBits` | `NewNode` | ノードビット数が 6 から 16 の範囲にない |
| `ErrInvalidEpoch` | `NewNode` | エポックが未来か、139 年より前 |
| `ErrBase62Empty` | `DecodeBase62` | 文字列が空 |
| `ErrBase62Character` | `DecodeBase62` | 英数字以外の文字が含まれている |
| `ErrBase62Overflow` | `DecodeBase62` | 値が `uint64` に収まらない |

`errors.Is` で判定します。

## パフォーマンス

| メソッド | 所要時間 | アロケーション数 |
| --- | --- | --- |
| `Generate` | 33 ns | 0 |
| `TryGenerate` | 34 ns | 0 |
| `AppendBase62` + `Generate` | 37 ns | 0 |
| `GenerateBase62` | 41 ns | 1 |
| `GenerateBatch`、1,024 個の ID | 310 ns | 0 |

<sub>Go 1.27.5、Apple M3 Pro、1 goroutine で計測。</sub>

各呼び出しの時間のうち約 29 ns は、クロックの読み取りが占めます。バッチではクロックを 1 回しか読み取りません。

ノードを複数の goroutine で共有すると、競合が発生します。8 つの goroutine がそれぞれ 1,024 個の ID を生成した場合、共有ノード 1 つでは 390 µs、goroutine ごとのノードでは 89 µs かかりました。その速度が必要なら、goroutine ごとに専用のノードとノード ID を割り当ててください。

手元のハードウェアで計測するには、`go test -bench .` を実行します。

## 関連プロジェクト

SnowID は、動画・画像・フィード向けのメディアインフラを手がける [Rixl](https://rixl.com) が開発しています。同じ ID 形式は [PostgreSQL](https://github.com/rixlhq/snowid-postgres) と [Rust](https://github.com/rixlhq/snowid-rust) でも利用できます。

その他: [API リファレンス](https://pkg.go.dev/github.com/rixlhq/snowid-go)、[サンプルプログラム](https://github.com/rixlhq/snowid-go/blob/main/examples/main.go)、[変更履歴](https://github.com/rixlhq/snowid-go/blob/main/CHANGELOG.md)。

[MIT License](https://github.com/rixlhq/snowid-go/blob/main/LICENSE) のもとで公開されています。

この README は翻訳版であり、最新版は [English README](../../README.md) です。
