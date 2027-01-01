package goruntime

import (
	"fmt"
	"strings"
)

// ConstraintError reports an actual/expected discriminator or fixed value.
func ConstraintError(field string, actual, expected int64) error {
	return fmt.Errorf("%w: %s=%d, expected %d", ErrConstraintViolation, field, actual, expected)
}

// WrapCodecError adds schema and buffer-local position information without
// changing the underlying error identity. Child open types have local offsets.
// Details are key/value pairs and must not contain subscriber payloads.
func WrapCodecError(err error, b *BitBuffer, operation, path string, details ...any) error {
	if err == nil {
		return nil
	}
	var context strings.Builder
	fmt.Fprintf(&context, "%s %s", operation, path)
	if b != nil {
		codec := "unknown"
		if b.Codec() != nil {
			codec = b.Codec().Name()
		}
		fmt.Fprintf(&context, " (codec=%s, bit=%d", codec, b.BitLen())
		if operation == "decode" {
			fmt.Fprintf(&context, ", remainingBits=%d", b.RemainingBits())
		}
		context.WriteByte(')')
	}
	for i := 0; i+1 < len(details); i += 2 {
		fmt.Fprintf(&context, " %v=%v", details[i], details[i+1])
	}
	return fmt.Errorf("%s: %w", context.String(), err)
}
