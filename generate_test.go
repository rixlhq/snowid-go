package snowid

import (
	"testing"
	"time"
)

// Most tests here call the internal functions that take the time as an argument, so they don't
// depend on the real clock. Moving the state ahead has the same effect as a clock that went back.

func TestGenerateUsesTheClock(t *testing.T) {
	for _, epoch := range []time.Time{
		time.UnixMilli(defaultEpoch),
		time.Unix(0, 0),
		time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC),
	} {
		node := newTestNode(t, 42, WithEpoch(epoch))

		before := time.Now().Truncate(time.Millisecond)
		id := node.Generate()
		after := time.Now()

		if got := node.Time(id); got.Before(before) || got.After(after) {
			t.Errorf("Time = %v, want between %v and %v", got, before, after)
		}

		if got := node.Decompose(id); got.NodeID != 42 || got.Sequence != 0 {
			t.Errorf("first ID = %+v, want node ID 42 and sequence 0", got)
		}
	}
}

func TestGenerateIncreases(t *testing.T) {
	node := newTestNode(t, 1)
	ids := make([]uint64, 20_000)

	for i := range ids {
		ids[i] = node.Generate()
	}

	assertIncreasing(t, ids)
}

func TestNextFillsMillisecondsInOrder(t *testing.T) {
	const now = 1000

	for nodeBits := minNodeBits; nodeBits <= maxNodeBits; nodeBits++ {
		node := newTestNode(t, 1, WithNodeBits(nodeBits))
		perMillisecond := node.MaxSequence() + 1

		// The clock stands still, so the third millisecond comes from logical time.
		for i := range 2*perMillisecond + 1 {
			want := Parts{
				Timestamp: now + int64(i/perMillisecond),
				NodeID:    1,
				Sequence:  i % perMillisecond,
			}
			if got := node.Decompose(node.idAt(node.next(node.floor(now)))); got != want {
				t.Fatalf("%d node bits: ID %d = %+v, want %+v", nodeBits, i, got, want)
			}
		}
	}
}

func TestNextFollowsTheClock(t *testing.T) {
	node := newTestNode(t, 1)

	steps := []struct {
		name string
		now  uint64
		want Parts
	}{
		{"start", 1000, Parts{1000, 1, 0}},
		{"same millisecond", 1000, Parts{1000, 1, 1}},
		{"next millisecond", 1001, Parts{1001, 1, 0}},
		{"clock jumps ahead", 5000, Parts{5000, 1, 0}},
		{"clock goes back", 1000, Parts{5000, 1, 1}},
		{"clock goes back to the epoch", 0, Parts{5000, 1, 2}},
		{"clock is still behind", 4999, Parts{5000, 1, 3}},
		{"clock is level again", 5000, Parts{5000, 1, 4}},
		{"clock is ahead again", 5001, Parts{5001, 1, 0}},
	}

	for _, step := range steps {
		if got := node.Decompose(node.idAt(node.next(node.floor(step.now)))); got != step.want {
			t.Errorf("%s: got %+v, want %+v", step.name, got, step.want)
		}
	}
}

func TestGenerateAfterClockGoesBack(t *testing.T) {
	node := newTestNode(t, 1)

	// The last ID was made an hour ahead of the clock.
	last := node.floor(node.now() + 3_600_000)
	node.state.Store(last)

	if got, want := node.Generate(), node.idAt(last+1); got != want {
		t.Errorf("Generate = %d, want %d", got, want)
	}
}

func TestClockBeforeEpoch(t *testing.T) {
	node := newTestNode(t, 1)
	node.epoch = time.Now().Add(time.Hour).UnixMilli()

	if got := node.now(); got != 0 {
		t.Fatalf("now = %d, want 0", got)
	}

	first, second := node.Generate(), node.Generate()
	if second <= first {
		t.Errorf("second ID %d is not larger than the first ID %d", second, first)
	}

	if got := node.Decompose(second).Timestamp; got != 0 {
		t.Errorf("timestamp = %d, want 0", got)
	}
}

func TestCatchUpAfterAnotherGoroutine(t *testing.T) {
	node := newTestNode(t, 1)
	floor := node.floor(1000)
	node.state.Store(floor + 5)

	if got := node.catchUp(floor); got != floor+6 {
		t.Errorf("first position = floor+%d, want floor+6", got-floor)
	}

	if got := node.state.Load(); got != floor+6 {
		t.Errorf("state = floor+%d, want floor+6", got-floor)
	}
}

func TestNoAllocations(t *testing.T) {
	node := newTestNode(t, 1)

	for name, run := range map[string]func(){
		"Generate":  func() { node.Generate() },
		"Decompose": func() { node.Decompose(exampleID) },
		"Time":      func() { node.Time(exampleID) },
	} {
		if got := testing.AllocsPerRun(100, run); got != 0 {
			t.Errorf("%s allocates %v times, want 0", name, got)
		}
	}
}
