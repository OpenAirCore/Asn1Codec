package goruntime

import "fmt"

// ── OCTET STRING encoding ──
//
// OCTET STRING encodes a sequence of octets with optional size constraints.
// The encoding depends on whether the size is fixed, constrained, or unconstrained.

// ── UPER OCTET STRING ──

func encodeOctetStringUPER(b *BitBuffer, data []byte, minSize, maxSize int64) error {
	length := int64(len(data))
	if err := validateOctetStringLength(length, minSize, maxSize); err != nil {
		return err
	}

	if minSize == maxSize && minSize >= 0 {
		length = minSize // fixed size
	} else if maxSize > 0 && maxSize < 65536 {
		if err := encodeConstrainedIntUPER(b, length, minSize, maxSize); err != nil {
			return err
		}
	} else {
		remaining := length
		offset := int64(0)
		for {
			chunkLen := nextFragmentLen(remaining)
			if err := encodeLengthDeterminant(b, chunkLen); err != nil {
				return err
			}
			b.WriteBytes(data[offset : offset+chunkLen])
			offset += chunkLen
			remaining -= chunkLen
			if chunkLen < 16384 {
				break
			}
		}
		return nil
	}
	b.WriteBytes(data[:length])
	return nil
}

func decodeOctetStringUPER(b *BitBuffer, minSize, maxSize int64) ([]byte, error) {
	length := minSize

	if minSize == maxSize && minSize >= 0 {
		// fixed size
	} else if maxSize > 0 && maxSize < 65536 {
		var err error
		length, err = decodeConstrainedIntUPER(b, minSize, maxSize)
		if err != nil {
			return nil, err
		}
	} else {
		var data []byte
		for {
			chunkLen, fragmented, err := decodeLengthDeterminant(b)
			if err != nil {
				return nil, err
			}
			chunk, err := b.ReadBytes(chunkLen)
			if err != nil {
				return nil, err
			}
			data = append(data, chunk...)
			if !fragmented {
				return data, nil
			}
		}
	}

	return b.ReadBytes(length)
}

// ── APER OCTET STRING ──

func encodeOctetStringAPER(b *BitBuffer, data []byte, minSize, maxSize int64) error {
	length := int64(len(data))
	if err := validateOctetStringLength(length, minSize, maxSize); err != nil {
		return err
	}

	if minSize == maxSize && minSize >= 0 {
		if minSize > 2 {
			b.AlignToByte()
		}
		b.WriteBytes(data)
		return nil
	}

	if maxSize > 0 && maxSize < 65536 {
		if err := encodeConstrainedIntAPER(b, length, minSize, maxSize); err != nil {
			return err
		}
		b.AlignToByte()
		b.WriteBytes(data)
		return nil
	}

	remaining := length
	offset := int64(0)
	for {
		chunkLen := nextFragmentLen(remaining)
		if err := aperEncodeLength(b, chunkLen); err != nil {
			return err
		}
		b.WriteBytes(data[offset : offset+chunkLen])
		offset += chunkLen
		remaining -= chunkLen
		if chunkLen < 16384 {
			return nil
		}
	}
}

func decodeOctetStringAPER(b *BitBuffer, minSize, maxSize int64) ([]byte, error) {
	length := minSize
	align := true

	if minSize == maxSize && minSize >= 0 {
		align = minSize > 2
	} else if maxSize > 0 && maxSize < 65536 {
		var err error
		length, err = decodeConstrainedIntAPER(b, minSize, maxSize)
		if err != nil {
			return nil, err
		}
	} else {
		var data []byte
		for {
			chunkLen, fragmented, err := aperDecodeLength(b)
			if err != nil {
				return nil, err
			}
			chunk, err := b.ReadBytes(chunkLen)
			if err != nil {
				return nil, err
			}
			data = append(data, chunk...)
			if !fragmented {
				return data, nil
			}
		}
	}

	if align {
		b.AlignToByte()
	}
	return b.ReadBytes(length)
}

// ── Helpers ──

func validateOctetStringLength(length, minSize, maxSize int64) error {
	if minSize >= 0 && length < minSize {
		return fmt.Errorf("%w: octet string length %d below min %d", ErrConstraintViolation, length, minSize)
	}
	if maxSize >= 0 && length > maxSize {
		return fmt.Errorf("%w: octet string length %d above max %d", ErrConstraintViolation, length, maxSize)
	}
	return nil
}
