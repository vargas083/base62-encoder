// Package base62encoder provides encoding and decoding of arbitrary byte
// slices to and from a base-62 alphabet that is safe to embed in URLs.
//
// The alphabet is the digits 0-9 followed by lowercase a-z and then
// uppercase A-Z. Because the digits and letters are all ASCII alphanumerics,
// no percent-encoding is required when the output is placed in a URL path
// segment or query value.
package base62encoder

import (
	"errors"
	"math/big"
	"strings"
)

// alphabet is the canonical base-62 alphabet used by this package. The order
// is fixed: changing it would break interoperability with previously encoded
// values, so it is a package constant rather than a parameter.
const alphabet = "0123456789abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ"

// ErrInvalidCharacter is returned by Decode when the input contains a byte
// that is not part of the base-62 alphabet.
var ErrInvalidCharacter = errors.New("base62: input contains a character outside the alphabet")

// decodeTable maps an ASCII byte to its base-62 digit value. Bytes outside
// the alphabet map to 0xFF, which is used as a sentinel for "invalid".
var decodeTable = func() [256]byte {
	var t [256]byte
	for i := range t {
		t[i] = 0xFF
	}
	for i := 0; i < len(alphabet); i++ {
		t[alphabet[i]] = byte(i)
	}
	return t
}()

// Encode converts an arbitrary byte slice into its base-62 representation.
//
// The empty input encodes to the empty string. Non-empty input is treated as
// a big-endian unsigned integer and rendered in the base-62 alphabet; leading
// zero bytes are preserved by prefixing one '0' character per leading zero
// byte. This convention makes Encode/Decode a true bijection over byte
// slices, which a naive big-integer rendering would not be.
func Encode(data []byte) string {
	if len(data) == 0 {
		return ""
	}

	// Count leading zero bytes; each one becomes a literal '0' in the output.
	leadingZeros := 0
	for leadingZeros < len(data) && data[leadingZeros] == 0 {
		leadingZeros++
	}

	// Interpret the remaining bytes as a big-endian unsigned integer.
	n := new(big.Int).SetBytes(data[leadingZeros:])
	if n.Sign() == 0 {
		// The whole input was zeros. Render one '0' per zero byte.
		return strings.Repeat("0", leadingZeros)
	}

	base := big.NewInt(62)
	zero := big.NewInt(0)
	var digits []byte
	mod := new(big.Int)
	for n.Cmp(zero) > 0 {
		n.DivMod(n, base, mod)
		digits = append(digits, alphabet[mod.Int64()])
	}

	// digits is little-endian; reverse it and prepend the zero padding.
	out := make([]byte, 0, leadingZeros+len(digits))
	out = append(out, strings.Repeat("0", leadingZeros)...)
	for i := len(digits) - 1; i >= 0; i-- {
		out = append(out, digits[i])
	}
	return string(out)
}

// Decode converts a base-62 string produced by Encode back into the original
// byte slice.
//
// The empty string decodes to an empty (non-nil) byte slice. Leading '0'
// characters are decoded back into leading zero bytes, matching Encode's
// convention. Decode returns ErrInvalidCharacter if any byte of s is outside
// the base-62 alphabet.
func Decode(s string) ([]byte, error) {
	if s == "" {
		return []byte{}, nil
	}

	// Leading '0' characters represent leading zero bytes.
	leadingZeros := 0
	for leadingZeros < len(s) && s[leadingZeros] == '0' {
		leadingZeros++
	}

	// Validate every byte before doing arithmetic so that a bad character
	// deep in the string is reported rather than silently truncating.
	for i := 0; i < len(s); i++ {
		if decodeTable[s[i]] == 0xFF {
			return nil, ErrInvalidCharacter
		}
	}

	n := new(big.Int)
	base := big.NewInt(62)
	digit := new(big.Int)
	for i := leadingZeros; i < len(s); i++ {
		n.Mul(n, base)
		digit.SetInt64(int64(decodeTable[s[i]]))
		n.Add(n, digit)
	}

	body := n.Bytes()
	out := make([]byte, leadingZeros+len(body))
	copy(out[leadingZeros:], body)
	return out, nil
}

// EncodeString is a convenience wrapper around Encode for callers that
// already hold their data as a string. It is equivalent to Encode([]byte(s)).
func EncodeString(s string) string {
	return Encode([]byte(s))
}

// DecodeString is a convenience wrapper around Decode that returns the
// decoded bytes as a string.
func DecodeString(s string) (string, error) {
	b, err := Decode(s)
	if err != nil {
		return "", err
	}
	return string(b), nil
}
