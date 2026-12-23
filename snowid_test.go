package snowid

import (
	"errors"
	"math"
	"testing"
	"time"
)

// exampleID is the ID in the README diagram.
const exampleID = 151819733950271234

func TestNewNode(t *testing.T) {
	now := time.Now()

	tests := []struct {
		name   string
		nodeID int
		opts   []Option
		want   error
	}{
		{"smallest node ID", 0, nil, nil},
		{"largest node ID", 1023, nil, nil},
		{"negative node ID", -1, nil, ErrInvalidNodeID},
		{"node ID too large", 1024, nil, ErrInvalidNodeID},
		// A conversion to uint16 would turn this into the valid node ID 1.
		{"node ID far too large", 1<<16 + 1, nil, ErrInvalidNodeID},
		{"largest node ID with 6 bits", 63, []Option{WithNodeBits(6)}, nil},
		{"node ID too large for 6 bits", 64, []Option{WithNodeBits(6)}, ErrInvalidNodeID},
		{"largest node ID with 16 bits", 65535, []Option{WithNodeBits(16)}, nil},
		{"node ID too large for 16 bits", 65536, []Option{WithNodeBits(16)}, ErrInvalidNodeID},
		{"too few node bits", 1, []Option{WithNodeBits(5)}, ErrInvalidNodeBits},
		{"too many node bits", 1, []Option{WithNodeBits(17)}, ErrInvalidNodeBits},
		{"negative node bits", 1, []Option{WithNodeBits(-1)}, ErrInvalidNodeBits},
		{"epoch now", 1, []Option{WithEpoch(now)}, nil},
		{"epoch in the future", 1, []Option{WithEpoch(now.Add(time.Minute))}, ErrInvalidEpoch},
		{"Unix epoch", 1, []Option{WithEpoch(time.Unix(0, 0))}, nil},
		{"epoch 150 years ago", 1, []Option{WithEpoch(now.AddDate(-150, 0, 0))}, ErrInvalidEpoch},
		{"zero epoch", 1, []Option{WithEpoch(time.Time{})}, ErrInvalidEpoch},
		// These overflow an int64 of milliseconds.
		{"latest epoch", 1, []Option{WithEpoch(time.Unix(math.MaxInt64, 0))}, ErrInvalidEpoch},
		{"earliest epoch", 1, []Option{WithEpoch(time.Unix(math.MinInt64, 0))}, ErrInvalidEpoch},
		{"last option wins", 1023, []Option{WithNodeBits(6), WithNodeBits(10)}, nil},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			node, err := NewNode(tt.nodeID, tt.opts...)
			if !errors.Is(err, tt.want) {
				t.Fatalf("error = %v, want %v", err, tt.want)
			}

			if (node == nil) != (err != nil) {
				t.Fatalf("node = %v with error %v", node, err)
			}

			if node != nil && node.NodeID() != tt.nodeID {
				t.Errorf("NodeID() = %d, want %d", node.NodeID(), tt.nodeID)
			}
		})
	}
}

func TestConfigEpochLimits(t *testing.T) {
	now := time.UnixMilli(5_000_000_000_000)

	tests := []struct {
		name  string
		epoch time.Time
		want  error
	}{
		{"now", now, nil},
		{"1 ms in the future", now.Add(time.Millisecond), ErrInvalidEpoch},
		{"oldest that fits", now.Add(-maxTimestamp * time.Millisecond), nil},
		{"1 ms too old", now.Add(-(maxTimestamp + 1) * time.Millisecond), ErrInvalidEpoch},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := config{nodeBits: defaultNodeBits, epoch: tt.epoch}

			err := cfg.validate(now)
			if !errors.Is(err, tt.want) {
				t.Errorf("error = %v, want %v", err, tt.want)
			}
		})
	}
}

func TestNodeSettings(t *testing.T) {
	node := newTestNode(t, 7)

	if node.NodeBits() != 10 || node.MaxNodeID() != 1023 || node.MaxSequence() != 4095 {
		t.Errorf("default layout = %d bits, node ID up to %d, sequence up to %d",
			node.NodeBits(), node.MaxNodeID(), node.MaxSequence())
	}

	want := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	if node.Epoch() != want {
		t.Errorf("default epoch = %v, want %v", node.Epoch(), want)
	}

	// The epoch counts in whole milliseconds.
	epoch := time.Date(2020, 1, 1, 0, 0, 0, 1_999_999, time.FixedZone("", 3600))

	node = newTestNode(t, 7, WithEpoch(epoch))
	if want := epoch.Truncate(time.Millisecond).UTC(); node.Epoch() != want {
		t.Errorf("Epoch() = %v, want %v", node.Epoch(), want)
	}
}

func TestAllNodeBits(t *testing.T) {
	for nodeBits := minNodeBits; nodeBits <= maxNodeBits; nodeBits++ {
		maxNodeID := 1<<nodeBits - 1
		maxSequence := 1<<(22-nodeBits) - 1

		node := newTestNode(t, maxNodeID, WithNodeBits(nodeBits))
		if node.NodeBits() != nodeBits || node.NodeID() != maxNodeID ||
			node.MaxNodeID() != maxNodeID || node.MaxSequence() != maxSequence {
			t.Errorf("%d node bits: got %d bits, node ID %d of %d, sequence up to %d", nodeBits,
				node.NodeBits(), node.NodeID(), node.MaxNodeID(), node.MaxSequence())
		}

		want := Parts{Timestamp: maxTimestamp, NodeID: maxNodeID, Sequence: maxSequence}
		if got := node.Decompose(math.MaxUint64); got != want {
			t.Errorf("%d node bits: Decompose(MaxUint64) = %+v, want %+v", nodeBits, got, want)
		}

		// Compose the same parts again.
		if got := node.idAt(maxTimestamp<<node.sequenceBits | node.sequenceMask); got != math.MaxUint64 {
			t.Errorf("%d node bits: largest ID = %d, want MaxUint64", nodeBits, got)
		}
	}
}

// TestDecomposeMatchesRust uses results of the Rust crate snowid 3.1.0.
func TestDecomposeMatchesRust(t *testing.T) {
	tests := []struct {
		nodeBits int
		id       uint64
		want     Parts
	}{
		{6, exampleID, Parts{36196645248, 0, 3842}},
		{6, 0xDEADBEEFCAFEF00D, Parts{3825590845227, 62, 61453}},
		{6, math.MaxInt64, Parts{2199023255551, 63, 65535}},
		{8, exampleID, Parts{36196645248, 0, 3842}},
		{8, 0xDEADBEEFCAFEF00D, Parts{3825590845227, 251, 12301}},
		{8, math.MaxInt64, Parts{2199023255551, 255, 16383}},
		{10, exampleID, Parts{36196645248, 0, 3842}},
		{10, 0xDEADBEEFCAFEF00D, Parts{3825590845227, 1007, 13}},
		{10, math.MaxInt64, Parts{2199023255551, 1023, 4095}},
		{12, exampleID, Parts{36196645248, 3, 770}},
		{12, 0xDEADBEEFCAFEF00D, Parts{3825590845227, 4028, 13}},
		{12, math.MaxInt64, Parts{2199023255551, 4095, 1023}},
		{16, exampleID, Parts{36196645248, 60, 2}},
		{16, 0xDEADBEEFCAFEF00D, Parts{3825590845227, 64448, 13}},
		{16, math.MaxInt64, Parts{2199023255551, 65535, 63}},
	}

	for _, tt := range tests {
		node := newTestNode(t, 1, WithNodeBits(tt.nodeBits))
		if got := node.Decompose(tt.id); got != tt.want {
			t.Errorf("%d node bits: Decompose(%d) = %+v, want %+v", tt.nodeBits, tt.id, got, tt.want)
		}
	}
}

func TestTime(t *testing.T) {
	node := newTestNode(t, 1)

	want := time.Date(2025, 2, 22, 22, 37, 25, 248_000_000, time.UTC)
	if got := node.Time(exampleID); got != want {
		t.Errorf("Time = %v, want %v", got, want)
	}

	if got := node.Time(0); got != node.Epoch() {
		t.Errorf("Time(0) = %v, want the epoch", got)
	}

	// Both limits are in the README.
	if got := node.Time(math.MaxInt64).Year(); got != 2093 {
		t.Errorf("IDs fit in a signed 64-bit integer until %d, want 2093", got)
	}

	if got := node.Time(math.MaxUint64).Year(); got != 2163 {
		t.Errorf("timestamps last until %d, want 2163", got)
	}

	epoch := time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC)

	node = newTestNode(t, 1, WithEpoch(epoch))
	if got, want := node.Time(exampleID), epoch.Add(36196645248*time.Millisecond); got != want {
		t.Errorf("Time with a custom epoch = %v, want %v", got, want)
	}
}

func FuzzDecompose(f *testing.F) {
	f.Add(uint64(0), 6)
	f.Add(uint64(exampleID), 10)
	f.Add(uint64(math.MaxInt64), 12)
	f.Add(uint64(math.MaxUint64), 16)

	f.Fuzz(func(t *testing.T, id uint64, nodeBits int) {
		if nodeBits < minNodeBits || nodeBits > maxNodeBits {
			t.Skip()
		}

		node := newTestNode(t, 0, WithNodeBits(nodeBits))
		parts := node.Decompose(id)

		if parts.NodeID < 0 || parts.NodeID > node.MaxNodeID() {
			t.Errorf("node ID %d is out of range", parts.NodeID)
		}

		if parts.Sequence < 0 || parts.Sequence > node.MaxSequence() {
			t.Errorf("sequence %d is out of range", parts.Sequence)
		}

		// Put the ID back together with arithmetic instead of shifts.
		sequences := uint64(node.MaxSequence()) + 1
		nodes := uint64(node.MaxNodeID()) + 1

		got := (uint64(parts.Timestamp)*nodes+uint64(parts.NodeID))*sequences + uint64(parts.Sequence)
		if got != id {
			t.Errorf("parts %+v make ID %d, want %d", parts, got, id)
		}
	})
}
