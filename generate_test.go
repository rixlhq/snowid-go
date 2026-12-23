package snowid

import (
	"errors"
	"fmt"
	"sync"
	"testing"
	"time"
)

func TestNode_Generate(t *testing.T) {
	node, err := NewNode(1)
	if err != nil {
		t.Fatalf("failed to create node: %v", err)
	}

	// Generate multiple IDs
	ids := make([]uint64, 0, 100)

	for range 100 {
		id, err := node.Generate()
		if err != nil {
			t.Errorf("failed to generate ID: %v", err)
		}

		ids = append(ids, id)
	}

	// Check uniqueness
	seen := make(map[uint64]bool)
	for _, id := range ids {
		if seen[id] {
			t.Error("generated duplicate ID")
		}

		seen[id] = true
	}

	// Check monotonicity
	for i := 1; i < len(ids); i++ {
		if ids[i] <= ids[i-1] {
			t.Error("IDs are not monotonically increasing")
		}
	}
}

func runConcurrentTest(t *testing.T, workers, idsPerWorker int) {
	t.Helper()
	node, err := NewNode(1)
	if err != nil {
		t.Fatalf("failed to create node: %v", err)
	}

	var wg sync.WaitGroup

	idChan := make(chan uint64, workers*idsPerWorker)
	errChan := make(chan error, workers)

	start := time.Now()
	// Generate IDs concurrently
	for range workers {
		wg.Go(func() {
			for range idsPerWorker {
				id, err := node.Generate()
				if err != nil {
					// Use non-blocking send or just log
					select {
					case errChan <- err:
					default:
					}

					return
				}

				idChan <- id
			}
		})
	}

	wg.Wait()
	close(idChan)
	close(errChan)

	// Check for errors
	for err := range errChan {
		t.Errorf("error during concurrent generation: %v", err)
	}

	// Verify IDs
	seen := make(map[uint64]bool)

	var ids []uint64

	for id := range idChan {
		if seen[id] {
			t.Errorf("duplicate ID found: %d", id)
		}

		seen[id] = true
		ids = append(ids, id)
	}

	duration := time.Since(start)
	t.Logf("Generated %d unique IDs in %v (%.2f IDs/sec)", len(ids), duration, float64(len(ids))/duration.Seconds())

	// Verify count
	expectedCount := workers * idsPerWorker
	if len(ids) != expectedCount {
		t.Errorf("got %d IDs, want %d", len(ids), expectedCount)
	}
}

func TestNode_GenerateConcurrent(t *testing.T) {
	runConcurrentTest(t, 10, 100)
}

func TestNode_GenerateHighConcurrency(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping high concurrency test in short mode")
	}

	runConcurrentTest(t, 100, 1000)
}

func BenchmarkNode_Generate(b *testing.B) {
	node, err := NewNode(1)
	if err != nil {
		b.Fatalf("failed to create node: %v", err)
	}

	for b.Loop() {
		_, err := node.Generate()
		if err != nil {
			b.Fatalf("failed to generate ID: %v", err)
		}
	}
}

func BenchmarkNode_GenerateParallel(b *testing.B) {
	node, err := NewNode(1)
	if err != nil {
		b.Fatalf("failed to create node: %v", err)
	}

	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			_, err := node.Generate()
			if err != nil {
				b.Fatalf("failed to generate ID: %v", err)
			}
		}
	})
}

func TestNode_SequenceOverflow(t *testing.T) {
	node, err := NewNode(1)
	if err != nil {
		t.Fatalf("failed to create node: %v", err)
	}

	// Set sequence to max value
	node.sequence = node.sequenceMask

	// Generate should still work by waiting for next millisecond
	id, err := node.Generate()
	if err != nil {
		t.Errorf("failed to generate ID after sequence overflow: %v", err)
	}

	// Decompose and verify sequence was reset
	decomposed := node.Decompose(id)
	if decomposed.Sequence > node.MaxSequence() {
		t.Errorf("sequence = %v, want <= %v", decomposed.Sequence, node.MaxSequence())
	}
}

func TestNode_ClockDrift(t *testing.T) {
	node, err := NewNode(1)
	if err != nil {
		t.Fatalf("failed to create node: %v", err)
	}

	epochMs := node.epoch

	// Test 1: Large clock drift should return error
	t.Run("large drift", func(t *testing.T) {
		now := time.Now().UnixMilli()
		timestamp := now - epochMs
		node.time = timestamp + 10 // Set 10ms drift

		id, err := node.Generate()
		if !errors.Is(err, ErrTimeMovedBackwards) {
			t.Errorf("expected ErrTimeMovedBackwards, got %v (id=%v)", err, id)
		}

		if id != 0 {
			t.Errorf("expected id = 0 on error, got %v", id)
		}
	})

	// Test 2: Small clock drift (1ms) should work
	t.Run("small drift", func(t *testing.T) {
		now := time.Now().UnixMilli()
		timestamp := now - epochMs
		node.time = timestamp + 1 // Set 1ms drift
		t.Logf("Current timestamp: %v, Stored timestamp: %v", timestamp, timestamp+1)

		id, err := node.Generate()
		if err != nil {
			t.Errorf("failed to generate ID with small drift: %v (id=%v)", err, id)
			return
		}

		// Verify ID components
		decomposed := node.Decompose(id)
		if decomposed.NodeID != 1 {
			t.Errorf("node ID = %v, want 1 (id=%v)", decomposed.NodeID, id)
		}

		if decomposed.Timestamp != timestamp+1 {
			t.Errorf("timestamp = %v, want %v (id=%v)", decomposed.Timestamp, timestamp+1, id)
		}
	})

	// Test 3: Normal operation after resetting time
	t.Run("normal operation", func(t *testing.T) {
		now := time.Now().UnixMilli()
		timestamp := now - epochMs
		node.time = timestamp
		t.Logf("Set timestamp to: %v", timestamp)

		id, err := node.Generate()
		if err != nil {
			t.Errorf("failed to generate ID in normal operation: %v (id=%v)", err, id)
			return
		}

		decomposed := node.Decompose(id)
		if decomposed.NodeID != 1 {
			t.Errorf("node ID = %v, want 1 (id=%v)", decomposed.NodeID, id)
		}

		if decomposed.Timestamp < timestamp {
			t.Errorf("timestamp = %v, should be >= %v (id=%v)", decomposed.Timestamp, timestamp, id)
		}
	})
}

func TestNode_SequenceWait(t *testing.T) {
	node, err := NewNode(1)
	if err != nil {
		t.Fatalf("failed to create node: %v", err)
	}

	// To trigger the sequence wait loop (busy-wait for next millisecond), we need:
	// 1. n.time == current timestamp
	// 2. n.sequence at max so it overflows to 0
	// 3. Not using mock time (so it uses real time.Now())

	// First, generate an ID to get a valid timestamp
	id, err := node.Generate()
	if err != nil {
		t.Fatalf("failed to generate initial ID: %v", err)
	}

	// Get the timestamp from the ID we just generated
	decomposed := node.Decompose(id)

	// Set sequence to max value (so next increment overflows to 0)
	node.sequence = node.sequenceMask

	// Set node.time to current timestamp so the condition n.time == timestamp is true
	node.time = decomposed.Timestamp

	// Generate should wait for next millisecond and succeed
	id2, err := node.Generate()
	if err != nil {
		t.Fatalf("failed to generate ID with sequence wait: %v", err)
	}

	// Verify sequence was reset to 0
	decomposed2 := node.Decompose(id2)
	if decomposed2.Sequence != 0 {
		t.Errorf("expected sequence reset to 0, got %d", decomposed2.Sequence)
	}

	// Verify timestamp advanced (or at least didn't go backwards)
	if decomposed2.Timestamp < decomposed.Timestamp {
		t.Errorf("timestamp went backwards: %d < %d", decomposed2.Timestamp, decomposed.Timestamp)
	}
}

func TestNode_GenerateStress(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping stress test in short mode")
	}

	runConcurrentTest(t, 50, 10000)
}

func TestNode_MaxTimestampBoundary(t *testing.T) {
	node, err := NewNode(0)
	if err != nil {
		t.Fatalf("failed to create node: %v", err)
	}

	// Set mock time to a value that will result in max timestamp + 1
	mockTime := node.epoch + (1 << timestampBits)
	node.setMockTime(&mockTime)

	// Reset node state
	node.time = 0
	node.sequence = 0

	// Try to generate ID with timestamp beyond limit
	_, err = node.Generate()
	if err == nil {
		t.Error("expected error for timestamp beyond 42-bit limit")
	} else {
		expectedTimestamp := int64(1 << timestampBits)

		expectedError := fmt.Sprintf("timestamp out of range: %d", expectedTimestamp)
		if err.Error() != expectedError {
			t.Errorf("unexpected error message: got %v, want %v", err, expectedError)
		}
	}
}

func TestNode_SequenceOverflowMockMode(t *testing.T) {
	node, err := NewNode(1)
	if err != nil {
		t.Fatalf("failed to create node: %v", err)
	}

	// Set up mock time
	mockTime := node.epoch + 1000 // 1 second after epoch
	node.setMockTime(&mockTime)

	// Set sequence to max value and same timestamp
	node.time = 1000
	node.sequence = node.sequenceMask

	// Generate should return ErrSequenceOverflow in mock mode
	_, err = node.Generate()
	if !errors.Is(err, ErrSequenceOverflow) {
		t.Errorf("expected ErrSequenceOverflow, got %v", err)
	}
}
