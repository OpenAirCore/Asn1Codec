package goruntime

import "fmt"

// APER is the global APER (Aligned PER) codec instance.
var APER Codec = &aperCodec{}

type aperCodec struct{}

func (c *aperCodec) Kind() CodecKind { return CodecAPER }
func (c *aperCodec) Name() string   { return "aper" }

func (c *aperCodec) EncodeBoolean(b *BitBuffer, v bool) error {
	return encodeBooleanAPER(b, v)
}

func (c *aperCodec) DecodeBoolean(b *BitBuffer) (bool, error) {
	return decodeBooleanAPER(b)
}

func (c *aperCodec) EncodeNull(b *BitBuffer) error {
	return encodeNullAPER(b)
}

// ── APER Constrained Whole Number (X.691 #10.5) ──

func (c *aperCodec) EncodeConstrainedInt(b *BitBuffer, value, min, max int64) error {
	Log.Debugf("APER EncodeConstrainedInt value=%d min=%d max=%d bitPos=%d", value, min, max, b.bitPos)
	err := encodeConstrainedIntAPER(b, value, min, max)
	if err != nil {
		Log.Errorf("APER EncodeConstrainedInt failed err=%v", err)
	}
	return err
}

func (c *aperCodec) DecodeConstrainedInt(b *BitBuffer, min, max int64) (int64, error) {
	Log.Debugf("APER DecodeConstrainedInt min=%d max=%d bitPos=%d", min, max, b.bitPos)
	return decodeConstrainedIntAPER(b, min, max)
}

// ── APER Semi-Constrained Whole Number ──

func (c *aperCodec) EncodeSemiConstrainedInt(b *BitBuffer, value, lb int64) error {
	Log.Debugf("APER EncodeSemiConstrainedInt value=%d lb=%d bitPos=%d", value, lb, b.bitPos)
	b.AlignToByte()
	return encodeSemiConstrainedIntAPER(b, value-lb)
}

func (c *aperCodec) DecodeSemiConstrainedInt(b *BitBuffer, lb int64) (int64, error) {
	Log.Debugf("APER DecodeSemiConstrainedInt lb=%d bitPos=%d", lb, b.bitPos)
	b.AlignToByte()
	val, err := decodeSemiConstrainedIntAPER(b)
	if err != nil {
		return 0, err
	}
	result := lb + val
	Log.Debugf("APER DecodeSemiConstrainedInt result value=%d bitPos=%d", result, b.bitPos)
	return result, nil
}

// ── APER Length Determinant (X.691 #11.9) ──

// aperEncodeLength encodes an APER length determinant (byte-aligned).
func aperEncodeLength(b *BitBuffer, length int64) error {
	if length < 0 {
		return fmt.Errorf("%w: negative length %d", ErrConstraintViolation, length)
	}
	b.AlignToByte()
	if length <= 127 {
		// #11.9.3.6: 1-byte form (high bit 0)
		b.WriteBits(uint64(length), 8)
		return nil
	}
	if length < 16384 {
		// #11.9.3.7: 2-byte form (high bits 10)
		b.WriteBits(0x8000|uint64(length), 16)
		return nil
	}
	// #11.9.3.8: fragment form (high bits 11)
	units := length / 16384
	if units < 1 || units > 4 || length != units*16384 {
		return fmt.Errorf("%w: invalid fragment length %d", ErrConstraintViolation, length)
	}
	b.WriteBits(0xC0|uint64(units), 8)
	return nil
}

// aperDecodeLength decodes an APER length determinant.
func aperDecodeLength(b *BitBuffer) (int64, bool, error) {
	b.AlignToByte()
	first, err := b.ReadBits(8)
	if err != nil {
		return 0, false, err
	}
	if first&0x80 == 0 {
		return int64(first & 0x7F), false, nil
	}
	if first&0x40 == 0 {
		second, err := b.ReadBits(8)
		if err != nil {
			return 0, false, err
		}
		value := ((first & 0x3F) << 8) | second
		return int64(value), false, nil
	}
	units := first & 0x3F
	if units < 1 || units > 4 {
		return 0, false, fmt.Errorf("%w: invalid fragment unit count %d", ErrConstraintViolation, units)
	}
	return int64(units) * perFragmentSize, true, nil
}

// ── Enumerated ──

func (c *aperCodec) EncodeEnumerated(b *BitBuffer, index, count int64) error {
	Log.Debugf("APER EncodeEnumerated index=%d count=%d bitPos=%d", index, count, b.bitPos)
	if index < 0 || index >= count {
		err := fmt.Errorf("%w: enum index %d out of range [0, %d)", ErrConstraintViolation, index, count)
		Log.Errorf("APER EncodeEnumerated failed err=%v", err)
		return err
	}
	return c.EncodeConstrainedInt(b, index, 0, count-1)
}

func (c *aperCodec) DecodeEnumerated(b *BitBuffer, count int64) (int64, error) {
	Log.Debugf("APER DecodeEnumerated count=%d bitPos=%d", count, b.bitPos)
	index, err := c.DecodeConstrainedInt(b, 0, count-1)
	if err != nil {
		return 0, err
	}
	Log.Debugf("APER DecodeEnumerated result index=%d bitPos=%d", index, b.bitPos)
	return index, nil
}

// ── Normally Small Length ──

func (c *aperCodec) EncodeNormallySmallLength(b *BitBuffer, v int64) error {
	Log.Debugf("APER EncodeNormallySmallLength value=%d bitPos=%d", v, b.bitPos)
	if v < 0 {
		return fmt.Errorf("%w: negative length %d", ErrConstraintViolation, v)
	}
	if v < 64 {
		b.WriteBit(0)
		b.WriteBits(uint64(v), 6)
	} else {
		b.WriteBit(1)
		b.AlignToByte()
		return encodeSemiConstrainedIntAPER(b, v)
	}
	return nil
}

func (c *aperCodec) DecodeNormallySmallLength(b *BitBuffer) (int64, error) {
	Log.Debugf("APER DecodeNormallySmallLength bitPos=%d", b.bitPos)
	flag, err := b.ReadBit()
	if err != nil {
		return 0, err
	}
	if flag == 0 {
		v, err := b.ReadBits(6)
		if err != nil {
			return 0, err
		}
		result := int64(v)
		Log.Debugf("APER DecodeNormallySmallLength result value=%d bitPos=%d", result, b.bitPos)
		return result, nil
	}
	b.AlignToByte()
	result, err := decodeSemiConstrainedIntAPER(b)
	if err != nil {
		return 0, err
	}
	Log.Debugf("APER DecodeNormallySmallLength result value=%d bitPos=%d", result, b.bitPos)
	return result, nil
}

// ── OCTET STRING ──

func (c *aperCodec) EncodeOctetString(b *BitBuffer, data []byte, minSize, maxSize int64) error {
	length := int64(len(data))
	Log.Debugf("APER EncodeOctetString length=%d minSize=%d maxSize=%d bitPos=%d", length, minSize, maxSize, b.bitPos)
	if err := validateOctetStringLength(length, minSize, maxSize); err != nil {
		Log.Errorf("APER EncodeOctetString validation failed err=%v", err)
		return err
	}
	return encodeOctetStringAPER(b, data, minSize, maxSize)
}

func (c *aperCodec) DecodeOctetString(b *BitBuffer, minSize, maxSize int64) ([]byte, error) {
	Log.Debugf("APER DecodeOctetString minSize=%d maxSize=%d bitPos=%d", minSize, maxSize, b.bitPos)
	return decodeOctetStringAPER(b, minSize, maxSize)
}

// ── BIT STRING ──

func (c *aperCodec) EncodeBitString(b *BitBuffer, data []byte, bitLen, minBits, maxBits int64) error {
	Log.Debugf("APER EncodeBitString bitLen=%d minBits=%d maxBits=%d bitPos=%d", bitLen, minBits, maxBits, b.bitPos)
	if err := validateBitStringLength(bitLen, minBits, maxBits); err != nil {
		Log.Errorf("APER EncodeBitString validation failed err=%v", err)
		return err
	}
	return encodeBitStringAPER(b, data, bitLen, minBits, maxBits)
}

func (c *aperCodec) DecodeBitString(b *BitBuffer, minBits, maxBits int64) ([]byte, int64, error) {
	Log.Debugf("APER DecodeBitString minBits=%d maxBits=%d bitPos=%d", minBits, maxBits, b.bitPos)
	return decodeBitStringAPER(b, minBits, maxBits)
}

func (c *aperCodec) EncodeExtensibleBitString(b *BitBuffer, data []byte, bitLen, minBits, maxBits int64) error {
	return encodeExtensibleBitStringAPER(b, data, bitLen, minBits, maxBits)
}

func (c *aperCodec) DecodeExtensibleBitString(b *BitBuffer, minBits, maxBits int64) ([]byte, int64, error) {
	return decodeExtensibleBitStringAPER(b, minBits, maxBits)
}
