package snowid

import (
	"errors"
	"fmt"
	"time"
)

const (
	minNodeBits     = 6
	maxNodeBits     = 16
	defaultNodeBits = 10

	// defaultEpoch is 2024-01-01 00:00:00 UTC as Unix time in milliseconds.
	defaultEpoch = 1_704_067_200_000
)

var (
	// ErrInvalidNodeBits is returned by [NewNode] when the number of node bits is not between 6
	// and 16.
	ErrInvalidNodeBits = errors.New("snowid: invalid node bits")

	// ErrInvalidEpoch is returned by [NewNode] when the epoch is in the future or too old for a
	// 42-bit timestamp, which holds about 139 years.
	ErrInvalidEpoch = errors.New("snowid: invalid epoch")
)

// Option changes a setting of [NewNode].
//
// Use the same options everywhere. IDs made with a different epoch or number of node bits can't
// be compared or decoded correctly.
type Option func(*config)

type config struct {
	nodeBits int
	epoch    time.Time
}

// WithNodeBits sets how many bits hold the node ID, from 6 to 16. The sequence gets the rest of
// the 22 bits, so more nodes means fewer IDs per millisecond. The default is 10: 1,024 nodes
// with 4,096 IDs per millisecond each.
func WithNodeBits(bits int) Option {
	return func(c *config) { c.nodeBits = bits }
}

// WithEpoch sets the time that timestamps count from, in whole milliseconds. The default is
// 2024-01-01 UTC.
func WithEpoch(epoch time.Time) Option {
	return func(c *config) { c.epoch = epoch }
}

func (c *config) validate(now time.Time) error {
	if c.nodeBits < minNodeBits || c.nodeBits > maxNodeBits {
		return fmt.Errorf("%w: %d is not between %d and %d",
			ErrInvalidNodeBits, c.nodeBits, minNodeBits, maxNodeBits)
	}

	// Compare times, not milliseconds, which overflow for extreme dates.
	oldest := time.UnixMilli(now.UnixMilli() - maxTimestamp)
	if c.epoch.After(now) || c.epoch.Before(oldest) {
		return fmt.Errorf("%w: %s is not between %s and now",
			ErrInvalidEpoch, c.epoch.UTC().Format(time.RFC3339), oldest.UTC().Format(time.RFC3339))
	}

	return nil
}
