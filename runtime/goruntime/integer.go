package goruntime

import (
	"fmt"
	"math/bits"
)

// ── INTEGER encoding ──
//
// ASN.1 INTEGER can be:
//   - Constrained: value in [lower, upper] range
//   - Semi-constrained: value >= lower bound
//   - Unconstrained: any integer value

// ── UPER INTEGER ──

// encodeConstrainedIntUPER encodes a constrained whole number per X.691 #10.5.
// range = max-min, bits = ceil(log2(range+1))
func encodeConstrainedIntUPER(b *BitBuffer, value, min, max int64) error {
	if min > max {
		return fmt.Errorf("%w: min %d > max %d", ErrConstraintViolation, min, max)
	}
	if value < min || value > max {
		return fmt.Errorf("%w: value %d not in [%d, %d]", ErrConstraintViolation, value, min, max)
	}
	if min == max {
		return nil // single value, zero bits
	}
	rnge := max - min
	bitWidth := bits.Len(uint(rnge))
	b.WriteBits(uint64(value-min), bitWidth)
	return nil
}

func decodeConstrainedIntUPER(b *BitBuffer, min, max int64) (int64, error) {
	if min > max {
		return 0, fmt.Errorf("%w: min %d > max %d", ErrConstraintViolation, min, max)
	}
	if min == max {
		return min, nil
	}
	rnge := max - min
	bitWidth := bits.Len(uint(rnge))
	val, err := b.ReadBits(bitWidth)
	if err != nil {
		return 0, err
	}
	if val > uint64(rnge) {
		return 0, fmt.Errorf("%w: decoded offset %d exceeds range", ErrConstraintViolation, val)
	}
	return min + int64(val), nil
}

// ── APER Constrained Whole Number (X.691 #10.5 / #12.2.2) ──

func encodeConstrainedIntAPER(b *BitBuffer, value, lb, ub int64) error {
	rnge := ub - lb
	offset := value - lb

	if value < lb || value > ub {
		return fmt.Errorf("%w: value %d not in range [%d, %d]", ErrConstraintViolation, value, lb, ub)
	}
	if rnge == 0 {
		return nil // single value, zero bits
	}

	switch {
	case rnge <= 254:
		// X.691 #10.5.7.1: bit-field case (range 2..255)
		bitWidth := bits.Len(uint(rnge))
		b.WriteBits(uint64(offset), bitWidth)
		return nil

	case rnge == 255:
		// X.691 #10.5.7.2: one-octet case (range == 256)
		b.AlignToByte()
		b.WriteBits(uint64(offset), 8)
		return nil

	case rnge <= 65535:
		// X.691 #10.5.7.3: two-octet case (range 257..65536)
		b.AlignToByte()
		b.WriteBits(uint64(offset), 16)
		return nil

	default:
		// X.691 #10.5.7.4: indefinite length case (range > 65536)
		rangeLen := byteLenForValue(uint64(rnge))
		valueLen := byteLenForValue(uint64(offset))
		if err := encodeConstrainedIntAPER(b, int64(valueLen), 1, int64(rangeLen)); err != nil {
			return err
		}
		b.AlignToByte()
		b.WriteBits(uint64(offset), valueLen*8)
		return nil
	}
}

func decodeConstrainedIntAPER(b *BitBuffer, lb, ub int64) (int64, error) {
	rnge := ub - lb

	if rnge < 0 {
		return 0, fmt.Errorf("%w: min %d > max %d", ErrConstraintViolation, lb, ub)
	}
	if rnge == 0 {
		return lb, nil
	}

	var (
		val uint64
		err error
	)

	switch {
	case rnge <= 254:
		bitWidth := bits.Len(uint(rnge))
		val, err = b.ReadBits(bitWidth)

	case rnge == 255:
		b.AlignToByte()
		val, err = b.ReadBits(8)

	case rnge <= 65535:
		b.AlignToByte()
		val, err = b.ReadBits(16)

	default:
		rangeLen := byteLenForValue(uint64(rnge))
		var valueLen int64
		valueLen, err = decodeConstrainedIntAPER(b, 1, int64(rangeLen))
		if err != nil {
			return 0, err
		}
		b.AlignToByte()
		if valueLen < 1 || valueLen > 8 {
			return 0, fmt.Errorf("%w: invalid value length %d", ErrConstraintViolation, valueLen)
		}
		val, err = b.ReadBits(int(valueLen) * 8)
	}
	if err != nil {
		return 0, err
	}

	if val > uint64(rnge) {
		return 0, fmt.Errorf("%w: decoded value %d out of range [0, %d]", ErrConstraintViolation, val, rnge)
	}
	return lb + int64(val), nil
}

// ── Semi-Constrained Integer ──

// encodeSemiConstrainedIntUPER encodes a semi-constrained whole number.
// Uses a length determinant followed by the value bytes.
func encodeSemiConstrainedIntUPER(b *BitBuffer, value int64) error {
	return encodeSemiConstrainedWholeNumber(b, value)
}

func decodeSemiConstrainedIntUPER(b *BitBuffer) (int64, error) {
	return decodeSemiConstrainedWholeNumber(b)
}

// encodeSemiConstrainedIntAPER encodes a semi-constrained whole number (byte-aligned).
func encodeSemiConstrainedIntAPER(b *BitBuffer, value int64) error {
	if value < 0 {
		return fmt.Errorf("%w: negative value %d", ErrConstraintViolation, value)
	}
	nBytes := byteLenForValue(uint64(value))
	if err := aperEncodeLength(b, int64(nBytes)); err != nil {
		return err
	}
	encodeNonNegativeBinaryInteger(b, uint64(value), nBytes)
	return nil
}

func decodeSemiConstrainedIntAPER(b *BitBuffer) (int64, error) {
	nBytes, fragmented, err := aperDecodeLength(b)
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

// ── Unconstrained Integer (two's complement) ──

// encodeUnconstrainedIntUPER encodes an unconstrained INTEGER using
// PER length determinant + two's complement bytes.
func encodeUnconstrainedIntUPER(b *BitBuffer, value int64) error {
	data := encodeTwosComplementInteger(value)
	if err := encodeLengthDeterminant(b, int64(len(data))); err != nil {
		return err
	}
	for _, bt := range data {
		b.WriteBits(uint64(bt), 8)
	}
	return nil
}

func decodeUnconstrainedIntUPER(b *BitBuffer) (int64, error) {
	length, fragmented, err := decodeLengthDeterminant(b)
	if err != nil {
		return 0, err
	}
	if fragmented {
		return 0, fmt.Errorf("%w: fragmented unconstrained integer", ErrConstraintViolation)
	}
	data := make([]byte, length)
	for i := int64(0); i < length; i++ {
		v, err := b.ReadBits(8)
		if err != nil {
			return 0, err
		}
		data[i] = byte(v)
	}
	return decodeTwosComplementInteger(data)
}

// encodeUnconstrainedIntAPER encodes an unconstrained INTEGER using
// APER length determinant + aligned two's complement bytes.
func encodeUnconstrainedIntAPER(b *BitBuffer, value int64) error {
	data := encodeTwosComplementInteger(value)
	remaining := int64(len(data))
	offset := int64(0)
	for {
		chunkLen := remaining
		if chunkLen >= 16384 {
			chunkLen = 16384
		}
		if err := aperEncodeLength(b, chunkLen); err != nil {
			return err
		}
		for i := int64(0); i < chunkLen; i++ {
			b.WriteBits(uint64(data[offset+i]), 8)
		}
		offset += chunkLen
		remaining -= chunkLen
		if chunkLen < 16384 {
			return nil
		}
	}
}

func decodeUnconstrainedIntAPER(b *BitBuffer) (int64, error) {
	var data []byte
	for {
		chunkLen, fragmented, err := aperDecodeLength(b)
		if err != nil {
			return 0, err
		}
		chunk := make([]byte, chunkLen)
		for i := int64(0); i < chunkLen; i++ {
			v, err := b.ReadBits(8)
			if err != nil {
				return 0, err
			}
			chunk[i] = byte(v)
		}
		data = append(data, chunk...)
		if !fragmented {
			return decodeTwosComplementInteger(data)
		}
	}
}

// ── Helpers ──

// encodeTwosComplementInteger returns the minimal two's complement representation.
func encodeTwosComplementInteger(value int64) []byte {
	buf := make([]byte, 8)
	u := uint64(value)
	for i := 7; i >= 0; i-- {
		buf[i] = byte(u)
		u >>= 8
	}
	start := 0
	if value >= 0 {
		for start < len(buf)-1 && buf[start] == 0x00 && buf[start+1]&0x80 == 0 {
			start++
		}
	} else {
		for start < len(buf)-1 && buf[start] == 0xFF && buf[start+1]&0x80 == 0x80 {
			start++
		}
	}
	return buf[start:]
}

func decodeTwosComplementInteger(data []byte) (int64, error) {
	if len(data) == 0 {
		return 0, fmt.Errorf("%w: unconstrained integer must contain at least one octet", ErrConstraintViolation)
	}
	if len(data) > 8 {
		return 0, fmt.Errorf("%w: unconstrained integer length %d exceeds int64", ErrConstraintViolation, len(data))
	}
	var u uint64
	for _, bt := range data {
		u = (u << 8) | uint64(bt)
	}
	if data[0]&0x80 != 0 {
		u |= ^uint64(0) << (uint(len(data)) * 8)
	}
	return int64(u), nil
}
