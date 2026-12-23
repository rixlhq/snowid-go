package snowid

import "time"

// The state of a node is one number, its position: timestamp<<sequenceBits | sequence. The
// position after the last sequence of a millisecond is sequence 0 of the next millisecond, so
// "the next ID, in the next millisecond if this one is full" is a plain +1.
//
// Generate reserves a position with one atomic add, which never fails or retries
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
		return n.catchUp(floor)
	}

	return position
}

// catchUp reserves a position for a node that is behind the clock. It is floor, the first position
// of the current millisecond.
func (n *Node) catchUp(floor uint64) uint64 {
	for {
		current := n.state.Load()
		if current+1 >= floor {
			// Another goroutine caught up.
			return n.state.Add(1)
		}

		if n.state.CompareAndSwap(current, floor) {
			return floor
		}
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
