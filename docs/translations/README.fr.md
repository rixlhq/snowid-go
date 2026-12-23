<div align="center">
  <a href="https://github.com/rixlhq/snowid-go">
    <picture>
      <source media="(prefers-color-scheme: dark)" srcset="https://raw.githubusercontent.com/rixlhq/snowid-go/main/assets/snowid-icon-dark.svg">
      <img alt="Logo SnowID" src="../../assets/snowid-icon-light.svg" height="88">
    </picture>
  </a>
  <h1>SnowID pour Go</h1>
  <p>Un générateur d'ID Snowflake sans verrou ni dépendance.<br>ID 64 bits triés chronologiquement, uniques sur un maximum de 1 024 nœuds par défaut.</p>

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
  <b>Français</b> ·
  <a href="README.de.md">Deutsch</a> ·
  <a href="README.id.md">Indonesia</a>
</p>

</div>

## Démarrage rapide

Nécessite Go 1.27 ou une version ultérieure.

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

Le `1` est l'ID de nœud. Attribuez un numéro différent à chacun des nœuds actifs en même temps, car deux nœuds ayant le même ID de nœud peuvent produire les mêmes ID.

## Ce que contient un ID

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="https://raw.githubusercontent.com/rixlhq/snowid-go/main/assets/snowid-layout-dark.svg">
  <img alt="Le uint64 151819733950271234 se décompose en un horodatage de 42 bits, un ID de nœud de 10 bits et une séquence de 12 bits. En Base62, le même ID est BDKpYLONVK." src="../../assets/snowid-layout-light.svg" width="720">
</picture>

L'horodatage vient en premier : les ID se trient donc par date de création. Vous pouvez extraire chacune des parties :

```go
created := node.Time(id)

parts := node.Decompose(id)
fmt.Println(created, parts.NodeID, parts.Sequence)
```

Les horodatages sont comptés à partir du 1er janvier 2024 (UTC) et restent valables jusqu'en 2163.

## Partager un nœud

Un nœud gère les accès concurrents et n'a besoin d'aucun verrou. Créez-en un au démarrage de votre programme et partagez-le entre les goroutines :

```go
var wg sync.WaitGroup

for range 10 {
	wg.Go(func() {
		fmt.Println(node.Generate())
	})
}

wg.Wait()
```

Les ID d'un même nœud sont toujours croissants, même lorsque l'horloge système recule.

## Base62

L'encodage Base62 transforme un ID en une courte chaîne de lettres et de chiffres pour les URL et les API :

```go
text := node.GenerateBase62()

id, err := snowid.DecodeBase62(text)
```

Les chaînes font 10 caractères aujourd'hui et passeront à 11 en 2030. Pour encoder un ID que vous avez déjà, utilisez `EncodeBase62`. Pour éviter l'allocation sur le tas, ajoutez le résultat à la fin de votre propre tampon :

```go
buf := make([]byte, 0, snowid.MaxBase62Len)
buf = snowid.AppendBase62(buf, id)
```

## Lots

Remplissez un slice en un seul appel lorsque vous avez besoin de nombreux ID :

```go
ids := make([]uint64, 1024)
node.GenerateBatch(ids)
```

## Quand une milliseconde est saturée

Par défaut, un nœud dispose de 4 096 ID par milliseconde. Au-delà, `Generate` et `GenerateBatch` passent à la milliseconde suivante sans attendre. Les ID restent uniques et ordonnés, mais sous une charge soutenue, leurs horodatages peuvent prendre de l'avance sur l'horloge.

Si ce n'est pas acceptable, utilisez les méthodes `Try`. Elles ne prennent jamais d'avance :

```go
id, ok := node.TryGenerate()
if !ok {
	fmt.Println("this millisecond is full, try again shortly")
}

ids := make([]uint64, 1024)
written := node.TryGenerateBatch(ids)
```

## Stocker et transmettre les ID

- **Bases de données :** les ID tiennent dans une colonne signée de 64 bits, comme le `bigint` de PostgreSQL, jusqu'en 2093.
- **JSON :** JavaScript arrondit les nombres aussi grands : envoyez donc les ID sous forme de chaînes :

```go
type User struct {
	ID uint64 `json:"id,string"`
}
```

## Configuration

Le nœud et la séquence partagent 22 bits. Plus il y a de bits pour les nœuds, moins il y a d'ID par milliseconde :

| Bits de nœud | Nœuds | ID par milliseconde, par nœud |
| --- | --- | --- |
| 6 | 64 | 65 536 |
| 8 | 256 | 16 384 |
| **10 (par défaut)** | 1 024 | 4 096 |
| 12 | 4 096 | 1 024 |
| 16 | 65 536 | 64 |

```go
epoch := time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC)

node, err := snowid.NewNode(1, snowid.WithNodeBits(8), snowid.WithEpoch(epoch))
```

Utilisez la même configuration partout. Les ID créés avec une époque ou une taille de nœud différente ne peuvent pas être comparés ni décodés correctement.

## Erreurs

La génération d'un ID n'échoue jamais. Les erreurs suivantes proviennent des réglages et des données en entrée :

| Erreur | Renvoyée par | Cause |
| --- | --- | --- |
| `ErrInvalidNodeID` | `NewNode` | L'ID de nœud est négatif ou ne tient pas dans les bits de nœud |
| `ErrInvalidNodeBits` | `NewNode` | Le nombre de bits de nœud n'est pas compris entre 6 et 16 |
| `ErrInvalidEpoch` | `NewNode` | L'époque est dans le futur ou remonte à plus de 139 ans |
| `ErrBase62Empty` | `DecodeBase62` | La chaîne est vide |
| `ErrBase62Character` | `DecodeBase62` | Un caractère n'est ni une lettre ni un chiffre |
| `ErrBase62Overflow` | `DecodeBase62` | La valeur ne tient pas dans un `uint64` |

Testez-les avec `errors.Is`.

## Performances

| Méthode | Temps | Allocations |
| --- | --- | --- |
| `Generate` | 33 ns | 0 |
| `TryGenerate` | 34 ns | 0 |
| `AppendBase62` avec `Generate` | 37 ns | 0 |
| `GenerateBase62` | 41 ns | 1 |
| `GenerateBatch`, 1 024 ID | 310 ns | 0 |

<sub>Go 1.27.5 sur un Apple M3 Pro, une seule goroutine.</sub>

La lecture de l'horloge représente environ 29 ns de chaque appel. Un lot ne la lit qu'une seule fois.

Des goroutines qui partagent un nœud entrent en concurrence pour y accéder. Pour 8 goroutines produisant chacune 1 024 ID, il a fallu 390 µs avec un nœud partagé et 89 µs avec un nœud par goroutine. Si vous avez besoin de cette vitesse, donnez à chaque goroutine son propre nœud et son propre ID de nœud.

Exécutez `go test -bench .` pour mesurer les performances sur votre propre matériel.

## Projets associés

SnowID est développé par [Rixl](https://rixl.com), une infrastructure média pour la vidéo, les images et les flux. Le même format d'ID est disponible pour [PostgreSQL](https://github.com/rixlhq/snowid-postgres) et [Rust](https://github.com/rixlhq/snowid-rust).

Voir aussi : [référence de l'API](https://pkg.go.dev/github.com/rixlhq/snowid-go), [programme d'exemple](https://github.com/rixlhq/snowid-go/blob/main/examples/main.go) et [journal des modifications](https://github.com/rixlhq/snowid-go/blob/main/CHANGELOG.md).

Publié sous la [licence MIT](https://github.com/rixlhq/snowid-go/blob/main/LICENSE).

Ce document est une traduction ; le [README en anglais](../../README.md) est la version la plus à jour.
