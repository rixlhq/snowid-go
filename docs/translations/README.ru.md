<div align="center">
  <a href="https://github.com/rixlhq/snowid-go">
    <picture>
      <source media="(prefers-color-scheme: dark)" srcset="https://raw.githubusercontent.com/rixlhq/snowid-go/main/assets/snowid-icon-dark.svg">
      <img alt="Логотип SnowID" src="../../assets/snowid-icon-light.svg" height="88">
    </picture>
  </a>
  <h1>SnowID для Go</h1>
  <p>Генератор Snowflake ID без блокировок и зависимостей.<br>Сортируемые по времени 64-битные ID, уникальные на всех узлах (по умолчанию до 1024).</p>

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
  <b>Русский</b> ·
  <a href="README.tr.md">Türkçe</a> ·
  <a href="README.fr.md">Français</a> ·
  <a href="README.de.md">Deutsch</a> ·
  <a href="README.id.md">Indonesia</a>
</p>

</div>

## Быстрый старт

Требуется Go 1.27 или новее.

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

Здесь `1` — это идентификатор узла. Каждому одновременно работающему узлу задавайте свой номер, потому что два узла с одинаковым идентификатором узла могут выдать одинаковые ID.

## Что внутри ID

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="https://raw.githubusercontent.com/rixlhq/snowid-go/main/assets/snowid-layout-dark.svg">
  <img alt="Значение uint64 151819733950271234 разбивается на 42-битную метку времени, 10-битный идентификатор узла и 12-битную последовательность. В Base62 тот же ID — BDKpYLONVK." src="../../assets/snowid-layout-light.svg" width="720">
</picture>

Метка времени идёт первой, поэтому ID сортируются по времени создания. Каждую часть можно извлечь из ID:

```go
created := node.Time(id)

parts := node.Decompose(id)
fmt.Println(created, parts.NodeID, parts.Sequence)
```

Метки времени отсчитываются от 2024-01-01 UTC, и их хватит до 2163 года.

## Совместное использование узла

Узел безопасен для конкурентного использования и не требует блокировок. Создайте его при запуске программы и используйте во всех горутинах:

```go
var wg sync.WaitGroup

for range 10 {
	wg.Go(func() {
		fmt.Println(node.Generate())
	})
}

wg.Wait()
```

ID, выдаваемые одним узлом, всегда возрастают, даже если системные часы переводят назад.

## Base62

Base62 превращает ID в короткую строку из букв и цифр для URL и API:

```go
text := node.GenerateBase62()

id, err := snowid.DecodeBase62(text)
```

Сейчас длина строки — 10 символов, а в 2030 году она вырастет до 11. Чтобы закодировать уже имеющийся ID, используйте `EncodeBase62`. Чтобы обойтись без аллокации в куче, дописывайте результат в собственный буфер:

```go
buf := make([]byte, 0, snowid.MaxBase62Len)
buf = snowid.AppendBase62(buf, id)
```

## Пакетная генерация

Когда нужно много ID, заполняйте срез одним вызовом:

```go
ids := make([]uint64, 1024)
node.GenerateBatch(ids)
```

## Когда миллисекунда исчерпана

По умолчанию узлу доступно 4096 ID на каждую миллисекунду. Когда они заканчиваются, `Generate` и `GenerateBatch` без ожидания переходят к следующей миллисекунде. ID остаются уникальными и упорядоченными, но при длительной нагрузке их метки времени могут опережать часы.

Если это неприемлемо, используйте методы `Try`. Они никогда не опережают часы:

```go
id, ok := node.TryGenerate()
if !ok {
	fmt.Println("this millisecond is full, try again shortly")
}

ids := make([]uint64, 1024)
written := node.TryGenerateBatch(ids)
```

## Хранение и передача ID

- **Базы данных:** до 2093 года ID помещаются в знаковый 64-битный столбец, например `bigint` в PostgreSQL.
- **JSON:** JavaScript округляет настолько большие числа, поэтому передавайте ID как строки:

```go
type User struct {
	ID uint64 `json:"id,string"`
}
```

## Конфигурация

Узел и последовательность делят между собой 22 бита. Чем больше битов отведено узлам, тем меньше ID в миллисекунду:

| Биты узла | Узлы | ID в миллисекунду на узел |
| --- | --- | --- |
| 6 | 64 | 65 536 |
| 8 | 256 | 16 384 |
| **10 (по умолчанию)** | 1024 | 4096 |
| 12 | 4096 | 1024 |
| 16 | 65 536 | 64 |

```go
epoch := time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC)

node, err := snowid.NewNode(1, snowid.WithNodeBits(8), snowid.WithEpoch(epoch))
```

Везде используйте одну и ту же конфигурацию. ID, созданные с другой эпохой или другим числом битов узла, нельзя корректно сравнивать или декодировать.

## Ошибки

Генерация ID никогда не завершается ошибкой. Эти ошибки возникают из-за настроек и входных данных:

| Ошибка | Кто возвращает | Причина |
| --- | --- | --- |
| `ErrInvalidNodeID` | `NewNode` | Идентификатор узла отрицательный или не помещается в отведённые для него биты |
| `ErrInvalidNodeBits` | `NewNode` | Число битов узла не входит в диапазон от 6 до 16 |
| `ErrInvalidEpoch` | `NewNode` | Эпоха задана в будущем или более 139 лет назад |
| `ErrBase62Empty` | `DecodeBase62` | Строка пуста |
| `ErrBase62Character` | `DecodeBase62` | Символ не является буквой или цифрой |
| `ErrBase62Overflow` | `DecodeBase62` | Значение не помещается в `uint64` |

Проверяйте их с помощью `errors.Is`.

## Производительность

| Метод | Время | Аллокации |
| --- | --- | --- |
| `Generate` | 33 нс | 0 |
| `TryGenerate` | 34 нс | 0 |
| `AppendBase62` с `Generate` | 37 нс | 0 |
| `GenerateBase62` | 41 нс | 1 |
| `GenerateBatch`, 1024 ID | 310 нс | 0 |

<sub>Go 1.27.5 на Apple M3 Pro, одна горутина.</sub>

Получение времени от часов занимает около 29 нс в каждом вызове. Пакетная генерация обращается к часам только один раз.

Горутины, использующие один узел, конкурируют за него. Когда 8 горутин создавали по 1024 ID каждая, с одним общим узлом на это ушло 390 мкс, а с отдельным узлом на каждую горутину — 89 мкс. Если нужна такая скорость, дайте каждой горутине свой узел со своим идентификатором.

Чтобы измерить производительность на своём оборудовании, запустите `go test -bench .`.

## Связанные проекты

SnowID создаёт [Rixl](https://rixl.com) — медиаинфраструктура для видео, изображений и лент контента. Тот же формат ID доступен для [PostgreSQL](https://github.com/rixlhq/snowid-postgres) и [Rust](https://github.com/rixlhq/snowid-rust).

Подробнее: [справочник по API](https://pkg.go.dev/github.com/rixlhq/snowid-go), [пример программы](https://github.com/rixlhq/snowid-go/blob/main/examples/main.go) и [журнал изменений](https://github.com/rixlhq/snowid-go/blob/main/CHANGELOG.md).

Распространяется по [лицензии MIT](https://github.com/rixlhq/snowid-go/blob/main/LICENSE).

Это перевод; самая актуальная версия — [английский README](../../README.md).
