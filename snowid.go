// Package snowid implements a distributed unique ID generator inspired by Twitter's Snowflake
// but with extended 42-bit timestamp like Discord for longer epoch time.
//
// A SnowID is composed of:
//   - 42 bits for time in milliseconds (gives us 139 years)
//   - 10 bits for node ID (gives us 1024 nodes)
//   - 12 bits for sequence number (4096 unique IDs per millisecond per node)
package snowid

import (
	"errors"
	"fmt"
	"sync"
	"time"
)

const (
	// Bit lengths of SnowID ID parts.
	timestampBits uint8 = 42 // Extended from Twitter's 41 bits to Discord's 42 bits
	nodeIDBits    uint8 = 10
	sequenceBits  uint8 = 12

	// Max values for SnowID ID parts.
	maxNodeID   = int64(-1) ^ (int64(-1) << nodeIDBits)   // 1023
	maxSequence = int64(-1) ^ (int64(-1) << sequenceBits) // 4095

	// Bit shifts for composing SnowID ID.
	timestampLeftShift = nodeIDBits + sequenceBits
	nodeIDShift        = sequenceBits

	// Time constants.
	millisecond = int64(time.Millisecond / time.Nanosecond)

	// Pre-calculated masks and limits.
	timestampMask = uint64((1 << timestampBits) - 1)
	nodeIDMask    = uint64((1 << nodeIDBits) - 1)
	sequenceMask  = uint64((1 << sequenceBits) - 1)
	maxTimestamp  = 1 << timestampBits
)

var (
	ErrTimeMovedBackwards = errors.New("time has moved backwards")
	ErrInvalidNodeID      = errors.New("node ID must be between 0 and 1023")
	ErrSequenceOverflow   = errors.New("sequence overflow")
	ErrInvalidEpoch       = errors.New("epoch must be a time in the past")

	// Default epoch is set to 2024-01-01 00:00:00 UTC.
	defaultEpoch = time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
)

// Node represents a snowid generator node.
type Node struct {
	mu            sync.Mutex
	epoch         time.Time
	epochMs       int64 // Cached epoch in milliseconds
	nodeID        int64
	shiftedNodeID uint64 // Pre-shifted node ID
	time          int64
	sequence      int64
	mockTime      *int64
}

// Parts holds the three parts of an ID.
type Parts struct {
	Timestamp int64
	NodeID    int64
	Sequence  int64
}

// NewNode creates a new snowid node that can generate unique IDs.
func NewNode(nodeID int64) (*Node, error) {
	return NewNodeWithEpoch(nodeID, defaultEpoch)
}

// NewNodeWithEpoch creates a new snowid node with custom epoch.
func NewNodeWithEpoch(nodeID int64, epoch time.Time) (*Node, error) {
	if nodeID < 0 || nodeID > maxNodeID {
		return nil, ErrInvalidNodeID
	}

	if epoch.After(time.Now()) {
		return nil, ErrInvalidEpoch
	}

	return &Node{
		epoch:         epoch,
		epochMs:       epoch.UnixNano() / millisecond,
		nodeID:        nodeID,
		shiftedNodeID: (uint64(nodeID) & nodeIDMask) << nodeIDShift,
		time:          0,
		sequence:      0,
		mockTime:      nil,
		mu:            sync.Mutex{},
	}, nil
}

// Generate creates and returns a unique snowid ID.
func (n *Node) Generate() (uint64, error) {
	n.mu.Lock()
	defer n.mu.Unlock()

	var now int64
	if n.mockTime != nil {
		now = *n.mockTime
	} else {
		now = time.Now().UnixNano() / millisecond
	}

	timestamp := now - n.epochMs

	// #nosec G115 -- timestamp is validated to be < maxTimestamp before this check
	if uint64(timestamp) >= maxTimestamp {
		return 0, fmt.Errorf("timestamp out of range: %d", timestamp)
	}

	if timestamp < n.time {
		diff := n.time - timestamp
		if diff > 5 { // Tolerance for small clock drifts (e.g. NTP updates)
			return 0, ErrTimeMovedBackwards
		}

		timestamp = n.time
	}

	if n.time == timestamp {
		n.sequence = (n.sequence + 1) & int64(sequenceMask)
		if n.sequence == 0 {
			// Sequence overflow - need to wait for next millisecond
			if n.mockTime != nil {
				// In mock mode, cannot wait for time to advance
				return 0, ErrSequenceOverflow
			}

			for timestamp <= n.time {
				now = time.Now().UnixNano() / millisecond
				timestamp = now - n.epochMs
			}
		}
	} else {
		n.sequence = 0
	}

	n.time = timestamp

	return n.createID(timestamp, n.sequence), nil
}

// Decompose extracts the timestamp, node ID and sequence from a snowid ID.
func (n *Node) Decompose(id uint64) Parts {
	return Parts{
		Timestamp: int64((id >> timestampLeftShift) & timestampMask), // #nosec G115 -- masked to 42 bits
		NodeID:    int64((id >> nodeIDShift) & nodeIDMask),           // #nosec G115 -- masked to 10 bits
		Sequence:  int64(id & sequenceMask),                          // #nosec G115 -- masked to 12 bits
	}
}

// Time returns the time at which the snowid ID was generated.
func (n *Node) Time(id uint64) time.Time {
	decomposed := n.Decompose(id)
	return n.epoch.Add(time.Duration(decomposed.Timestamp) * time.Millisecond)
}

// MaxNodeID returns the maximum allowed node ID (1023 with default 10-bit config).
func (n *Node) MaxNodeID() int64 {
	return maxNodeID
}

// setMockTime sets a mock time for testing purposes.
func (n *Node) setMockTime(t *int64) {
	n.mu.Lock()
	defer n.mu.Unlock()

	n.mockTime = t
}

// createID composes a 64-bit snowid ID from timestamp and sequence.
func (n *Node) createID(timestamp, sequence int64) uint64 {
	// #nosec G115 -- values are masked to their bit ranges, preventing overflow
	return (uint64(timestamp)&timestampMask)<<timestampLeftShift |
		n.shiftedNodeID |
		(uint64(sequence) & sequenceMask)
}
