<div align="center">
  <a href="https://github.com/rixlhq/snowid-go">
    <picture>
      <source media="(prefers-color-scheme: dark)" srcset="https://raw.githubusercontent.com/rixlhq/snowid-go/main/assets/snowid-icon-dark.svg">
      <img alt="SnowID logosu" src="../../assets/snowid-icon-light.svg" height="88">
    </picture>
  </a>
  <h1>Go için SnowID</h1>
  <p>Bağımlılığı olmayan, lock-free bir Snowflake ID üreteci.<br>Zamana göre sıralı 64 bit ID'ler, varsayılan olarak 1.024 node'a kadar benzersiz.</p>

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
  <b>Türkçe</b> ·
  <a href="README.fr.md">Français</a> ·
  <a href="README.de.md">Deutsch</a> ·
  <a href="README.id.md">Indonesia</a>
</p>

</div>

## Hızlı başlangıç

Go 1.27 veya üzeri gerekir.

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

Buradaki `1`, node ID'sidir. Aynı anda çalışan her node'a kendi numarasını verin, çünkü aynı node ID'sine sahip iki node aynı ID'leri üretebilir.

## Bir ID'nin içinde ne var

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="https://raw.githubusercontent.com/rixlhq/snowid-go/main/assets/snowid-layout-dark.svg">
  <img alt="151819733950271234 değerindeki uint64; 42 bitlik zaman damgası, 10 bitlik node ID'si ve 12 bitlik sıra numarasına ayrılır. Aynı ID'nin Base62 karşılığı BDKpYLONVK." src="../../assets/snowid-layout-light.svg" width="720">
</picture>

Zaman damgası en başta gelir, böylece ID'ler oluşturulma zamanına göre sıralanır. Her bir parçayı ID'den geri okuyabilirsiniz:

```go
created := node.Time(id)

parts := node.Decompose(id)
fmt.Println(created, parts.NodeID, parts.Sequence)
```

Zaman damgaları 2024-01-01 UTC'den itibaren sayılır ve 2163'e kadar yeter.

## Node'u paylaşma

Node eşzamanlı kullanım için güvenlidir ve kilit gerektirmez. Programınız başladığında bir tane oluşturun ve goroutine'ler arasında paylaşın:

```go
var wg sync.WaitGroup

for range 10 {
	wg.Go(func() {
		fmt.Println(node.Generate())
	})
}

wg.Wait()
```

Aynı node'dan çıkan ID'ler, sistem saati geriye gitse bile her zaman artar.

## Base62

Base62, URL'ler ve API'ler için bir ID'yi kısa bir harf ve rakam dizisine dönüştürür:

```go
text := node.GenerateBase62()

id, err := snowid.DecodeBase62(text)
```

Dizeler bugün 10 karakterdir, 2030'da 11 karaktere çıkar. Elinizdeki bir ID'yi kodlamak için `EncodeBase62` kullanın. Heap allocation'dan kaçınmak için kendi tamponunuza ekleyin:

```go
buf := make([]byte, 0, snowid.MaxBase62Len)
buf = snowid.AppendBase62(buf, id)
```

## Toplu üretim

Çok sayıda ID'ye ihtiyacınız olduğunda bir slice'ı tek çağrıda doldurun:

```go
ids := make([]uint64, 1024)
node.GenerateBatch(ids)
```

## Milisaniye dolduğunda

Varsayılan olarak bir node her milisaniyede 4.096 ID üretebilir. Bu sınır aşıldığında `Generate` ve `GenerateBatch` beklemeden sonraki milisaniyeye geçer. ID'ler benzersiz ve sıralı kalır, ancak sürekli yük altında zaman damgaları saatin önüne geçebilir.

Bu sizin için kabul edilemezse `Try` yöntemlerini kullanın. Bunlar saatin asla önüne geçmez:

```go
id, ok := node.TryGenerate()
if !ok {
	fmt.Println("this millisecond is full, try again shortly")
}

ids := make([]uint64, 1024)
written := node.TryGenerateBatch(ids)
```

## ID'leri saklama ve gönderme

- **Veritabanları:** ID'ler, PostgreSQL'deki `bigint` gibi 64 bitlik işaretli bir sütuna 2093'e kadar sığar.
- **JSON:** JavaScript bu kadar büyük sayıları yuvarlar, bu nedenle ID'leri dize olarak gönderin:

```go
type User struct {
	ID uint64 `json:"id,string"`
}
```

## Yapılandırma

Node ve sıra numarası 22 biti paylaşır. Node'lara daha fazla bit ayırmak, milisaniye başına daha az ID demektir:

| Node bit sayısı | Node sayısı | Node başına milisaniyede ID |
| --- | --- | --- |
| 6 | 64 | 65.536 |
| 8 | 256 | 16.384 |
| **10 (varsayılan)** | 1.024 | 4.096 |
| 12 | 4.096 | 1.024 |
| 16 | 65.536 | 64 |

```go
epoch := time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC)

node, err := snowid.NewNode(1, snowid.WithNodeBits(8), snowid.WithEpoch(epoch))
```

Her yerde aynı yapılandırmayı kullanın. Farklı bir epoch veya node boyutuyla üretilen ID'ler doğru şekilde karşılaştırılamaz veya çözülemez.

## Hatalar

ID üretimi asla başarısız olmaz. Bu hatalar ayarlardan ve girdilerden kaynaklanır:

| Hata | Döndüren | Neden |
| --- | --- | --- |
| `ErrInvalidNodeID` | `NewNode` | Node ID'si negatif veya node bitlerine sığmıyor |
| `ErrInvalidNodeBits` | `NewNode` | Node bitlerinin sayısı 6 ile 16 arasında değil |
| `ErrInvalidEpoch` | `NewNode` | Epoch gelecekte bir tarih veya 139 yıldan daha eski |
| `ErrBase62Empty` | `DecodeBase62` | Dize boş |
| `ErrBase62Character` | `DecodeBase62` | Karakterlerden biri harf veya rakam değil |
| `ErrBase62Overflow` | `DecodeBase62` | Değer `uint64`'e sığmıyor |

Bunları `errors.Is` ile kontrol edin.

## Performans

| Yöntem | Süre | Allocation |
| --- | --- | --- |
| `Generate` | 33 ns | 0 |
| `TryGenerate` | 34 ns | 0 |
| `AppendBase62` ile `Generate` | 37 ns | 0 |
| `GenerateBase62` | 41 ns | 1 |
| `GenerateBatch`, 1.024 ID | 310 ns | 0 |

<sub>Go 1.27.5, Apple M3 Pro üzerinde, tek goroutine.</sub>

Her çağrının yaklaşık 29 ns'si saati okumaya gider. Toplu üretimde saat yalnızca bir kez okunur.

Aynı node'u paylaşan goroutine'ler onu kullanmak için birbiriyle yarışır. Her biri 1.024 ID üreten 8 goroutine ile süre, paylaşılan tek node'da 390 µs, her goroutine'e ayrı node'da ise 89 µs oldu. Bu hıza ihtiyacınız varsa her goroutine'e kendi node'unu ve node ID'sini verin.

Kendi donanımınızda ölçüm yapmak için `go test -bench .` komutunu çalıştırın.

## İlgili projeler

SnowID; video, görsel ve içerik akışları için medya altyapısı sağlayan [Rixl](https://rixl.com) tarafından geliştirilmiştir. Aynı ID biçimi [PostgreSQL](https://github.com/rixlhq/snowid-postgres) ve [Rust](https://github.com/rixlhq/snowid-rust) için de mevcuttur.

Daha fazlası: [API referansı](https://pkg.go.dev/github.com/rixlhq/snowid-go), [örnek program](https://github.com/rixlhq/snowid-go/blob/main/examples/main.go) ve [değişiklik günlüğü](https://github.com/rixlhq/snowid-go/blob/main/CHANGELOG.md).

[MIT Lisansı](https://github.com/rixlhq/snowid-go/blob/main/LICENSE) altında yayımlanmıştır.

Bu belge bir çeviridir; en güncel sürüm [İngilizce README](../../README.md) dosyasıdır.
