package goruntime

import "fmt"

// UPER is the global UPER (Unaligned PER) codec instance.
var UPER Codec = &uperCodec{}

type uperCodec struct{}

func (c *uperCodec) Kind() CodecKind { return CodecUPER }
func (c *uperCodec) Name() string   { return "uper" }

func (c *uperCodec) DecodeBoolean(b *BitBuffer) (bool, error) {
	v, err := decodeBooleanUPER(b)
	Log.Debugf("UPER DecodeBoolean result=%v err=%v bitPos=%d", v, err, b.bitPos)
	return v, err
}

func (c *uperCodec) EncodeBoolean(b *BitBuffer, v bool) error {
	Log.Debugf("UPER EncodeBoolean value=%v bitPos=%d", v, b.bitPos)
	return encodeBooleanUPER(b, v)
}

func (c *uperCodec) EncodeNull(b *BitBuffer) error {
	return encodeNullUPER(b)
}

func (c *uperCodec) EncodeConstrainedInt(b *BitBuffer, value, min, max int64) error {
	Log.Debugf("UPER EncodeConstrainedInt value=%d min=%d max=%d bitPos=%d", value, min, max, b.bitPos)
	err := encodeConstrainedIntUPER(b, value, min, max)
	if err != nil {
		Log.Errorf("UPER EncodeConstrainedInt failed err=%v", err)
	}
	return err
}

func (c *uperCodec) DecodeConstrainedInt(b *BitBuffer, min, max int64) (int64, error) {
	Log.Debugf("UPER DecodeConstrainedInt min=%d max=%d bitPos=%d", min, max, b.bitPos)
	v, err := decodeConstrainedIntUPER(b, min, max)
	if err != nil {
		Log.Errorf("UPER DecodeConstrainedInt failed err=%v", err)
		return 0, err
	}
	return v, nil
}

func (c *uperCodec) EncodeSemiConstrainedInt(b *BitBuffer, value, lb int64) error {
	Log.Debugf("UPER EncodeSemiConstrainedInt value=%d lb=%d bitPos=%d", value, lb, b.bitPos)
	return encodeSemiConstrainedIntUPER(b, value-lb)
}

func (c *uperCodec) DecodeSemiConstrainedInt(b *BitBuffer, lb int64) (int64, error) {
	Log.Debugf("UPER DecodeSemiConstrainedInt lb=%d bitPos=%d", lb, b.bitPos)
	val, err := decodeSemiConstrainedIntUPER(b)
	if err != nil {
		return 0, err
	}
	result := lb + val
	Log.Debugf("UPER DecodeSemiConstrainedInt result value=%d bitPos=%d", result, b.bitPos)
	return result, nil
}

func (c *uperCodec) EncodeEnumerated(b *BitBuffer, index, count int64) error {
	Log.Debugf("UPER EncodeEnumerated index=%d count=%d bitPos=%d", index, count, b.bitPos)
	err := encodeEnumeratedUPER(b, index, count)
	if err != nil {
		Log.Errorf("UPER EncodeEnumerated failed err=%v", err)
	}
	return err
}

func (c *uperCodec) DecodeEnumerated(b *BitBuffer, count int64) (int64, error) {
	Log.Debugf("UPER DecodeEnumerated count=%d bitPos=%d", count, b.bitPos)
	v, err := decodeEnumeratedUPER(b, count)
	Log.Debugf("UPER DecodeEnumerated result=%d err=%v bitPos=%d", v, err, b.bitPos)
	return v, err
}

func (c *uperCodec) EncodeNormallySmallLength(b *BitBuffer, v int64) error {
	Log.Debugf("UPER EncodeNormallySmallLength value=%d bitPos=%d", v, b.bitPos)
	if v < 0 {
		return fmt.Errorf("%w: negative length %d", ErrConstraintViolation, v)
	}
	if v < 64 {
		b.WriteBit(0)
		b.WriteBits(uint64(v), 6)
	} else {
		b.WriteBit(1)
		return encodeSemiConstrainedIntUPER(b, v)
	}
	return nil
}

func (c *uperCodec) DecodeNormallySmallLength(b *BitBuffer) (int64, error) {
	Log.Debugf("UPER DecodeNormallySmallLength bitPos=%d", b.bitPos)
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
		Log.Debugf("UPER DecodeNormallySmallLength result value=%d bitPos=%d", result, b.bitPos)
		return result, nil
	}
	result, err := decodeSemiConstrainedIntUPER(b)
	if err != nil {
		return 0, err
	}
	Log.Debugf("UPER DecodeNormallySmallLength result value=%d bitPos=%d", result, b.bitPos)
	return result, nil
}

func (c *uperCodec) EncodeOctetString(b *BitBuffer, data []byte, minSize, maxSize int64) error {
	length := int64(len(data))
	Log.Debugf("UPER EncodeOctetString length=%d minSize=%d maxSize=%d bitPos=%d", length, minSize, maxSize, b.bitPos)
	if err := validateOctetStringLength(length, minSize, maxSize); err != nil {
		Log.Errorf("UPER EncodeOctetString validation failed err=%v", err)
		return err
	}
	return encodeOctetStringUPER(b, data, minSize, maxSize)
}

func (c *uperCodec) DecodeOctetString(b *BitBuffer, minSize, maxSize int64) ([]byte, error) {
	Log.Debugf("UPER DecodeOctetString minSize=%d maxSize=%d bitPos=%d", minSize, maxSize, b.bitPos)
	return decodeOctetStringUPER(b, minSize, maxSize)
}

func (c *uperCodec) EncodeBitString(b *BitBuffer, data []byte, bitLen, minBits, maxBits int64) error {
	Log.Debugf("UPER EncodeBitString bitLen=%d minBits=%d maxBits=%d bitPos=%d", bitLen, minBits, maxBits, b.bitPos)
	if err := validateBitStringLength(bitLen, minBits, maxBits); err != nil {
		Log.Errorf("UPER EncodeBitString validation failed err=%v", err)
		return err
	}
	return encodeBitStringUPER(b, data, bitLen, minBits, maxBits)
}

func (c *uperCodec) DecodeBitString(b *BitBuffer, minBits, maxBits int64) ([]byte, int64, error) {
	Log.Debugf("UPER DecodeBitString minBits=%d maxBits=%d bitPos=%d", minBits, maxBits, b.bitPos)
	return decodeBitStringUPER(b, minBits, maxBits)
}

func (c *uperCodec) EncodeExtensibleBitString(b *BitBuffer, data []byte, bitLen, minBits, maxBits int64) error {
	return encodeExtensibleBitStringUPER(b, data, bitLen, minBits, maxBits)
}

func (c *uperCodec) DecodeExtensibleBitString(b *BitBuffer, minBits, maxBits int64) ([]byte, int64, error) {
	return decodeExtensibleBitStringUPER(b, minBits, maxBits)
}
