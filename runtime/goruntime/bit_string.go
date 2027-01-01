package goruntime

import (
	"encoding/json"
	"fmt"
)

// BitString represents an ASN.1 BIT STRING value.
// It preserves the exact bit length, which may not be a multiple of 8.
type BitString struct {
	Data   []byte
	BitLen int64
}

// Equal reports whether b and other contain the same bits and bit length.
func (b BitString) Equal(other BitString) bool {
	if b.BitLen != other.BitLen {
		return false
	}
	for i := int64(0); i < b.BitLen; i++ {
		if getBit(b.Data, i) != getBit(other.Data, i) {
			return false
		}
	}
	return true
}

// MarshalJSON renders a zero BitString as null and keeps the legacy
// {Data, BitLen} object shape otherwise. Combined with the
// `json:",omitzero"` tag generated on BitString struct fields (Go 1.24+),
// empty extension/raw-bit fields vanish from JSON output entirely; on
// older toolchains the tag option is ignored and the field degrades to
// null instead of an empty object.
func (b BitString) MarshalJSON() ([]byte, error) {
	if len(b.Data) == 0 && b.BitLen == 0 {
		return []byte("null"), nil
	}
	type bitStringJSON struct {
		Data   []byte `json:"Data,omitempty"`
		BitLen int64  `json:"BitLen"`
	}
	return json.Marshal(bitStringJSON{Data: b.Data, BitLen: b.BitLen})
}

// ── BIT STRING encoding ──
//
// BIT STRING encodes a sequence of bits with optional size constraints.
// Data is stored in byte-aligned form with the bit length tracked separately.

// ── UPER BIT STRING ──

func encodeBitStringUPER(b *BitBuffer, data []byte, bitLen, minBits, maxBits int64) error {
	if err := validateBitStringLength(bitLen, minBits, maxBits); err != nil {
		return err
	}

	if minBits == maxBits && minBits >= 0 {
		bitLen = minBits
	} else if maxBits > 0 && maxBits < 65536 {
		if err := encodeConstrainedIntUPER(b, bitLen, minBits, maxBits); err != nil {
			return err
		}
	} else {
		remaining := bitLen
		bitOffset := int64(0)
		for {
			chunkLen := nextFragmentLen(remaining)
			if err := encodeLengthDeterminant(b, chunkLen); err != nil {
				return err
			}
			chunkData := sliceBitString(data, bitOffset, chunkLen)
			encodeBitStringContents(b, chunkData, chunkLen)
			bitOffset += chunkLen
			remaining -= chunkLen
			if chunkLen < 16384 {
				return nil
			}
		}
	}

	encodeBitStringContents(b, data, bitLen)
	return nil
}

func decodeBitStringUPER(b *BitBuffer, minBits, maxBits int64) ([]byte, int64, error) {
	bitLen := minBits

	if minBits == maxBits && minBits >= 0 {
		// fixed size
	} else if maxBits > 0 && maxBits < 65536 {
		var err error
		bitLen, err = decodeConstrainedIntUPER(b, minBits, maxBits)
		if err != nil {
			return nil, 0, err
		}
	} else {
		var allBits int64
		var allData []byte
		for {
			chunkLen, fragmented, err := decodeLengthDeterminant(b)
			if err != nil {
				return nil, 0, err
			}
			chunk, err := decodeBitStringContents(b, chunkLen)
			if err != nil {
				return nil, 0, err
			}
			allData = appendBitString(allData, allBits, chunk, chunkLen)
			allBits += chunkLen
			if !fragmented {
				return allData, allBits, nil
			}
		}
	}

	chunk, err := decodeBitStringContents(b, bitLen)
	if err != nil {
		return nil, 0, err
	}
	return chunk, bitLen, nil
}

// ── APER BIT STRING ──

func encodeBitStringAPER(b *BitBuffer, data []byte, bitLen, minBits, maxBits int64) error {
	if err := validateBitStringLength(bitLen, minBits, maxBits); err != nil {
		return err
	}

	if minBits == maxBits && minBits >= 0 {
		bitLen = minBits
		if bitLen > 16 {
			b.AlignToByte()
		}
		encodeBitStringContents(b, data, bitLen)
		return nil
	}

	if maxBits > 0 && maxBits < 65536 {
		if err := encodeConstrainedIntAPER(b, bitLen, minBits, maxBits); err != nil {
			return err
		}
		b.AlignToByte()
		encodeBitStringContents(b, data, bitLen)
		return nil
	}

	remaining := bitLen
	bitOffset := int64(0)
	for {
		chunkLen := nextFragmentLen(remaining)
		if err := aperEncodeLength(b, chunkLen); err != nil {
			return err
		}
		if chunkLen > 16 {
			b.AlignToByte()
		}
		chunkData := sliceBitString(data, bitOffset, chunkLen)
		encodeBitStringContents(b, chunkData, chunkLen)
		bitOffset += chunkLen
		remaining -= chunkLen
		if chunkLen < 16384 {
			return nil
		}
	}
}

func encodeExtensibleBitStringAPER(b *BitBuffer, data []byte, bitLen, minBits, maxBits int64) error {
	isOutOfRange := bitLen < minBits || bitLen > maxBits
	if err := b.EncodeBoolean(isOutOfRange); err != nil {
		return err
	}
	if isOutOfRange {
		return encodeBitStringAPER(b, data, bitLen, 0, -1)
	}
	return encodeBitStringAPER(b, data, bitLen, minBits, maxBits)
}

func decodeExtensibleBitStringAPER(b *BitBuffer, minBits, maxBits int64) ([]byte, int64, error) {
	isOutOfRange, err := b.DecodeBoolean()
	if err != nil {
		return nil, 0, err
	}
	if isOutOfRange {
		return decodeBitStringAPER(b, 0, -1)
	}
	return decodeBitStringAPER(b, minBits, maxBits)
}

func encodeExtensibleBitStringUPER(b *BitBuffer, data []byte, bitLen, minBits, maxBits int64) error {
	isOutOfRange := bitLen < minBits || bitLen > maxBits
	if err := b.EncodeBoolean(isOutOfRange); err != nil {
		return err
	}
	if isOutOfRange {
		return encodeBitStringUPER(b, data, bitLen, 0, -1)
	}
	return encodeBitStringUPER(b, data, bitLen, minBits, maxBits)
}

func decodeExtensibleBitStringUPER(b *BitBuffer, minBits, maxBits int64) ([]byte, int64, error) {
	isOutOfRange, err := b.DecodeBoolean()
	if err != nil {
		return nil, 0, err
	}
	if isOutOfRange {
		return decodeBitStringUPER(b, 0, -1)
	}
	return decodeBitStringUPER(b, minBits, maxBits)
}

func decodeBitStringAPER(b *BitBuffer, minBits, maxBits int64) ([]byte, int64, error) {
	bitLen := minBits

	if minBits == maxBits && minBits >= 0 {
		if bitLen > 16 {
			b.AlignToByte()
		}
		chunk, err := decodeBitStringContents(b, bitLen)
		if err != nil {
			return nil, 0, err
		}
		return chunk, bitLen, nil
	}

	if maxBits > 0 && maxBits < 65536 {
		var err error
		bitLen, err = decodeConstrainedIntAPER(b, minBits, maxBits)
		if err != nil {
			return nil, 0, err
		}
		b.AlignToByte()
		chunk, err := decodeBitStringContents(b, bitLen)
		if err != nil {
			return nil, 0, err
		}
		return chunk, bitLen, nil
	}

	var allBits int64
	var allData []byte
	for {
		chunkLen, fragmented, err := aperDecodeLength(b)
		if err != nil {
			return nil, 0, err
		}
		if chunkLen > 16 {
			b.AlignToByte()
		}
		chunk, err := decodeBitStringContents(b, chunkLen)
		if err != nil {
			return nil, 0, err
		}
		allData = appendBitString(allData, allBits, chunk, chunkLen)
		allBits += chunkLen
		if !fragmented {
			return allData, allBits, nil
		}
	}
}

// ── Helpers ──

func validateBitStringLength(bitLen, minBits, maxBits int64) error {
	if bitLen < 0 {
		return fmt.Errorf("%w: negative bit length %d", ErrConstraintViolation, bitLen)
	}
	if minBits >= 0 && bitLen < minBits {
		return fmt.Errorf("%w: bit string length %d below min %d", ErrConstraintViolation, bitLen, minBits)
	}
	if maxBits >= 0 && bitLen > maxBits {
		return fmt.Errorf("%w: bit string length %d above max %d", ErrConstraintViolation, bitLen, maxBits)
	}
	return nil
}

func encodeBitStringContents(b *BitBuffer, data []byte, bitLen int64) {
	fullBytes := bitLen / 8
	n := fullBytes
	if n > int64(len(data)) {
		n = int64(len(data))
	}
	b.WriteBytes(data[:n])
	for i := n; i < fullBytes; i++ {
		b.WriteBits(0, 8)
	}
	remaining := bitLen % 8
	if remaining > 0 {
		bt := byte(0)
		if fullBytes < int64(len(data)) {
			bt = data[fullBytes]
		}
		b.WriteBits(uint64(bt>>(8-remaining)), int(remaining))
	}
}

func decodeBitStringContents(b *BitBuffer, bitLen int64) ([]byte, error) {
	if bitLen < 0 {
		return nil, ErrConstraintViolation
	}
	if bitLen > int64(b.RemainingBits()) {
		return nil, ErrBufferUnderflow
	}
	byteLen := (bitLen + 7) / 8
	if err := b.CheckAllocation(byteLen, 1); err != nil {
		return nil, err
	}
	data := make([]byte, byteLen)
	if b.bitPos%8 == 0 {
		copy(data, b.data[b.bitPos/8:b.bitPos/8+int(byteLen)])
		b.bitPos += int(bitLen)
		if bitLen%8 != 0 && len(data) > 0 {
			data[len(data)-1] &= 0xff << uint(8-bitLen%8)
		}
		return data, nil
	}
	for i := int64(0); i < byteLen; i++ {
		n := int64(8)
		if i == byteLen-1 && bitLen%8 != 0 {
			n = bitLen % 8
			v, err := b.ReadBits(int(n))
			if err != nil {
				return nil, err
			}
			data[i] = byte(v) << (8 - n)
		} else {
			v, err := b.ReadBits(8)
			if err != nil {
				return nil, err
			}
			data[i] = byte(v)
		}
	}
	return data, nil
}

func getBit(data []byte, bitIndex int64) int {
	byteIdx := bitIndex / 8
	bitOffset := 7 - (bitIndex % 8)
	if byteIdx >= int64(len(data)) {
		return 0
	}
	return int((data[byteIdx] >> bitOffset) & 1)
}

func setBit(data []byte, bitIndex int64, bit int) {
	byteIdx := bitIndex / 8
	bitOffset := 7 - (bitIndex % 8)
	if byteIdx >= int64(len(data)) {
		return
	}
	if bit != 0 {
		data[byteIdx] |= 1 << bitOffset
	}
}

func sliceBitString(data []byte, startBit, bitLen int64) []byte {
	if bitLen <= 0 {
		return nil
	}
	byteLen := (bitLen + 7) / 8
	out := make([]byte, byteLen)
	if startBit%8 == 0 {
		// Byte-aligned fast path
		start := startBit / 8
		if start >= int64(len(data)) {
			return out
		}
		src := data[start:]
		if int64(len(src)) > byteLen {
			src = src[:byteLen]
		}
		copy(out, src)
		// Zero unused trailing bits in the last byte
		if used := bitLen % 8; used > 0 {
			out[byteLen-1] &= 0xFF << (8 - used)
		}
	} else {
		for i := int64(0); i < bitLen; i++ {
			setBit(out, i, getBit(data, startBit+i))
		}
	}
	return out
}

func appendBitString(dst []byte, dstBits int64, src []byte, srcBits int64) []byte {
	if srcBits == 0 {
		return dst
	}
	totalBits := dstBits + srcBits
	needed := int((totalBits + 7) / 8)
	if needed > len(dst) {
		dst = append(dst, make([]byte, needed-len(dst))...)
	}

	dstByteOff := dstBits / 8
	dstBitOff := dstBits % 8

	if dstBitOff == 0 {
		srcBytes := srcBits / 8
		for i := int64(0); i < srcBytes; i++ {
			if i < int64(len(src)) {
				dst[dstByteOff+i] = src[i]
			}
		}
		remaining := srcBits % 8
		if remaining > 0 && srcBytes < int64(len(src)) {
			dst[dstByteOff+srcBytes] = src[srcBytes] & (0xFF << (8 - remaining))
		}
	} else {
		for i := int64(0); i < srcBits; i++ {
			setBit(dst, dstBits+i, getBit(src, i))
		}
	}
	return dst
}
