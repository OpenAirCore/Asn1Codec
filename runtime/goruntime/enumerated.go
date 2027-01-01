package goruntime


import "fmt"

// ── ENUMERATED encoding ──
//
// ENUMERATED encodes as a constrained integer in [0, count-1].
// Extensible ENUMERATED uses an extension bit + normally small length.

// ── UPER ENUMERATED ──

func encodeEnumeratedUPER(b *BitBuffer, index, count int64) error {
	if index < 0 || index >= count {
		return fmt.Errorf("%w: enum index %d out of range [0, %d)", ErrConstraintViolation, index, count)
	}
	return encodeConstrainedIntUPER(b, index, 0, count-1)
}

func decodeEnumeratedUPER(b *BitBuffer, count int64) (int64, error) {
	return decodeConstrainedIntUPER(b, 0, count-1)
}

