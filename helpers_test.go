package snowid

import (
	"slices"
	"testing"
)

func newTestNode(tb testing.TB, nodeID int, opts ...Option) *Node {
	tb.Helper()

	node, err := NewNode(nodeID, opts...)
	if err != nil {
		tb.Fatal(err)
	}

	return node
}

// assertIncreasing checks that every ID is larger than the one before it, so they are also unique.
func assertIncreasing(tb testing.TB, ids []uint64) {
	tb.Helper()

	for i := 1; i < len(ids); i++ {
		if ids[i] <= ids[i-1] {
			tb.Fatalf("ids[%d] = %d is not larger than ids[%d] = %d", i, ids[i], i-1, ids[i-1])
		}
	}
}

// assertUnique checks that no ID appears twice. It sorts ids.
func assertUnique(tb testing.TB, ids []uint64) {
	tb.Helper()

	slices.Sort(ids)
	assertIncreasing(tb, ids)
}
