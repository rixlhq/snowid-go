package snowid

import (
	"fmt"
	"sync"
	"testing"
	"time"
)

const benchBatch = 1024

func BenchmarkGenerate(b *testing.B) {
	node := newTestNode(b, 1)

	b.ReportAllocs()

	for b.Loop() {
		node.Generate()
	}
}

func BenchmarkGenerateParallel(b *testing.B) {
	node := newTestNode(b, 1)

	b.ReportAllocs()
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			node.Generate()
		}
	})
}

// BenchmarkEightGoroutines generates 1,024 IDs in each of 8 goroutines per operation, with one
// node for all of them or a node for each.
func BenchmarkEightGoroutines(b *testing.B) {
	const goroutines = 8

	shared := make([]*Node, goroutines)
	own := make([]*Node, goroutines)

	for i := range goroutines {
		own[i] = newTestNode(b, i)
		shared[i] = own[0]
	}

	b.Run("shared", func(b *testing.B) { benchmarkGoroutines(b, shared) })
	b.Run("own", func(b *testing.B) { benchmarkGoroutines(b, own) })
}

func benchmarkGoroutines(b *testing.B, nodes []*Node) {
	b.Helper()

	for b.Loop() {
		var wg sync.WaitGroup

		for _, node := range nodes {
			wg.Go(func() {
				for range benchBatch {
					node.Generate()
				}
			})
		}

		wg.Wait()
	}
}

// BenchmarkGenerate1024 compares a loop with one GenerateBatch call.
func BenchmarkGenerate1024(b *testing.B) {
	ids := make([]uint64, benchBatch)

	for _, nodeBits := range []int{6, 10, 16} {
		node := newTestNode(b, 1, WithNodeBits(nodeBits))

		b.Run(fmt.Sprintf("loop/nodeBits=%d", nodeBits), func(b *testing.B) {
			b.ReportAllocs()

			for b.Loop() {
				for i := range ids {
					ids[i] = node.Generate()
				}
			}
		})

		b.Run(fmt.Sprintf("batch/nodeBits=%d", nodeBits), func(b *testing.B) {
			b.ReportAllocs()

			for b.Loop() {
				node.GenerateBatch(ids)
			}
		})
	}
}

// BenchmarkTryGenerate uses 6 node bits, so a millisecond has IDs for all the calls made in it.
func BenchmarkTryGenerate(b *testing.B) {
	node := newTestNode(b, 1, WithNodeBits(minNodeBits))
	failed := 0

	b.ReportAllocs()

	for b.Loop() {
		_, ok := node.TryGenerate()
		if !ok {
			failed++
		}
	}

	b.ReportMetric(float64(failed)/float64(b.N), "failed/op")
}

// BenchmarkTryGenerateBatch reports how many IDs a call writes. Most calls find the millisecond
// used up, because a batch takes far less time than its share of one.
func BenchmarkTryGenerateBatch(b *testing.B) {
	node := newTestNode(b, 1, WithNodeBits(minNodeBits))
	ids := make([]uint64, benchBatch)
	written := 0

	b.ReportAllocs()

	for b.Loop() {
		written += node.TryGenerateBatch(ids)
	}

	b.ReportMetric(float64(written)/float64(b.N), "ids/op")
}

func BenchmarkGenerateBase62(b *testing.B) {
	node := newTestNode(b, 1)

	b.Run("string", func(b *testing.B) {
		b.ReportAllocs()

		for b.Loop() {
			node.GenerateBase62()
		}
	})

	b.Run("append", func(b *testing.B) {
		buf := make([]byte, 0, MaxBase62Len)

		b.ReportAllocs()

		for b.Loop() {
			AppendBase62(buf, node.Generate())
		}
	})
}

func BenchmarkBase62(b *testing.B) {
	const id = 151819733950271234

	var text string // outside the loop, so the string can't stay on the stack

	buf := make([]byte, 0, MaxBase62Len)

	b.Run("encode", func(b *testing.B) {
		b.ReportAllocs()

		for b.Loop() {
			text = EncodeBase62(id)
		}
	})

	b.Run("append", func(b *testing.B) {
		b.ReportAllocs()

		for b.Loop() {
			AppendBase62(buf, id)
		}
	})

	b.Run("decode", func(b *testing.B) {
		b.ReportAllocs()

		for b.Loop() {
			_, _ = DecodeBase62(text)
		}
	})
}

func BenchmarkDecompose(b *testing.B) {
	node := newTestNode(b, 1)
	id := node.Generate()

	for b.Loop() {
		node.Decompose(id)
	}
}

// BenchmarkTimeNow is the part of Generate that reads the clock.
func BenchmarkTimeNow(b *testing.B) {
	for b.Loop() {
		time.Now()
	}
}
