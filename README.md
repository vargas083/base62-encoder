# base62-encoder

Encodes and decodes arbitrary byte slices to and from a base-62 alphabet that is safe to put in a URL without percent-encoding.

```go
package main

import (
	"fmt"

	base62encoder "github.com/example/base62-encoder"
)

func main() {
	encoded := base62encoder.Encode([]byte("hello, world"))
	fmt.Println(encoded) // 5Sq7E7m9G4H3q0

	decoded, err := base62encoder.Decode(encoded)
	if err != nil {
		panic(err)
	}
	fmt.Println(string(decoded)) // hello, world

	// String helpers exist for the common case where the caller already
	// holds text rather than bytes.
	fmt.Println(base62encoder.EncodeString("hello, world"))
	s, err := base62encoder.DecodeString(encoded)
	if err != nil {
		panic(err)
	}
	fmt.Println(s) // hello, world
}
```

## Why this exists

Base64 is the usual choice for compact binary-to-text encoding, but its standard and URL-safe alphabets still contain `+`, `/`, `=` or `-`, `_`, all of which need care when the value ends up inside a URL path segment or a query string. Base62 avoids that entirely: the alphabet is `0-9`, `a-z`, `A-Z`, so the output is a plain alphanumeric token. The trade-off is that base62 is not a power of two, so encoding and decoding go through `math/big` rather than simple bit shifts. That makes it noticeably slower than base64 per byte, and the encoded form is about 6% longer. For short identifiers, tokens, and keys this is irrelevant; for bulk data you want base64.

## API

- `Encode(data []byte) string`
- `Decode(s string) ([]byte, error)`
- `EncodeString(s string) string`
- `DecodeString(s string) (string, error)`
- `ErrInvalidCharacter`

The alphabet is fixed at `0123456789abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ`.

## The awkward edge

Big-integer encoding is not a bijection over byte slices on its own: `[]byte{0x00}` and `[]byte{}` both map to the integer zero. This library resolves that by treating each leading zero byte as a literal `0` character in the output, and reversing that on decode. So `Encode([]byte{0x00, 0x00, 0x01})` is `001`, and `Decode("001")` gives back the three bytes. If you feed a base62 string that has leading zeros to some other base62 implementation, it will almost certainly not agree with this one. The empty slice encodes to the empty string, and the empty string decodes to a non-nil empty slice.

Decoding rejects any byte outside the alphabet with `ErrInvalidCharacter`; it does not skip whitespace or accept alternate alphabets.
