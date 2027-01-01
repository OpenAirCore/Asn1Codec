package goruntime

// EncodeExtensionBitmapLength implements X.691 11.9.3.4, not 11.6.
func (b *BitBuffer) EncodeExtensionBitmapLength(n int64) error {
	if n < 1 {
		return ErrConstraintViolation
	}
	if n <= 64 {
		b.WriteBit(0)
		b.WriteBits(uint64(n-1), 6)
		return nil
	}
	b.WriteBit(1)
	if b.codec.Kind() == CodecAPER {
		b.AlignToByte()
	}
	return b.EncodeLengthDeterminant(n)
}

func (b *BitBuffer) DecodeExtensionBitmapLength() (int64, error) {
	flag, e := b.ReadBit()
	if e != nil {
		return 0, e
	}
	if flag == 0 {
		n, e := b.ReadBits(6)
		return int64(n) + 1, e
	}
	if b.codec.Kind() == CodecAPER {
		b.AlignToByte()
	}
	n, frag, e := b.DecodeLengthDeterminant()
	if e != nil {
		return 0, e
	}
	if frag || n < 65 {
		return 0, ErrConstraintViolation
	}
	return n, nil
}

// EncodeExtensibleInt is shared by named and inline INTEGER fields.
func (b *BitBuffer) EncodeExtensibleInt(v, min, max int64) error {
	ext := v < min || v > max
	if e := b.EncodeBoolean(ext); e != nil {
		return e
	}
	if ext {
		return b.EncodeUnconstrainedInt(v)
	}
	return b.EncodeConstrainedInt(v, min, max)
}

func (b *BitBuffer) DecodeExtensibleInt(min, max int64) (int64, error) {
	ext, e := b.DecodeBoolean()
	if e != nil {
		return 0, e
	}
	if ext {
		return b.DecodeUnconstrainedInt()
	}
	return b.DecodeConstrainedInt(min, max)
}

func (b *BitBuffer) EncodeExtensibleOctetString(data []byte, min, max int64) error {
	ext := int64(len(data)) < min || int64(len(data)) > max
	if e := b.EncodeBoolean(ext); e != nil {
		return e
	}
	if ext {
		return b.EncodeOctetString(data, 0, -1)
	}
	return b.EncodeOctetString(data, min, max)
}
func (b *BitBuffer) DecodeExtensibleOctetString(min, max int64) ([]byte, error) {
	ext, e := b.DecodeBoolean()
	if e != nil {
		return nil, e
	}
	if ext {
		return b.DecodeOctetString(0, -1)
	}
	return b.DecodeOctetString(min, max)
}
