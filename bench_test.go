package snowid

import (
	"testing"
)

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

// BenchmarkTryGenerate uses 6 node bits, so a millisecond has IDs for all the calls made in it.

// BenchmarkTryGenerateBatch reports how many IDs a call writes. Most calls find the millisecond

// used up, because a batch takes far less time than its share of one.

// BenchmarkTimeNow is the part of Generate that reads the clock.
