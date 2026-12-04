package base62encoder

import (
	"bytes"
	"errors"
	"strings"
	"testing"
)

func TestEncodeEmpty(t *testing.T) {
	got := Encode(nil)
	if got != "" {
		t.Fatalf("Encode(nil) = %q, want %q", got, "")
	}
	got = Encode([]byte{})
	if got != "" {
		t.Fatalf("Encode([]byte{}) = %q, want %q", got, "")
	}
}

func TestDecodeEmpty(t *testing.T) {
	got, err := Decode("")
	if err != nil {
		t.Fatalf("Decode(\"\") error = %v, want nil", err)
	}
	if got == nil {
		t.Fatalf("Decode(\"\") returned nil slice, want non-nil empty slice")
	}
	if len(got) != 0 {
		t.Fatalf("Decode(\"\") = %v, want empty", got)
	}
}

func TestRoundTrip(t *testing.T) {
	cases := [][]byte{
		{0x00},
		{0x00, 0x00},
		{0x00, 0x01},
		{0x01},
		{0xFF},
		{0xDE, 0xAD, 0xBE, 0xEF},
		[]byte("hello, world"),
		[]byte("https://example.org/path?q=1"),
		bytes.Repeat([]byte{0x00}, 4),
		bytes.Repeat([]byte{0xAB}, 32),
		{0x00, 0x00, 0xFF, 0x00, 0x01},
	}
	for _, in := range cases {
		enc := Encode(in)
		dec, err := Decode(enc)
		if err != nil {
			t.Fatalf("Decode(Encode(%v)) error = %v", in, err)
		}
		if !bytes.Equal(dec, in) {
			t.Fatalf("round trip failed: in=%v enc=%q dec=%v", in, enc, dec)
		}
	}
}

func TestEncodeKnownValues(t *testing.T) {
	// These values are pinned so that a change to the alphabet or the
	// leading-zero convention is caught immediately.
	cases := []struct {
		in   []byte
		want string
	}{
		{[]byte{0x00}, "0"},
		{[]byte{0x00, 0x00}, "00"},
		{[]byte{0x01}, "1"},
		{[]byte{0x3D}, "Z"}, // 61 in decimal
		{[]byte{0x3E}, "10"}, // 62 in decimal
	}
	for _, c := range cases {
		got := Encode(c.in)
		if got != c.want {
			t.Errorf("Encode(%v) = %q, want %q", c.in, got, c.want)
		}
	}
}

func TestDecodeKnownValues(t *testing.T) {
	cases := []struct {
		in   string
		want []byte
	}{
		{"0", []byte{0x00}},
		{"00", []byte{0x00, 0x00}},
		{"1", []byte{0x01}},
		{"Z", []byte{0x3D}},
		{"10", []byte{0x3E}},
	}
	for _, c := range cases {
		got, err := Decode(c.in)
		if err != nil {
			t.Fatalf("Decode(%q) error = %v", c.in, err)
		}
		if !bytes.Equal(got, c.want) {
			t.Errorf("Decode(%q) = %v, want %v", c.in, got, c.want)
		}
	}
}

func TestDecodeInvalidCharacter(t *testing.T) {
	bad := []string{"!", "a!", "-1", "abc def", "\n", "=", "a\x00b"}
	for _, s := range bad {
		_, err := Decode(s)
		if !errors.Is(err, ErrInvalidCharacter) {
			t.Errorf("Decode(%q) error = %v, want ErrInvalidCharacter", s, err)
		}
	}
}

func TestDecodeInvalidCharacterAfterLeadingZeros(t *testing.T) {
	// A leading run of zeros followed by a bad byte must still be rejected.
	_, err := Decode("00!")
	if !errors.Is(err, ErrInvalidCharacter) {
		t.Fatalf("Decode(\"00!\") error = %v, want ErrInvalidCharacter", err)
	}
}

func TestEncodeStringAndDecodeString(t *testing.T) {
	in := "round trip"
	enc := EncodeString(in)
	if enc != Encode([]byte(in)) {
		t.Fatalf("EncodeString(%q) = %q, want %q", in, enc, Encode([]byte(in)))
	}
	dec, err := DecodeString(enc)
	if err != nil {
		t.Fatalf("DecodeString(%q) error = %v", enc, err)
	}
	if dec != in {
		t.Fatalf("DecodeString round trip = %q, want %q", dec, in)
	}
}

func TestDecodeStringInvalid(t *testing.T) {
	_, err := DecodeString("not valid!")
	if !errors.Is(err, ErrInvalidCharacter) {
		t.Fatalf("DecodeString error = %v, want ErrInvalidCharacter", err)
	}
}

func TestAlphabetIsURLSafe(t *testing.T) {
	for i := 0; i < len(alphabet); i++ {
		c := alphabet[i]
		if !isURLSafe(c) {
			t.Fatalf("alphabet character %q is not URL safe", c)
		}
	}
}

func isURLSafe(c byte) bool {
	return (c >= '0' && c <= '9') || (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z')
}

func TestEncodeProducesOnlyAlphabetChars(t *testing.T) {
	data := []byte{0x00, 0x01, 0x7F, 0x80, 0xFF, 0x10, 0x20}
	enc := Encode(data)
	for i := 0; i < len(enc); i++ {
		if strings.IndexByte(alphabet, enc[i]) < 0 {
			t.Fatalf("Encode output %q contains non-alphabet byte %q", enc, enc[i])
		}
	}
}

func TestRoundTripLongInput(t *testing.T) {
	// A deterministic pseudo-random-looking payload built without importing
	// math/rand so the test stays reproducible across Go versions.
	in := make([]byte, 256)
	for i := range in {
		in[i] = byte((i*31 + 7) % 256)
	}
	enc := Encode(in)
	dec, err := Decode(enc)
	if err != nil {
		t.Fatalf("Decode error = %v", err)
	}
	if !bytes.Equal(dec, in) {
		t.Fatalf("round trip failed for 256-byte payload")
	}
}
