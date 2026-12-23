// Package snowid generates Snowflake IDs: 64-bit integers that sort by creation time and are
// unique across many nodes without coordination.
//
// An ID has three parts, from the highest bits to the lowest:
//   - 42 bits for the time in milliseconds since an epoch
//   - 10 bits for the node ID
//   - 12 bits for a sequence number within the millisecond
//
// The node ID and the sequence share 22 bits, and [WithNodeBits] changes the split. With the
// default epoch, 2024-01-01 UTC, timestamps last until 2163.
//
// Create one [Node] when your program starts and share it between goroutines:
//
//	node, err := snowid.NewNode(1)
//	if err != nil {
//		log.Fatal(err)
//	}
//
//	id := node.Generate()
package snowid

import (
	"errors"
	"fmt"
	"sync/atomic"
	"time"
)

const (
	timestampBits = 42
	// timestampShift is also the number of bits that the node ID and the sequence share.
	timestampShift = 22
	maxTimestamp   = 1<<timestampBits - 1

	// cacheLineSize is the largest cache line of the common 64-bit CPUs (Apple silicon).
	cacheLineSize = 128
)

// ErrInvalidNodeID is returned by [NewNode] when the node ID is negative or doesn't fit in the
// node bits.
var ErrInvalidNodeID = errors.New("snowid: invalid node ID")

// Node generates IDs for one node ID. It is safe for concurrent use and needs no lock.
//
// Give every Node that runs at the same time its own node ID. Two nodes with the same node ID
// can generate the same IDs.
//
// Use [NewNode] to create a Node, and don't copy it.
type Node struct {
	// state is the last position that was handed out. See generate.go.
	state atomic.Uint64

	// The fields below never change after NewNode.
	epoch        int64  // Unix time in milliseconds
	nodePrefix   uint64 // the node ID, shifted into place
	sequenceMask uint64
	sequenceBits uint8

	// Keep the state of two nodes on different cache lines, so goroutines that use different
	// nodes don't slow each other down.
	_ [cacheLineSize]byte
}

// Parts holds the three parts of an ID.
type Parts struct {
	// Timestamp is the number of milliseconds since the epoch. [Node.Time] converts it to a
	// time.Time.
	Timestamp int64
	// NodeID is the node ID of the generator.
	NodeID int
	// Sequence is the position of the ID within its millisecond.
	Sequence int
}

// NewNode creates a Node. The node ID must be from 0 to 1023, or to the limit set by
// [WithNodeBits].
//
// It returns [ErrInvalidNodeID], [ErrInvalidNodeBits] or [ErrInvalidEpoch] when a setting is out
// of range.
func NewNode(nodeID int, opts ...Option) (*Node, error) {
	cfg := config{nodeBits: defaultNodeBits, epoch: time.UnixMilli(defaultEpoch)}
	for _, opt := range opts {
		opt(&cfg)
	}

	err := cfg.validate(time.Now())
	if err != nil {
		return nil, err
	}

	maxNodeID := 1<<cfg.nodeBits - 1
	if nodeID < 0 || nodeID > maxNodeID {
		return nil, fmt.Errorf("%w: %d is not between 0 and %d", ErrInvalidNodeID, nodeID, maxNodeID)
	}

	sequenceBits := timestampShift - cfg.nodeBits

	return &Node{
		epoch:        cfg.epoch.UnixMilli(),
		nodePrefix:   uint64(nodeID) << sequenceBits,
		sequenceMask: 1<<sequenceBits - 1,
		sequenceBits: uint8(sequenceBits), // #nosec G115 -- from 6 to 16
	}, nil
}

// NodeID returns the node ID.
func (n *Node) NodeID() int {
	return int(n.nodePrefix >> n.sequenceBits) // #nosec G115 -- at most 16 bits
}

// NodeBits returns the number of bits that hold the node ID.
func (n *Node) NodeBits() int {
	return timestampShift - int(n.sequenceBits)
}

// MaxNodeID returns the largest node ID that fits in the node bits.
func (n *Node) MaxNodeID() int {
	return 1<<n.NodeBits() - 1
}

// MaxSequence returns the largest sequence number. A millisecond has MaxSequence()+1 IDs.
func (n *Node) MaxSequence() int {
	return int(n.sequenceMask) // #nosec G115 -- at most 16 bits
}

// Epoch returns the time that timestamps count from.
func (n *Node) Epoch() time.Time {
	return time.UnixMilli(n.epoch).UTC()
}

// Decompose splits an ID into its parts. The ID must come from a node with the same number of
// node bits.
func (n *Node) Decompose(id uint64) Parts {
	return Parts{
		Timestamp: timestampOf(id),
		NodeID:    int(id >> n.sequenceBits & (1<<n.NodeBits() - 1)), // #nosec G115 -- at most 16 bits
		Sequence:  int(id & n.sequenceMask),                          // #nosec G115 -- at most 16 bits
	}
}

// Time returns the time in an ID, in UTC. The ID must come from a node with the same epoch.
func (n *Node) Time(id uint64) time.Time {
	return time.UnixMilli(n.epoch + timestampOf(id)).UTC()
}

func timestampOf(id uint64) int64 {
	return int64(id >> timestampShift)
}
