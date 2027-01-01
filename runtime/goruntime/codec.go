package goruntime

import "errors"

// Common sentinel errors.
var (
	ErrConstraintViolation = errors.New("constraint violation")
	ErrBufferUnderflow     = errors.New("buffer underflow")
	ErrMissingCodec        = errors.New("missing codec")
	ErrUnsupported         = errors.New("unsupported ASN.1 construct")
)

// CodecKind identifies the PER/BER codec variant.
type CodecKind int

const (
	CodecUPER CodecKind = iota
	CodecAPER
	CodecBER
)

func (k CodecKind) String() string {
	switch k {
	case CodecUPER:
		return "uper"
	case CodecAPER:
		return "aper"
	case CodecBER:
		return "ber"
	default:
		return "unknown"
	}
}

// Codec defines all PER encoding/decoding primitives.
// Each concrete codec (UPER, APER, etc.) implements this interface.
type Codec interface {
	Kind() CodecKind
	// Boolean
	EncodeBoolean(b *BitBuffer, v bool) error
	DecodeBoolean(b *BitBuffer) (bool, error)

	// NULL
	EncodeNull(b *BitBuffer) error

	// Constrained Integer
	EncodeConstrainedInt(b *BitBuffer, value, min, max int64) error
	DecodeConstrainedInt(b *BitBuffer, min, max int64) (int64, error)

	// Semi-constrained Integer (lower bound only)
	EncodeSemiConstrainedInt(b *BitBuffer, value, lb int64) error
	DecodeSemiConstrainedInt(b *BitBuffer, lb int64) (int64, error)

	// Enumerated
	EncodeEnumerated(b *BitBuffer, index, count int64) error
	DecodeEnumerated(b *BitBuffer, count int64) (int64, error)

	// OCTET STRING
	EncodeOctetString(b *BitBuffer, data []byte, minSize, maxSize int64) error
	DecodeOctetString(b *BitBuffer, minSize, maxSize int64) ([]byte, error)

	// BIT STRING
	EncodeBitString(b *BitBuffer, data []byte, bitLen, minBits, maxBits int64) error
	DecodeBitString(b *BitBuffer, minBits, maxBits int64) ([]byte, int64, error)

	// Extensible BIT STRING (SIZE constraint with extension marker)
	EncodeExtensibleBitString(b *BitBuffer, data []byte, bitLen, minBits, maxBits int64) error
	DecodeExtensibleBitString(b *BitBuffer, minBits, maxBits int64) ([]byte, int64, error)

	// Normally Small Length
	EncodeNormallySmallLength(b *BitBuffer, v int64) error
	DecodeNormallySmallLength(b *BitBuffer) (int64, error)

	// Name returns the codec identifier (e.g., "uper", "aper").
	Name() string
}
