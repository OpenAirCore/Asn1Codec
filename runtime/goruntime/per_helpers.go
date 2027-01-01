package goruntime

import "fmt"

const perFragmentSize int64 = 16384

// nextFragmentLen returns the PER fragment length for the given remaining total.
// For values >= 16384, returns the largest multiple of 16384 ≤ remaining,
// capped at 4×16384. This matches the PER fragmentation rules (X.691).
func nextFragmentLen(remaining int64) int64 {
	if remaining < 16384 {
		return remaining
	}
	n := remaining / 16384
	if n > 4 {
		n = 4
	}
	return n * 16384
}

func encodeNonNegativeBinaryInteger(b *BitBuffer, value uint64, nBytes int) {
	for i := nBytes - 1; i >= 0; i-- {
		b.WriteBits((value>>(i*8))&0xFF, 8)
	}
}

func decodeNonNegativeBinaryInteger(b *BitBuffer, nBytes int) (uint64, error) {
	if nBytes < 1 || nBytes > 8 {
		return 0, fmt.Errorf("%w: invalid integer length %d", ErrConstraintViolation, nBytes)
	}
	var value uint64
	for i := 0; i < nBytes; i++ {
		v, err := b.ReadBits(8)
		if err != nil {
			return 0, err
		}
		value = (value << 8) | v
	}
	if value > uint64(1<<63-1) {
		return 0, fmt.Errorf("%w: non-negative integer exceeds int64", ErrConstraintViolation)
	}
	return value, nil
}

func encodeLengthDeterminant(b *BitBuffer, length int64) error {
	if length < 0 {
		return fmt.Errorf("%w: negative length %d", ErrConstraintViolation, length)
	}
	if length < 128 {
		b.WriteBit(0)
		b.WriteBits(uint64(length), 7)
		return nil
	}
	if length < perFragmentSize {
		b.WriteBits(0b10, 2)
		b.WriteBits(uint64(length), 14)
		return nil
	}
	if length > perFragmentSize*4 {
		return fmt.Errorf("%w: fragment length %d exceeds 4*16K", ErrConstraintViolation, length)
	}
	units := length / perFragmentSize
	if units < 1 || units > 4 || length != units*perFragmentSize {
		return fmt.Errorf("%w: invalid fragment length %d", ErrConstraintViolation, length)
	}
	b.WriteBits(0b11000, 5)
	b.WriteBits(uint64(units), 3)
	return nil
}

func decodeLengthDeterminant(b *BitBuffer) (int64, bool, error) {
	first, err := b.ReadBit()
	if err != nil {
		return 0, false, err
	}
	if first == 0 {
		v, err := b.ReadBits(7)
		if err != nil {
			return 0, false, err
		}
		return int64(v), false, nil
	}
	second, err := b.ReadBit()
	if err != nil {
		return 0, false, err
	}
	if second == 0 {
		v, err := b.ReadBits(14)
		if err != nil {
			return 0, false, err
		}
		return int64(v), false, nil
	}
	flag, err := b.ReadBits(3)
	if err != nil {
		return 0, false, err
	}
	if flag != 0 {
		return 0, false, fmt.Errorf("%w: invalid fragmented length header", ErrConstraintViolation)
	}
	unitsVal, err := b.ReadBits(3)
	if err != nil {
		return 0, false, err
	}
	units := int64(unitsVal)
	if units < 1 || units > 4 {
		return 0, false, fmt.Errorf("%w: invalid fragment unit count %d", ErrConstraintViolation, units)
	}
	return units * perFragmentSize, true, nil
}

func encodeSemiConstrainedWholeNumber(b *BitBuffer, value int64) error {
	if value < 0 {
		return fmt.Errorf("%w: negative value %d", ErrConstraintViolation, value)
	}
	nBytes := byteLenForValue(uint64(value))
	if err := encodeLengthDeterminant(b, int64(nBytes)); err != nil {
		return err
	}
	encodeNonNegativeBinaryInteger(b, uint64(value), nBytes)
	return nil
}

func decodeSemiConstrainedWholeNumber(b *BitBuffer) (int64, error) {
	nBytes, fragmented, err := decodeLengthDeterminant(b)
	if err != nil {
		return 0, err
	}
	if fragmented {
		return 0, fmt.Errorf("%w: fragmented semi-constrained whole number", ErrConstraintViolation)
	}
	v, err := decodeNonNegativeBinaryInteger(b, int(nBytes))
	if err != nil {
		return 0, err
	}
	return int64(v), nil
}
