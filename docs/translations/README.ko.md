<div align="center">
  <a href="https://github.com/rixlhq/snowid-go">
    <picture>
      <source media="(prefers-color-scheme: dark)" srcset="https://raw.githubusercontent.com/rixlhq/snowid-go/main/assets/snowid-icon-dark.svg">
      <img alt="SnowID 로고" src="../../assets/snowid-icon-light.svg" height="88">
    </picture>
  </a>
  <h1>Go용 SnowID</h1>
  <p>의존성이 없는 락 프리(lock-free) Snowflake ID 생성기.<br>시간순으로 정렬되며 기본 설정에서 최대 1,024개 노드에 걸쳐 고유한 64비트 ID.</p>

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
  <b>한국어</b> ·
  <a href="README.ru.md">Русский</a> ·
  <a href="README.tr.md">Türkçe</a> ·
  <a href="README.fr.md">Français</a> ·
  <a href="README.de.md">Deutsch</a> ·
  <a href="README.id.md">Indonesia</a>
</p>

</div>

## 빠른 시작

Go 1.27 이상이 필요합니다.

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

`1`은 노드 ID입니다. 동시에 실행되는 노드에는 각각 다른 번호를 지정하세요. 노드 ID가 같은 두 노드는 동일한 ID를 생성할 수 있기 때문입니다.

## ID의 구성

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="https://raw.githubusercontent.com/rixlhq/snowid-go/main/assets/snowid-layout-dark.svg">
  <img alt="uint64 151819733950271234가 42비트 타임스탬프, 10비트 노드 ID, 12비트 시퀀스로 나뉩니다. Base62로 표현하면 같은 ID는 BDKpYLONVK입니다." src="../../assets/snowid-layout-light.svg" width="720">
</picture>

타임스탬프가 맨 앞에 오므로 ID는 생성 시간순으로 정렬됩니다. 각 부분을 다시 추출할 수 있습니다.

```go
created := node.Time(id)

parts := node.Decompose(id)
fmt.Println(created, parts.NodeID, parts.Sequence)
```

타임스탬프는 2024-01-01 UTC부터 계산되며 2163년까지 사용할 수 있습니다.

## 노드 공유

노드는 동시에 사용해도 안전하며 락이 필요 없습니다. 프로그램을 시작할 때 하나를 만들어 고루틴끼리 공유하세요.

```go
var wg sync.WaitGroup

for range 10 {
	wg.Go(func() {
		fmt.Println(node.Generate())
	})
}

wg.Wait()
```

한 노드가 만든 ID는 시스템 시계가 과거로 되돌아가도 항상 증가합니다.

## Base62

Base62는 ID를 URL과 API에 쓸 수 있는, 영문자와 숫자로 된 짧은 문자열로 변환합니다.

```go
text := node.GenerateBase62()

id, err := snowid.DecodeBase62(text)
```

문자열은 현재 10자이며 2030년에는 11자로 늘어납니다. 기존 ID를 인코딩하려면 `EncodeBase62`를 사용하세요. 힙 할당을 피하려면 직접 만든 버퍼에 덧붙이세요.

```go
buf := make([]byte, 0, snowid.MaxBase62Len)
buf = snowid.AppendBase62(buf, id)
```

## 배치

ID가 많이 필요하면 한 번의 호출로 슬라이스를 채우세요.

```go
ids := make([]uint64, 1024)
node.GenerateBatch(ids)
```

## 밀리초당 ID가 소진되면

기본적으로 노드는 밀리초마다 4,096개의 ID를 쓸 수 있습니다. 이를 모두 쓰면 `Generate`와 `GenerateBatch`는 기다리지 않고 다음 밀리초로 넘어갑니다. ID의 고유성과 순서는 유지되지만, 부하가 계속되면 타임스탬프가 시계보다 앞서 나갈 수 있습니다.

이를 허용할 수 없다면 `Try` 메서드를 사용하세요. 이 메서드들은 절대 시계보다 앞서 나가지 않습니다.

```go
id, ok := node.TryGenerate()
if !ok {
	fmt.Println("this millisecond is full, try again shortly")
}

ids := make([]uint64, 1024)
written := node.TryGenerateBatch(ids)
```

## ID 저장 및 전송

- **데이터베이스:** ID는 2093년까지 PostgreSQL의 `bigint` 같은 부호 있는 64비트 컬럼에 저장할 수 있습니다.
- **JSON:** JavaScript는 이렇게 큰 숫자를 반올림하므로 ID를 문자열로 전송하세요.

```go
type User struct {
	ID uint64 `json:"id,string"`
}
```

## 설정

노드와 시퀀스는 22비트를 나눠 씁니다. 노드에 비트를 더 많이 할당할수록 밀리초당 ID 수는 줄어듭니다.

| 노드 비트 | 노드 수 | 노드별 밀리초당 ID 수 |
| --- | --- | --- |
| 6 | 64 | 65,536 |
| 8 | 256 | 16,384 |
| **10 (기본값)** | 1,024 | 4,096 |
| 12 | 4,096 | 1,024 |
| 16 | 65,536 | 64 |

```go
epoch := time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC)

node, err := snowid.NewNode(1, snowid.WithNodeBits(8), snowid.WithEpoch(epoch))
```

모든 곳에서 같은 설정을 사용하세요. epoch 값이나 노드 크기가 다른 설정으로 만든 ID는 올바르게 비교하거나 디코딩할 수 없습니다.

## 오류

ID 생성은 절대 실패하지 않습니다. 다음 오류는 설정값과 입력값 때문에 발생합니다.

| 오류 | 반환하는 함수 | 원인 |
| --- | --- | --- |
| `ErrInvalidNodeID` | `NewNode` | 노드 ID가 음수이거나 노드 비트로 표현할 수 있는 범위를 벗어남 |
| `ErrInvalidNodeBits` | `NewNode` | 노드 비트 수가 6~16 범위를 벗어남 |
| `ErrInvalidEpoch` | `NewNode` | epoch 값이 미래이거나 139년 넘게 지난 과거임 |
| `ErrBase62Empty` | `DecodeBase62` | 문자열이 비어 있음 |
| `ErrBase62Character` | `DecodeBase62` | 영문자나 숫자가 아닌 문자가 있음 |
| `ErrBase62Overflow` | `DecodeBase62` | 값이 `uint64` 범위를 벗어남 |

이 오류들은 `errors.Is`로 확인하세요.

## 성능

| 메서드 | 소요 시간 | 할당 횟수 |
| --- | --- | --- |
| `Generate` | 33 ns | 0 |
| `TryGenerate` | 34 ns | 0 |
| `AppendBase62`를 `Generate`와 함께 사용 | 37 ns | 0 |
| `GenerateBase62` | 41 ns | 1 |
| `GenerateBatch`, ID 1,024개 | 310 ns | 0 |

<sub>Go 1.27.5, Apple M3 Pro, 단일 고루틴 기준.</sub>

각 호출 시간 중 약 29 ns는 시계를 읽는 데 쓰입니다. 배치는 시계를 한 번만 읽습니다.

여러 고루틴이 노드 하나를 공유하면 경합이 발생합니다. 고루틴 8개가 각각 ID 1,024개를 생성할 때, 노드 하나를 공유하면 390 µs, 고루틴마다 노드를 두면 89 µs가 걸렸습니다. 그 정도 속도가 필요하다면 고루틴마다 별도의 노드와 노드 ID를 지정하세요.

`go test -bench .`를 실행해 사용 중인 하드웨어에서 직접 측정해 보세요.

## 관련 프로젝트

SnowID는 [Rixl](https://rixl.com)에서 만들었습니다. Rixl은 영상, 이미지, 피드를 위한 미디어 인프라입니다. 같은 ID 형식을 [PostgreSQL](https://github.com/rixlhq/snowid-postgres)과 [Rust](https://github.com/rixlhq/snowid-rust)에서도 사용할 수 있습니다.

더 보기: [API 레퍼런스](https://pkg.go.dev/github.com/rixlhq/snowid-go), [예제 프로그램](https://github.com/rixlhq/snowid-go/blob/main/examples/main.go), [변경 이력](https://github.com/rixlhq/snowid-go/blob/main/CHANGELOG.md).

[MIT 라이선스](https://github.com/rixlhq/snowid-go/blob/main/LICENSE)에 따라 배포됩니다.

이 문서는 번역본이며, 가장 최신 버전은 [English README](../../README.md)입니다.
