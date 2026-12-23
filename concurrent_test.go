package snowid

import (
	"sync"
	"testing"
)

// runConcurrently calls generate in many goroutines at the same time. It checks that the IDs of
// each goroutine increase and that no ID appears twice.
func runConcurrently(t *testing.T, goroutines int, generate func(goroutine int) []uint64) {
	t.Helper()

	var wg sync.WaitGroup

	results := make([][]uint64, goroutines)
	start := make(chan struct{})

	for i := range results {
		wg.Go(func() {
			<-start

			results[i] = generate(i)
		})
	}

	close(start)
	wg.Wait()

	var all []uint64

	for _, ids := range results {
		assertIncreasing(t, ids)

		all = append(all, ids...)
	}

	assertUnique(t, all)
}

func TestGenerateConcurrently(t *testing.T) {
	for _, nodeBits := range []int{minNodeBits, defaultNodeBits, maxNodeBits} {
		node := newTestNode(t, 1, WithNodeBits(nodeBits))

		runConcurrently(t, 32, func(int) []uint64 {
			ids := make([]uint64, 4096)
			for i := range ids {
				ids[i] = node.Generate()
			}

			return ids
		})
	}
}

func TestGenerateBatchConcurrently(t *testing.T) {
	node := newTestNode(t, 1, WithNodeBits(maxNodeBits))

	runConcurrently(t, 16, func(int) []uint64 {
		var ids []uint64

		for size := range 100 {
			batch := make([]uint64, size)
			node.GenerateBatch(batch)

			ids = append(ids, batch...)
		}

		return ids
	})
}

// TestAllMethodsConcurrently mixes the methods that use an atomic add with the ones that use
// compare-and-swap, with only 64 IDs per millisecond.
func TestAllMethodsConcurrently(t *testing.T) {
	node := newTestNode(t, 1, WithNodeBits(maxNodeBits))

	runConcurrently(t, 8, func(goroutine int) []uint64 {
		var ids []uint64

		batch := make([]uint64, 7)

		for round := range 5000 {
			switch (goroutine + round) % 4 {
			case 0:
				ids = append(ids, node.Generate())
			case 1:
				if id, ok := node.TryGenerate(); ok {
					ids = append(ids, id)
				}
			case 2:
				node.GenerateBatch(batch)

				ids = append(ids, batch...)
			case 3:
				ids = append(ids, batch[:node.TryGenerateBatch(batch)]...)
			}
		}

		return ids
	})
}

// TestTryMethodsConcurrently keeps the Try methods on the current millisecond, so they compete
// for the same positions.
func TestTryMethodsConcurrently(t *testing.T) {
	node := newTestNode(t, 1, WithNodeBits(minNodeBits))

	runConcurrently(t, 8, func(int) []uint64 {
		var ids []uint64

		batch := make([]uint64, 7)

		for range 5000 {
			if id, ok := node.TryGenerate(); ok {
				ids = append(ids, id)
			}

			ids = append(ids, batch[:node.TryGenerateBatch(batch)]...)
		}

		return ids
	})
}

func TestNodesDontCollide(t *testing.T) {
	runConcurrently(t, 16, func(goroutine int) []uint64 {
		node, err := NewNode(goroutine)
		if err != nil {
			t.Error(err)

			return nil
		}

		ids := make([]uint64, 5000)
		for i := range ids {
			ids[i] = node.Generate()
		}

		return ids
	})
}
