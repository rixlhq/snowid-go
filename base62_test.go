package snowid

import (
	"errors"
	"math"
	"math/big"
	"strings"
	"testing"
)

// base62Vectors comes from the Rust crate snowid 3.1.0.
var base62Vectors = []struct {
	id   uint64
	text string
}{
	{0, "0"},
	{1, "1"},
	{9, "9"},
	{10, "A"},
	{35, "Z"},
	{36, "a"},
	{61, "z"},
	{62, "10"},
	{63, "11"},
	{3843, "zz"},
	{3844, "100"},
	{exampleID, "BDKpYLONVK"},
	{839299365868340223, "zzzzzzzzzz"}, // 62^10 - 1
	{839299365868340224, "10000000000"},
	{839299365868340225, "10000000001"},
	{math.MaxInt64, "AzL8n0Y58m7"},
	{math.MaxInt64 + 1, "AzL8n0Y58m8"},
	{math.MaxUint64 - 1, "LygHa16AHYE"},
	{math.MaxUint64, "LygHa16AHYF"},
}

func TestBase62MatchesRust(t *testing.T) {
	for _, tt := range base62Vectors {
		if got := EncodeBase62(tt.id); got != tt.text {
			t.Errorf("EncodeBase62(%d) = %q, want %q", tt.id, got, tt.text)
		}

		if got := string(AppendBase62([]byte("id="), tt.id)); got != "id="+tt.text {
			t.Errorf("AppendBase62(%d) = %q, want %q", tt.id, got, "id="+tt.text)
		}

		got, err := DecodeBase62(tt.text)
		if err != nil || got != tt.id {
			t.Errorf("DecodeBase62(%q) = %d, %v, want %d", tt.text, got, err, tt.id)
		}
	}

	if got := len(EncodeBase62(math.MaxUint64)); got != MaxBase62Len {
		t.Errorf("longest string has %d characters, want %d", got, MaxBase62Len)
	}
}

// TestDecodeBase62 has inputs that the Rust crate snowid 3.1.0 accepts and rejects.
func TestDecodeBase62(t *testing.T) {
	tests := []struct {
		text string
		want uint64
		err  error
	}{
		{"00000000000000", 0, nil},
		{"00000BDKpYLONVK", exampleID, nil},
		{strings.Repeat("0", 100) + "LygHa16AHYF", math.MaxUint64, nil},
		{"", 0, ErrBase62Empty},
		{"LygHa16AHYG", 0, ErrBase62Overflow},
		{"zzzzzzzzzzz", 0, ErrBase62Overflow},
		{"zzzzzzzzzzzz", 0, ErrBase62Overflow},
		// 62^11 and more. The low 64 bits of 4 * 62^k are 0 for a large k.
		{"100000000000", 0, ErrBase62Overflow},
		{"4" + strings.Repeat("0", 100), 0, ErrBase62Overflow},
		{"BDKpYLONV!", 0, ErrBase62Character},
		{" BDKpYLONVK", 0, ErrBase62Character},
		{"BDKpYLONVK\n", 0, ErrBase62Character},
		{"BDKp-LONVK", 0, ErrBase62Character},
		{"BDKp_LONVK", 0, ErrBase62Character},
		{"+1", 0, ErrBase62Character},
		{"-1", 0, ErrBase62Character},
		{"é", 0, ErrBase62Character},
		{"zzzzzzzzzzzz!", 0, ErrBase62Character},
		{"/", 0, ErrBase62Character},
		{":", 0, ErrBase62Character},
		{"@", 0, ErrBase62Character},
		{"[", 0, ErrBase62Character},
		{"`", 0, ErrBase62Character},
		{"{", 0, ErrBase62Character},
	}

	for _, tt := range tests {
		got, err := DecodeBase62(tt.text)
		if got != tt.want || !errors.Is(err, tt.err) {
			t.Errorf("DecodeBase62(%q) = %d, %v, want %d, %v", tt.text, got, err, tt.want, tt.err)
		}
	}
}

func TestDecodeBase62ErrorShowsCharacter(t *testing.T) {
	_, err := DecodeBase62("BDKp-LONVK")

	want := `snowid: invalid Base62 character: '-' at index 4`
	if err == nil || err.Error() != want {
		t.Errorf("error = %v, want %s", err, want)
	}
}

func TestGenerateBase62(t *testing.T) {
	node := newTestNode(t, 42)
	before := node.Generate()

	id, err := DecodeBase62(node.GenerateBase62())
	if err != nil {
		t.Fatal(err)
	}

	if after := node.Generate(); id <= before || id >= after {
		t.Errorf("ID = %d, want between %d and %d", id, before, after)
	}

	if got := node.Decompose(id).NodeID; got != 42 {
		t.Errorf("node ID = %d, want 42", got)
	}
}

func TestBase62Allocations(t *testing.T) {
	node := newTestNode(t, 1)
	buf := make([]byte, 0, MaxBase62Len)

	if got := testing.AllocsPerRun(100, func() { AppendBase62(buf, node.Generate()) }); got != 0 {
		t.Errorf("AppendBase62 allocates %v times, want 0", got)
	}

	if got := testing.AllocsPerRun(100, func() { _, _ = DecodeBase62("BDKpYLONVK") }); got != 0 {
		t.Errorf("DecodeBase62 allocates %v times, want 0", got)
	}
}

func FuzzBase62RoundTrip(f *testing.F) {
	for _, tt := range base62Vectors {
		f.Add(tt.id)
	}

	f.Fuzz(func(t *testing.T, id uint64) {
		text := EncodeBase62(id)

		got, err := DecodeBase62(text)
		if err != nil || got != id {
			t.Errorf("%d became %q and then %d, %v", id, text, got, err)
		}

		if len(text) > MaxBase62Len || len(text) > 1 && text[0] == '0' {
			t.Errorf("EncodeBase62(%d) = %q, which is too long", id, text)
		}
	})
}

// FuzzDecodeBase62 compares DecodeBase62 with math/big, which orders the letters the other way
// around: lowercase first.
func FuzzDecodeBase62(f *testing.F) {
	for _, text := range []string{"", "0", "LygHa16AHYF", "LygHa16AHYG", "00zz", "+1", "1_0", "é"} {
		f.Add(text)
	}

	f.Fuzz(func(t *testing.T, text string) {
		want, err := referenceDecodeBase62(text)

		got, gotErr := DecodeBase62(text)
		if got != want || !errors.Is(gotErr, err) {
			t.Errorf("DecodeBase62(%q) = %d, %v, want %d, %v", text, got, gotErr, want, err)
		}
	})
}

func referenceDecodeBase62(text string) (uint64, error) {
	if text == "" {
		return 0, ErrBase62Empty
	}

	swapped := []byte(text)
	for i, c := range swapped {
		if !strings.ContainsRune(base62Alphabet, rune(c)) {
			return 0, ErrBase62Character
		}

		if c >= 'A' {
			swapped[i] = c ^ ' ' // switch between uppercase and lowercase
		}
	}

	value, ok := new(big.Int).SetString(string(swapped), base62)
	if !ok {
		return 0, ErrBase62Character
	}

	if !value.IsUint64() {
		return 0, ErrBase62Overflow
	}

	return value.Uint64(), nil
}
