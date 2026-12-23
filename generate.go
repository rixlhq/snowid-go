package snowid

import (
	"errors"
	"fmt"
	"time"
)

var (
	ErrTimeMovedBackwards = errors.New("time has moved backwards")
	ErrSequenceOverflow   = errors.New("sequence overflow")
)

// Generate creates and returns a unique snowid ID.
func (n *Node) Generate() (uint64, error) {
	n.mu.Lock()
	defer n.mu.Unlock()

	var now int64
	if n.mockTime != nil {
		now = *n.mockTime
	} else {
		now = time.Now().UnixMilli()
	}

	timestamp := now - n.epoch
	if timestamp < 0 || timestamp > maxTimestamp {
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
		n.sequence = (n.sequence + 1) & n.sequenceMask
		if n.sequence == 0 {
			// Sequence overflow - need to wait for next millisecond
			if n.mockTime != nil {
				// In mock mode, cannot wait for time to advance
				return 0, ErrSequenceOverflow
			}

			for timestamp <= n.time {
				timestamp = time.Now().UnixMilli() - n.epoch
			}
		}
	} else {
		n.sequence = 0
	}

	n.time = timestamp

	return uint64(timestamp)<<timestampShift | n.nodePrefix | n.sequence, nil
}

// setMockTime sets a mock time for testing purposes.
func (n *Node) setMockTime(t *int64) {
	n.mu.Lock()
	defer n.mu.Unlock()

	n.mockTime = t
}
