package snowid

import "time"

// The state of a node is one number, its position: timestamp<<sequenceBits | sequence. The
// position after the last sequence of a millisecond is sequence 0 of the next millisecond, so
// "the next ID, in the next millisecond if this one is full" is a plain +1.
//
// Generate and GenerateBatch reserve positions with one atomic add, which never fails or retries
// when goroutines compete. Only catching up with the clock uses compare-and-swap.
//
// The position only goes up, so IDs are unique and increasing whatever the clock does.

// Generate returns a new ID. Each ID is larger than the ones the node returned before.
//
// It never waits. When a millisecond has no IDs left, Generate moves on to the next one, so under
// sustained load timestamps can run ahead of the clock.
func (n *Node) Generate() uint64 {
	return n.idAt(n.next(n.floor(n.now())))
}

// GenerateBatch fills ids with new IDs in increasing order. It is much faster than calling
// [Node.Generate] in a loop.
//
// Like Generate it never waits, and a batch that doesn't fit in the current millisecond continues
// in the next ones.
func (n *Node) GenerateBatch(ids []uint64) {
	if len(ids) == 0 {
		return
	}

	n.fill(ids, n.reserve(n.now(), uint64(len(ids))))
}

// now returns the current time in milliseconds since the epoch. A clock that is set to a time
// before the epoch counts as the epoch.
func (n *Node) now() uint64 {
	return uint64(max(time.Now().UnixMilli()-n.epoch, 0))
}

// next reserves one position. floor is the first position of the current millisecond.
func (n *Node) next(floor uint64) uint64 {
	position := n.state.Add(1)
	if position < floor {
		// The position is in a past millisecond. Nobody else can get it, so skip it.
		return n.catchUp(floor, 1)
	}

	return position
}

// reserve reserves count positions in a row and returns the first.
func (n *Node) reserve(now, count uint64) uint64 {
	floor := n.floor(now)

	// Check before the add, so a batch never takes and skips positions in the past. The state
	// never goes down, so the check still holds when the add runs.
	if n.state.Load()+1 >= floor {
		return n.state.Add(count) - count + 1
	}

	return n.catchUp(floor, count)
}

// catchUp reserves count positions for a node that is behind the clock. They start at floor, the
// first position of the current millisecond. It returns the first position.
func (n *Node) catchUp(floor, count uint64) uint64 {
	for {
		current := n.state.Load()
		if current+1 >= floor {
			// Another goroutine caught up.
			return n.state.Add(count) - count + 1
		}

		if n.state.CompareAndSwap(current, floor+count-1) {
			return floor
		}
	}
}

// fill writes the IDs for the positions from first on.
func (n *Node) fill(ids []uint64, first uint64) {
	for len(ids) > 0 {
		// IDs in the same millisecond are consecutive numbers.
		left := n.sequenceMask + 1 - first&n.sequenceMask
		count := min(left, uint64(len(ids)))
		id := n.idAt(first)

		for i := range ids[:count] {
			ids[i] = id + uint64(i)
		}

		ids = ids[count:]
		first += count
	}
}

// floor returns the first position of a millisecond.
func (n *Node) floor(timestamp uint64) uint64 {
	return timestamp << n.sequenceBits
}

// idAt returns the ID for a position. After 2163 with the default epoch, the timestamp no longer
// fits and starts again from 0.
func (n *Node) idAt(position uint64) uint64 {
	return position>>n.sequenceBits<<timestampShift | n.nodePrefix | position&n.sequenceMask
}
