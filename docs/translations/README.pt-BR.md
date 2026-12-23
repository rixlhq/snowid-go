<div align="center">
  <a href="https://github.com/rixlhq/snowid-go">
    <picture>
      <source media="(prefers-color-scheme: dark)" srcset="https://raw.githubusercontent.com/rixlhq/snowid-go/main/assets/snowid-icon-dark.svg">
      <img alt="Logo do SnowID" src="../../assets/snowid-icon-light.svg" height="88">
    </picture>
  </a>
  <h1>SnowID para Go</h1>
  <p>Um gerador de IDs Snowflake lock-free e sem dependências.<br>IDs de 64 bits ordenados por tempo, únicos em até 1.024 nós por padrão.</p>

<a href="https://rixl.com"><img alt="Made by Rixl" src="https://img.shields.io/badge/MADE%20BY%20RIXL-000000.svg?style=for-the-badge&logo=data%3Aimage%2Fsvg%2Bxml%3Bbase64%2CPHN2ZyB4bWxucz0iaHR0cDovL3d3dy53My5vcmcvMjAwMC9zdmciIHZpZXdCb3g9IjEgMSAzMCAzMCIgZmlsbD0iI2ZmZmZmZiI%2BPHBhdGggZmlsbC1ydWxlPSJldmVub2RkIiBkPSJNNCA0aDE0YTggOCAwIDAgMSAzIDE1LjRsNyA4LjZoLTcuNUwxNCAyMGgtMnEtMiAwLTIgMnY2SDR2LTZhOCA4IDAgMCAxIDgtOGg2YTIgMiAwIDAgMCAwLTRINFoiLz48L3N2Zz4%3D&labelColor=000000" height="28"></a>
<a href="https://github.com/rixlhq/snowid-go/releases/latest"><img alt="Latest release" src="https://img.shields.io/github/v/release/rixlhq/snowid-go?style=for-the-badge&label=release&labelColor=000000&color=336791" height="28"></a>
<a href="https://pkg.go.dev/github.com/rixlhq/snowid-go"><img alt="Go reference" src="https://img.shields.io/badge/go-reference-336791?style=for-the-badge&labelColor=000000" height="28"></a>
<a href="https://github.com/rixlhq/snowid-go/blob/main/LICENSE"><img alt="MIT license" src="https://img.shields.io/badge/license-MIT-336791?style=for-the-badge&labelColor=000000" height="28"></a>

<p>
  <a href="../../README.md">English</a> ·
  <a href="README.zh-CN.md">简体中文</a> ·
  <b>Português</b> ·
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

## Início rápido

Requer Go 1.27 ou superior.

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

O `1` é o ID do nó. Dê a cada nó que roda ao mesmo tempo seu próprio número, porque dois nós com o mesmo ID de nó podem produzir os mesmos IDs.

## O que há em um ID

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="https://raw.githubusercontent.com/rixlhq/snowid-go/main/assets/snowid-layout-dark.svg">
  <img alt="O uint64 151819733950271234 se divide em um timestamp de 42 bits, um ID de nó de 10 bits e uma sequência de 12 bits. Em Base62, o mesmo ID é BDKpYLONVK." src="../../assets/snowid-layout-light.svg" width="720">
</picture>

O timestamp vem primeiro, então os IDs ficam ordenados pelo momento da criação. Você pode extrair cada uma das partes:

```go
created := node.Time(id)

parts := node.Decompose(id)
fmt.Println(created, parts.NodeID, parts.Sequence)
```

Os timestamps contam a partir de 2024-01-01 UTC e vão até 2163.

## Como compartilhar um nó

Um nó é seguro para uso concorrente e não precisa de lock. Crie um quando seu programa iniciar e compartilhe-o entre as goroutines:

```go
var wg sync.WaitGroup

for range 10 {
	wg.Go(func() {
		fmt.Println(node.Generate())
	})
}

wg.Wait()
```

Os IDs de um mesmo nó são sempre crescentes, mesmo quando o relógio do sistema retrocede.

## Base62

O Base62 converte um ID em uma string curta de letras e dígitos para URLs e APIs:

```go
text := node.GenerateBase62()

id, err := snowid.DecodeBase62(text)
```

As strings têm 10 caracteres hoje e passam a ter 11 em 2030. Para codificar um ID que você já tem, use `EncodeBase62`. Para evitar a alocação no heap, faça o append em um buffer próprio:

```go
buf := make([]byte, 0, snowid.MaxBase62Len)
buf = snowid.AppendBase62(buf, id)
```

## Lotes

Preencha um slice em uma única chamada quando precisar de muitos IDs:

```go
ids := make([]uint64, 1024)
node.GenerateBatch(ids)
```

## Quando os IDs de um milissegundo acabam

Por padrão, um nó tem 4.096 IDs disponíveis a cada milissegundo. Depois disso, `Generate` e `GenerateBatch` avançam para o próximo milissegundo sem esperar. Os IDs continuam exclusivos e em ordem, mas sob carga contínua seus timestamps podem ficar à frente do relógio.

Se isso não for aceitável, use os métodos `Try`. Eles nunca se adiantam:

```go
id, ok := node.TryGenerate()
if !ok {
	fmt.Println("this millisecond is full, try again shortly")
}

ids := make([]uint64, 1024)
written := node.TryGenerateBatch(ids)
```

## Como armazenar e enviar IDs

- **Bancos de dados:** os IDs cabem em uma coluna de 64 bits com sinal, como o `bigint` do PostgreSQL, até 2093.
- **JSON:** o JavaScript arredonda números desse tamanho, então envie os IDs como strings:

```go
type User struct {
	ID uint64 `json:"id,string"`
}
```

## Configuração

O nó e a sequência dividem 22 bits. Mais bits para o nó significam menos IDs por milissegundo:

| Bits de nó | Nós | IDs por milissegundo, por nó |
| --- | --- | --- |
| 6 | 64 | 65.536 |
| 8 | 256 | 16.384 |
| **10 (padrão)** | 1.024 | 4.096 |
| 12 | 4.096 | 1.024 |
| 16 | 65.536 | 64 |

```go
epoch := time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC)

node, err := snowid.NewNode(1, snowid.WithNodeBits(8), snowid.WithEpoch(epoch))
```

Use a mesma configuração em todos os lugares. IDs criados com epoch ou tamanho de nó diferentes não podem ser comparados nem decodificados corretamente.

## Erros

A geração de um ID nunca falha. Estes erros vêm das configurações e dos dados de entrada:

| Erro | Retornado por | Causa |
| --- | --- | --- |
| `ErrInvalidNodeID` | `NewNode` | O ID do nó é negativo ou não cabe nos bits de nó |
| `ErrInvalidNodeBits` | `NewNode` | O número de bits de nó não está entre 6 e 16 |
| `ErrInvalidEpoch` | `NewNode` | O epoch está no futuro ou mais de 139 anos no passado |
| `ErrBase62Empty` | `DecodeBase62` | A string está vazia |
| `ErrBase62Character` | `DecodeBase62` | Um caractere não é uma letra nem um dígito |
| `ErrBase62Overflow` | `DecodeBase62` | O valor não cabe em um `uint64` |

Verifique-os com `errors.Is`.

## Desempenho

| Método | Tempo | Alocações |
| --- | --- | --- |
| `Generate` | 33 ns | 0 |
| `TryGenerate` | 34 ns | 0 |
| `AppendBase62` com `Generate` | 37 ns | 0 |
| `GenerateBase62` | 41 ns | 1 |
| `GenerateBatch`, 1.024 IDs | 310 ns | 0 |

<sub>Go 1.27.5 em um Apple M3 Pro, uma goroutine.</sub>

A leitura do relógio consome cerca de 29 ns de cada chamada. Um lote o lê uma única vez.

Goroutines que compartilham um nó competem por ele. Com 8 goroutines gerando 1.024 IDs cada uma, um único nó compartilhado levou 390 µs, e um nó por goroutine levou 89 µs. Se você precisa dessa velocidade, dê a cada goroutine seu próprio nó e ID de nó.

Rode `go test -bench .` para fazer a medição no seu próprio hardware.

## Projetos relacionados

O SnowID é desenvolvido pela [Rixl](https://rixl.com), infraestrutura de mídia para vídeo, imagens e feeds. O mesmo formato de ID está disponível para [PostgreSQL](https://github.com/rixlhq/snowid-postgres) e [Rust](https://github.com/rixlhq/snowid-rust).

Mais: [referência da API](https://pkg.go.dev/github.com/rixlhq/snowid-go), [programa de exemplo](https://github.com/rixlhq/snowid-go/blob/main/examples/main.go) e [changelog](https://github.com/rixlhq/snowid-go/blob/main/CHANGELOG.md).

Publicado sob a [Licença MIT](https://github.com/rixlhq/snowid-go/blob/main/LICENSE).

Esta é uma tradução; o [README em inglês](../../README.md) é a versão mais atualizada.
