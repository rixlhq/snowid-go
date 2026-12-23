package snowid

import (
	"math/rand/v2"
	"slices"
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

	ids := make([]uint64, 3)
	node.GenerateBatch(ids)

	if want := []uint64{node.idAt(last + 2), node.idAt(last + 3), node.idAt(last + 4)}; !slices.Equal(ids, want) {
		t.Errorf("GenerateBatch = %d, want %d", ids, want)
	}

	if id, ok := node.TryGenerate(); ok {
		t.Errorf("TryGenerate = %d, want no ID", id)
	}

	if got := node.TryGenerateBatch(ids); got != 0 {
		t.Errorf("TryGenerateBatch = %d, want 0", got)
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

func TestReserve(t *testing.T) {
	const now = 1000

	node := newTestNode(t, 1, WithNodeBits(maxNodeBits)) // 64 IDs per millisecond
	floor := node.floor(now)

	steps := []struct {
		name       string
		now, count uint64
		want       uint64
	}{
		{"behind the clock", now, 10, floor},
		{"same millisecond", now, 10, floor + 10},
		{"into later milliseconds", now, 200, floor + 20},
		{"ahead of the clock", now, 1, floor + 220},
		{"clock goes back", 0, 1, floor + 221},
		// Position floor+256 is 1004:0, so nothing is skipped.
		{"up to the end of a millisecond", now, 34, floor + 222},
		{"clock reaches the next position", now + 4, 1, floor + 256},
		{"clock passes the state", now + 6, 5, floor + 384},
	}

	for _, step := range steps {
		if got := node.reserve(step.now, step.count); got != step.want {
			t.Errorf("%s: first position = floor+%d, want floor+%d", step.name, got-floor, step.want-floor)
		}

		if got, want := node.state.Load(), step.want+step.count-1; got != want {
			t.Errorf("%s: state = floor+%d, want floor+%d", step.name, got-floor, want-floor)
		}
	}
}

func TestCatchUpAfterAnotherGoroutine(t *testing.T) {
	node := newTestNode(t, 1)
	floor := node.floor(1000)
	node.state.Store(floor + 5)

	if got := node.catchUp(floor, 3); got != floor+6 {
		t.Errorf("first position = floor+%d, want floor+6", got-floor)
	}

	if got := node.state.Load(); got != floor+8 {
		t.Errorf("state = floor+%d, want floor+8", got-floor)
	}
}

func TestAvailable(t *testing.T) {
	const now = 1000

	node := newTestNode(t, 1, WithNodeBits(maxNodeBits)) // 64 IDs per millisecond
	floor := node.floor(now)

	tests := []struct {
		name         string
		current      uint64
		first, count uint64
	}{
		{"new node", 0, floor, 64},
		{"last millisecond is not full", floor - 10, floor, 64},
		{"last millisecond is full", floor - 1, floor, 64},
		{"one used", floor, floor + 1, 63},
		{"one left", floor + 62, floor + 63, 1},
		{"full", floor + 63, floor + 64, 0},
		{"ahead of the clock", floor + 500, floor + 501, 0},
	}

	for _, tt := range tests {
		first, count := node.available(tt.current, now)
		if first != tt.first || count != tt.count {
			t.Errorf("%s: got floor+%d and %d, want floor+%d and %d",
				tt.name, first-floor, count, tt.first-floor, tt.count)
		}
	}
}

func TestFillMatchesIDAt(t *testing.T) {
	for nodeBits := minNodeBits; nodeBits <= maxNodeBits; nodeBits++ {
		node := newTestNode(t, 1<<nodeBits-2, WithNodeBits(nodeBits))
		perMillisecond := node.sequenceMask + 1

		// Start at the first, a middle and the last sequence of a millisecond.
		for _, offset := range []uint64{0, perMillisecond / 2, perMillisecond - 1} {
			first := node.floor(1000) + offset
			ids := make([]uint64, 2*perMillisecond+3)
			node.fill(ids, first)

			for i, id := range ids {
				if want := node.idAt(first + uint64(i)); id != want {
					t.Fatalf("%d node bits, offset %d: ids[%d] = %d, want %d", nodeBits, offset, i, id, want)
				}
			}
		}
	}
}

func TestGenerateBatch(t *testing.T) {
	for nodeBits := minNodeBits; nodeBits <= maxNodeBits; nodeBits++ {
		node := newTestNode(t, 1, WithNodeBits(nodeBits))
		perMillisecond := node.MaxSequence() + 1
		ids := make([]uint64, 0, 100_000)

		for _, size := range []int{0, 1, 2, perMillisecond - 1, perMillisecond, perMillisecond + 1, 1 + rand.IntN(8192)} {
			batch := make([]uint64, size)
			node.GenerateBatch(batch)

			ids = append(ids, batch...)
			ids = append(ids, node.Generate())
		}

		assertIncreasing(t, ids)

		for _, id := range ids {
			if got := node.Decompose(id).NodeID; got != 1 {
				t.Fatalf("%d node bits: node ID = %d, want 1", nodeBits, got)
			}
		}
	}
}

func TestGenerateBatchEmpty(t *testing.T) {
	node := newTestNode(t, 1)
	node.GenerateBatch(nil)

	if got := node.state.Load(); got != 0 {
		t.Errorf("an empty batch moved the state to %d", got)
	}
}

func TestTryGenerateNeverRunsAhead(t *testing.T) {
	node := newTestNode(t, 1, WithNodeBits(maxNodeBits)) // 64 IDs per millisecond
	ids := make([]uint64, 0, 1000)
	refused := 0

	for len(ids) < cap(ids) {
		id, ok := node.TryGenerate()
		if !ok {
			refused++

			continue
		}

		if got, now := node.Time(id), time.Now(); got.After(now) {
			t.Fatalf("Time = %v, but the clock is at %v", got, now)
		}

		ids = append(ids, id)
	}

	assertIncreasing(t, ids)

	if refused == 0 {
		t.Error("TryGenerate never refused, want a refusal in each full millisecond")
	}
}

func TestTryGenerateBatch(t *testing.T) {
	for nodeBits := minNodeBits; nodeBits <= maxNodeBits; nodeBits++ {
		perMillisecond := 1 << (22 - nodeBits)
		tests := []struct{ size, want int }{
			{0, 0},
			{1, 1},
			{perMillisecond, perMillisecond},
			{perMillisecond + 1, perMillisecond},
			{3 * perMillisecond, perMillisecond},
		}

		for _, tt := range tests {
			// A new node always has a whole millisecond left.
			node := newTestNode(t, 1, WithNodeBits(nodeBits))
			ids := make([]uint64, tt.size)

			got := node.TryGenerateBatch(ids)
			if got != tt.want {
				t.Fatalf("%d node bits: wrote %d of %d, want %d", nodeBits, got, tt.size, tt.want)
			}

			assertIncreasing(t, ids[:got])

			for i, id := range ids[got:] {
				if id != 0 {
					t.Fatalf("%d node bits: ids[%d] was written", nodeBits, got+i)
				}
			}
		}
	}
}

func TestTryGenerateRecovers(t *testing.T) {
	node := newTestNode(t, 1)
	node.state.Store(node.floor(node.now() + 5))

	if _, ok := node.TryGenerate(); ok {
		t.Fatal("TryGenerate returned an ID ahead of the clock")
	}

	deadline := time.Now().Add(5 * time.Second)

	for time.Now().Before(deadline) {
		if _, ok := node.TryGenerate(); ok {
			return
		}

		time.Sleep(time.Millisecond)
	}

	t.Error("TryGenerate didn't recover after the clock caught up")
}

func TestNoAllocations(t *testing.T) {
	node := newTestNode(t, 1)
	ids := make([]uint64, 5000)

	for name, run := range map[string]func(){
		"Generate":         func() { node.Generate() },
		"GenerateBatch":    func() { node.GenerateBatch(ids) },
		"TryGenerate":      func() { node.TryGenerate() },
		"TryGenerateBatch": func() { node.TryGenerateBatch(ids) },
		"Decompose":        func() { node.Decompose(exampleID) },
		"Time":             func() { node.Time(exampleID) },
	} {
		if got := testing.AllocsPerRun(100, run); got != 0 {
			t.Errorf("%s allocates %v times, want 0", name, got)
		}
	}
}
