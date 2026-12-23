package snowid

import (
	"fmt"
	"testing"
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

// BenchmarkTimeNow is the part of Generate that reads the clock.
