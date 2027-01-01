package goruntime

// BitBuffer provides bit-level read/write operations for PER encoding.
// The codec must be explicitly specified — there is no default.
// For BER (byte-level) operations, codec can be nil.
type BitBuffer struct {
	data     []byte
	bitPos   int // current write/read position in bits
	codec    Codec
	seqStack []int // BER SEQUENCE start positions for length patching
	err      error // first error encountered (for backward compat)
	budget   *decodeBudget
}

// NewBitBuffer creates a new empty BitBuffer with the specified codec.
func NewBitBuffer(c Codec) *BitBuffer {
	if c != nil {
		Log.Debugf("NewBitBuffer codec=%s", c.Name())
	} else {
		Log.Debugf("NewBitBuffer codec=nil")
	}
	return &BitBuffer{codec: c}
}

// NewBitBufferFromBytes creates a BitBuffer from existing bytes with the specified codec.
func NewBitBufferFromBytes(data []byte, c Codec) *BitBuffer {
	if c != nil {
		Log.Debugf("NewBitBufferFromBytes codec=%s dataLen=%d", c.Name(), len(data))
	} else {
		Log.Debugf("NewBitBufferFromBytes codec=nil dataLen=%d", len(data))
	}
	return &BitBuffer{data: data, codec: c}
}

// Bytes returns the underlying byte slice.
func (b *BitBuffer) Bytes() []byte {
	return b.data
}

// Codec returns the active codec used by this buffer.
func (b *BitBuffer) Codec() Codec {
	return b.codec
}

// BitLen returns the number of bits written.
func (b *BitBuffer) BitLen() int {
	return b.bitPos
}

// ByteLen returns the number of bytes (rounded up) written.
func (b *BitBuffer) ByteLen() int {
	return (b.bitPos + 7) / 8
}

// Err returns the first error encountered during encoding/decoding.
// Provided for backward compatibility; prefer checking returned errors directly.
func (b *BitBuffer) Err() error {
	return b.err
}

func (b *BitBuffer) setError(err error) {
	if err != nil && b.err == nil {
		b.err = err
	}
}

func (b *BitBuffer) requireCodec() (Codec, error) {
	if b.codec == nil {
		b.setError(ErrMissingCodec)
		return nil, ErrMissingCodec
	}
	return b.codec, nil
}

// WriteBit writes a single bit (0 or 1).
func (b *BitBuffer) WriteBit(bit int) {
	byteIdx := b.bitPos / 8
	bitIdx := 7 - (b.bitPos % 8)

	for byteIdx >= len(b.data) {
		b.data = append(b.data, 0)
	}

	if bit != 0 {
		b.data[byteIdx] |= 1 << bitIdx
	}
	b.bitPos++
}

// ReadBit reads a single bit. Returns 0 or 1.
func (b *BitBuffer) ReadBit() (int, error) {
	byteIdx := b.bitPos / 8
	bitIdx := 7 - (b.bitPos % 8)

	if byteIdx >= len(b.data) {
		err := ErrBufferUnderflow
		b.setError(err)
		return 0, err
	}

	bit := (b.data[byteIdx] >> bitIdx) & 1
	b.bitPos++
	return int(bit), nil
}

// WriteBits writes n bits from value (MSB first of the lowest n bits).
func (b *BitBuffer) WriteBits(value uint64, n int) {
	if n <= 0 {
		return
	}
	if b.bitPos%8 == 0 && n%8 == 0 {
		byteIdx := b.bitPos / 8
		for byteIdx > len(b.data) {
			b.data = append(b.data, 0)
		}
		for shift := n - 8; shift >= 0; shift -= 8 {
			bt := byte(value >> shift)
			if byteIdx == len(b.data) {
				b.data = append(b.data, bt)
			} else {
				b.data[byteIdx] = bt
			}
			byteIdx++
		}
		b.bitPos += n
		return
	}
	for i := n - 1; i >= 0; i-- {
		bit := int((value >> i) & 1)
		b.WriteBit(bit)
	}
}

// ReadBits reads n bits as a uint64.
func (b *BitBuffer) ReadBits(n int) (uint64, error) {
	if n < 0 || n > 64 {
		b.setError(ErrConstraintViolation)
		return 0, ErrConstraintViolation
	}
	if n > b.RemainingBits() {
		b.setError(ErrBufferUnderflow)
		return 0, ErrBufferUnderflow
	}
	if n <= 0 {
		return 0, nil
	}
	if b.bitPos%8 == 0 && n%8 == 0 {
		byteIdx := b.bitPos / 8
		byteLen := n / 8
		if byteIdx+byteLen > len(b.data) {
			err := ErrBufferUnderflow
			b.setError(err)
			return 0, err
		}
		var value uint64
		for i := 0; i < byteLen; i++ {
			value = (value << 8) | uint64(b.data[byteIdx+i])
		}
		b.bitPos += n
		return value, nil
	}
	var value uint64
	for i := 0; i < n; i++ {
		bit, err := b.ReadBit()
		if err != nil {
			b.setError(err)
			return 0, err
		}
		value = (value << 1) | uint64(bit)
	}
	return value, nil
}

// AlignToByte advances to the next byte boundary without mutating data.
func (b *BitBuffer) AlignToByte() {
	remainder := b.bitPos % 8
	if remainder != 0 {
		b.bitPos += 8 - remainder
	}
}

// ── Delegating encode/decode methods ──

// EncodeBoolean writes a boolean using the active codec.
func (b *BitBuffer) EncodeBoolean(v bool) error {
	codec, err := b.requireCodec()
	if err != nil {
		return err
	}
	err = codec.EncodeBoolean(b, v)
	b.setError(err)
	return err
}

// DecodeBoolean reads a boolean using the active codec.
func (b *BitBuffer) DecodeBoolean() (bool, error) {
	codec, err := b.requireCodec()
	if err != nil {
		return false, err
	}
	v, err := codec.DecodeBoolean(b)
	b.setError(err)
	return v, err
}

// EncodeNull writes a NULL using the active codec.
func (b *BitBuffer) EncodeNull() error {
	codec, err := b.requireCodec()
	if err != nil {
		return err
	}
	err = codec.EncodeNull(b)
	b.setError(err)
	return err
}

// EncodeConstrainedInt encodes an integer constrained to [min, max].
func (b *BitBuffer) EncodeConstrainedInt(value int64, min, max int64) error {
	codec, err := b.requireCodec()
	if err != nil {
		return err
	}
	err = codec.EncodeConstrainedInt(b, value, min, max)
	b.setError(err)
	return err
}

// DecodeConstrainedInt decodes an integer constrained to [min, max].
func (b *BitBuffer) DecodeConstrainedInt(min, max int64) (int64, error) {
	codec, err := b.requireCodec()
	if err != nil {
		return 0, err
	}
	v, err := codec.DecodeConstrainedInt(b, min, max)
	b.setError(err)
	return v, err
}

// EncodeSemiConstrainedInt encodes an integer with only a lower bound.
func (b *BitBuffer) EncodeSemiConstrainedInt(value int64, lb int64) error {
	codec, err := b.requireCodec()
	if err != nil {
		return err
	}
	err = codec.EncodeSemiConstrainedInt(b, value, lb)
	b.setError(err)
	return err
}

// DecodeSemiConstrainedInt decodes a semi-constrained integer.
func (b *BitBuffer) DecodeSemiConstrainedInt(lb int64) (int64, error) {
	codec, err := b.requireCodec()
	if err != nil {
		return 0, err
	}
	v, err := codec.DecodeSemiConstrainedInt(b, lb)
	b.setError(err)
	return v, err
}

// EncodeUnconstrainedInt encodes an unconstrained ASN.1 INTEGER using a minimal
// two's complement byte representation and the active codec's OCTET STRING rules.
func (b *BitBuffer) EncodeUnconstrainedInt(value int64) error {
	err := b.EncodeOctetString(encodeTwosComplementInteger(value), 0, -1)
	b.setError(err)
	return err
}

// DecodeUnconstrainedInt decodes an unconstrained ASN.1 INTEGER.
func (b *BitBuffer) DecodeUnconstrainedInt() (int64, error) {
	data, err := b.DecodeOctetString(0, -1)
	if err != nil {
		b.setError(err)
		return 0, err
	}
	return decodeTwosComplementInteger(data)
}

// EncodeEnumerated encodes an ENUMERATED value as a constrained integer [0, n-1].
func (b *BitBuffer) EncodeEnumerated(index, count int64) error {
	codec, err := b.requireCodec()
	if err != nil {
		return err
	}
	err = codec.EncodeEnumerated(b, index, count)
	b.setError(err)
	return err
}

// DecodeEnumerated decodes an ENUMERATED value, returning the index.
func (b *BitBuffer) DecodeEnumerated(count int64) (int64, error) {
	codec, err := b.requireCodec()
	if err != nil {
		return 0, err
	}
	v, err := codec.DecodeEnumerated(b, count)
	b.setError(err)
	return v, err
}

// EncodeOctetString encodes an OCTET STRING with optional size constraints.
func (b *BitBuffer) EncodeOctetString(data []byte, minSize, maxSize int64) error {
	codec, err := b.requireCodec()
	if err != nil {
		return err
	}
	err = codec.EncodeOctetString(b, data, minSize, maxSize)
	b.setError(err)
	return err
}

// DecodeOctetString decodes an OCTET STRING.
func (b *BitBuffer) DecodeOctetString(minSize, maxSize int64) ([]byte, error) {
	codec, err := b.requireCodec()
	if err != nil {
		return nil, err
	}
	data, err := codec.DecodeOctetString(b, minSize, maxSize)
	b.setError(err)
	return data, err
}

// EncodeBitString encodes a BIT STRING (data bytes + bit count).
func (b *BitBuffer) EncodeBitString(data []byte, bitLength, minBits, maxBits int64) error {
	codec, err := b.requireCodec()
	if err != nil {
		return err
	}
	err = codec.EncodeBitString(b, data, bitLength, minBits, maxBits)
	b.setError(err)
	return err
}

// DecodeBitString decodes a BIT STRING. Returns (data bytes, bit length).
func (b *BitBuffer) DecodeBitString(minBits, maxBits int64) ([]byte, int64, error) {
	codec, err := b.requireCodec()
	if err != nil {
		return nil, 0, err
	}
	data, bitLen, err := codec.DecodeBitString(b, minBits, maxBits)
	b.setError(err)
	return data, bitLen, err
}

// EncodeExtensibleBitString encodes a BIT STRING with extensible size constraint.
func (b *BitBuffer) EncodeExtensibleBitString(data []byte, bitLength, minBits, maxBits int64) error {
	codec, err := b.requireCodec()
	if err != nil {
		return err
	}
	err = codec.EncodeExtensibleBitString(b, data, bitLength, minBits, maxBits)
	b.setError(err)
	return err
}

// DecodeExtensibleBitString decodes a BIT STRING with extensible size constraint.
func (b *BitBuffer) DecodeExtensibleBitString(minBits, maxBits int64) ([]byte, int64, error) {
	codec, err := b.requireCodec()
	if err != nil {
		return nil, 0, err
	}
	data, bitLen, err := codec.DecodeExtensibleBitString(b, minBits, maxBits)
	b.setError(err)
	return data, bitLen, err
}

// EncodeNormallySmallLength encodes a normally small non-negative whole number.
func (b *BitBuffer) EncodeNormallySmallLength(v int64) error {
	codec, err := b.requireCodec()
	if err != nil {
		return err
	}
	err = codec.EncodeNormallySmallLength(b, v)
	b.setError(err)
	return err
}

// DecodeNormallySmallLength decodes a normally small length.
func (b *BitBuffer) DecodeNormallySmallLength() (int64, error) {
	codec, err := b.requireCodec()
	if err != nil {
		return 0, err
	}
	v, err := codec.DecodeNormallySmallLength(b)
	b.setError(err)
	return v, err
}

// EncodeLengthDeterminant encodes a general PER length determinant.
func (b *BitBuffer) EncodeLengthDeterminant(length int64) error {
	err := encodeLengthDeterminant(b, length)
	b.setError(err)
	return err
}

// DecodeLengthDeterminant decodes a general PER length determinant.
// The boolean result reports whether the determinant is a continuation fragment.
func (b *BitBuffer) DecodeLengthDeterminant() (int64, bool, error) {
	n, frag, err := decodeLengthDeterminant(b)
	b.setError(err)
	return n, frag, err
}
