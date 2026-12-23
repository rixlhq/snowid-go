package snowid

import (
	"errors"
	"fmt"
	"math/bits"
)

// MaxBase62Len is the length of the longest Base62 string that [EncodeBase62] returns. Use it to
// size a buffer for [AppendBase62].
const MaxBase62Len = 11

const (
	base62          = 62
	base62Alphabet  = "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz"
	notABase62Digit = 0xFF
)

var (
	// ErrBase62Empty is returned by [DecodeBase62] for an empty string.
	ErrBase62Empty = errors.New("snowid: empty Base62 string")

	// ErrBase62Character is returned by [DecodeBase62] when the string has a character other than
	// 0-9, A-Z and a-z.
	ErrBase62Character = errors.New("snowid: invalid Base62 character")

	// ErrBase62Overflow is returned by [DecodeBase62] when the value doesn't fit in a uint64.
	ErrBase62Overflow = errors.New("snowid: Base62 value is too large")
)

// base62Digits maps a byte to its value, or to notABase62Digit.
var base62Digits = func() [256]uint8 {
	var digits [256]uint8
	for i := range digits {
		digits[i] = notABase62Digit
	}

	for value := range uint8(base62) {
		digits[base62Alphabet[value]] = value
	}

	return digits
}()

// GenerateBase62 returns a new ID as a Base62 string. It is short for
// EncodeBase62(n.Generate()).
func (n *Node) GenerateBase62() string {
	return EncodeBase62(n.Generate())
}

// EncodeBase62 returns id as a Base62 string with the digits 0-9, A-Z and a-z, in that order.
func EncodeBase62(id uint64) string {
	var buf [MaxBase62Len]byte

	return string(buf[encodeBase62(&buf, id):])
}

// AppendBase62 appends id as Base62 to dst and returns the longer slice. It doesn't allocate when
// dst has room for [MaxBase62Len] more bytes.
func AppendBase62(dst []byte, id uint64) []byte {
	var buf [MaxBase62Len]byte

	return append(dst, buf[encodeBase62(&buf, id):]...)
}

// encodeBase62 writes id to the end of buf and returns the index of the first digit.
func encodeBase62(buf *[MaxBase62Len]byte, id uint64) int {
	i := len(buf)

	for {
		i--
		buf[i] = base62Alphabet[id%base62]
		id /= base62

		if id == 0 || i == 0 {
			return i
		}
	}
}

// DecodeBase62 returns the ID in a Base62 string. Leading zeros are allowed.
//
// It returns [ErrBase62Empty], [ErrBase62Character] or [ErrBase62Overflow] when the string isn't
// a valid ID.
func DecodeBase62(s string) (uint64, error) {
	if s == "" {
		return 0, ErrBase62Empty
	}

	var (
		id       uint64
		overflow uint64 // not zero after the value stops fitting
	)

	for i := range len(s) {
		digit := base62Digits[s[i]]
		if digit == notABase62Digit {
			return 0, fmt.Errorf("%w: %q at index %d", ErrBase62Character, s[i], i)
		}

		high, low := bits.Mul64(id, base62)
		sum, carry := bits.Add64(low, uint64(digit), 0)
		id = sum
		overflow |= high | carry
	}

	if overflow != 0 {
		return 0, ErrBase62Overflow
	}

	return id, nil
}
