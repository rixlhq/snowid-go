<div align="center">
  <a href="https://github.com/rixlhq/snowid-go">
    <picture>
      <source media="(prefers-color-scheme: dark)" srcset="https://raw.githubusercontent.com/rixlhq/snowid-go/main/assets/snowid-icon-dark.svg">
      <img alt="Logo SnowID" src="../../assets/snowid-icon-light.svg" height="88">
    </picture>
  </a>
  <h1>SnowID untuk Go</h1>
  <p>Generator ID Snowflake yang lock-free dan tanpa dependensi.<br>ID 64-bit yang terurut berdasarkan waktu, unik lintas node hingga 1.024 node secara default.</p>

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
  <a href="README.de.md">Deutsch</a> ·
  <b>Indonesia</b>
</p>

</div>

## Mulai cepat

Memerlukan Go 1.27 atau lebih baru.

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

Angka `1` adalah ID node. Beri nomor tersendiri untuk setiap node yang berjalan bersamaan, karena dua node dengan ID node yang sama dapat menghasilkan ID yang sama.

## Isi sebuah ID

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="https://raw.githubusercontent.com/rixlhq/snowid-go/main/assets/snowid-layout-dark.svg">
  <img alt="Nilai uint64 151819733950271234 terbagi menjadi timestamp 42-bit, ID node 10-bit, dan sequence 12-bit. Dalam Base62, ID yang sama adalah BDKpYLONVK." src="../../assets/snowid-layout-light.svg" width="720">
</picture>

Timestamp berada di depan, sehingga ID terurut berdasarkan waktu pembuatannya. Anda dapat membaca kembali setiap bagiannya:

```go
created := node.Time(id)

parts := node.Decompose(id)
fmt.Println(created, parts.NodeID, parts.Sequence)
```

Timestamp dihitung dari 2024-01-01 UTC dan cukup hingga tahun 2163.

## Berbagi node

Node aman digunakan secara konkuren dan tidak memerlukan lock. Buat satu node saat program dimulai, lalu gunakan bersama di antara goroutine:

```go
var wg sync.WaitGroup

for range 10 {
	wg.Go(func() {
		fmt.Println(node.Generate())
	})
}

wg.Wait()
```

Nilai ID dari satu node selalu naik, bahkan ketika jam sistem mundur.

## Base62

Base62 mengubah ID menjadi string pendek berisi huruf dan angka untuk URL dan API:

```go
text := node.GenerateBase62()

id, err := snowid.DecodeBase62(text)
```

Saat ini panjang string 10 karakter dan akan menjadi 11 karakter pada tahun 2030. Untuk meng-encode ID yang sudah Anda miliki, gunakan `EncodeBase62`. Untuk menghindari alokasi heap, tambahkan hasilnya ke buffer Anda sendiri:

```go
buf := make([]byte, 0, snowid.MaxBase62Len)
buf = snowid.AppendBase62(buf, id)
```

## Batch

Isi slice dalam satu panggilan jika Anda membutuhkan banyak ID:

```go
ids := make([]uint64, 1024)
node.GenerateBatch(ids)
```

## Saat jatah satu milidetik habis

Secara default, sebuah node memiliki 4.096 ID untuk setiap milidetik. Setelah itu, `Generate` dan `GenerateBatch` beralih ke milidetik berikutnya tanpa menunggu. ID tetap unik dan berurutan, tetapi jika beban tinggi berlangsung terus-menerus, timestamp-nya dapat mendahului jam.

Jika itu tidak dapat diterima, gunakan metode `Try`. Metode ini tidak pernah mendahului:

```go
id, ok := node.TryGenerate()
if !ok {
	fmt.Println("this millisecond is full, try again shortly")
}

ids := make([]uint64, 1024)
written := node.TryGenerateBatch(ids)
```

## Menyimpan dan mengirim ID

- **Database:** ID muat di kolom 64-bit signed, seperti `bigint` di PostgreSQL, hingga tahun 2093.
- **JSON:** JavaScript membulatkan angka sebesar ini, jadi kirim ID sebagai string:

```go
type User struct {
	ID uint64 `json:"id,string"`
}
```

## Konfigurasi

Node dan sequence berbagi 22 bit. Makin banyak bit untuk node, makin sedikit ID per milidetik:

| Bit node | Node | ID per milidetik, per node |
| --- | --- | --- |
| 6 | 64 | 65.536 |
| 8 | 256 | 16.384 |
| **10 (default)** | 1.024 | 4.096 |
| 12 | 4.096 | 1.024 |
| 16 | 65.536 | 64 |

```go
epoch := time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC)

node, err := snowid.NewNode(1, snowid.WithNodeBits(8), snowid.WithEpoch(epoch))
```

Gunakan konfigurasi yang sama di semua tempat. ID yang dibuat dengan epoch atau ukuran node yang berbeda tidak dapat dibandingkan atau di-decode dengan benar.

## Error

Membuat ID tidak pernah gagal. Error berikut berasal dari pengaturan dan input:

| Error | Dikembalikan oleh | Penyebab |
| --- | --- | --- |
| `ErrInvalidNodeID` | `NewNode` | ID node bernilai negatif atau tidak muat dalam bit node |
| `ErrInvalidNodeBits` | `NewNode` | Jumlah bit node berada di luar rentang 6 sampai 16 |
| `ErrInvalidEpoch` | `NewNode` | Epoch berada di masa depan atau lebih dari 139 tahun yang lalu |
| `ErrBase62Empty` | `DecodeBase62` | String kosong |
| `ErrBase62Character` | `DecodeBase62` | Ada karakter yang bukan huruf atau angka |
| `ErrBase62Overflow` | `DecodeBase62` | Nilainya tidak muat di dalam `uint64` |

Periksa error tersebut dengan `errors.Is`.

## Performa

| Metode | Waktu | Alokasi |
| --- | --- | --- |
| `Generate` | 33 ns | 0 |
| `TryGenerate` | 34 ns | 0 |
| `AppendBase62` dengan `Generate` | 37 ns | 0 |
| `GenerateBase62` | 41 ns | 1 |
| `GenerateBatch`, 1.024 ID | 310 ns | 0 |

<sub>Go 1.27.5 pada Apple M3 Pro, satu goroutine.</sub>

Dari setiap panggilan, sekitar 29 ns dipakai untuk membaca jam. Satu batch hanya membaca jam sekali.

Goroutine yang berbagi satu node akan saling berebut. Dengan 8 goroutine yang masing-masing membuat 1.024 ID, satu node bersama memerlukan 390 µs, sedangkan satu node per goroutine memerlukan 89 µs. Jika Anda membutuhkan kecepatan itu, beri setiap goroutine node dan ID node-nya sendiri.

Jalankan `go test -bench .` untuk mengukur performa di perangkat keras Anda sendiri.

## Proyek terkait

SnowID dibuat oleh [Rixl](https://rixl.com), infrastruktur media untuk video, gambar, dan feed. Format ID yang sama tersedia untuk [PostgreSQL](https://github.com/rixlhq/snowid-postgres) dan [Rust](https://github.com/rixlhq/snowid-rust).

Selengkapnya: [referensi API](https://pkg.go.dev/github.com/rixlhq/snowid-go), [program contoh](https://github.com/rixlhq/snowid-go/blob/main/examples/main.go), dan [changelog](https://github.com/rixlhq/snowid-go/blob/main/CHANGELOG.md).

Dirilis dengan [Lisensi MIT](https://github.com/rixlhq/snowid-go/blob/main/LICENSE).

Dokumen ini adalah terjemahan; versi yang paling mutakhir adalah [README bahasa Inggris](../../README.md).
