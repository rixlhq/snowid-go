package snowid

import "testing"

func newTestNode(tb testing.TB, nodeID int, opts ...Option) *Node {
	tb.Helper()

	node, err := NewNode(nodeID, opts...)
	if err != nil {
		tb.Fatal(err)
	}

	return node
}
