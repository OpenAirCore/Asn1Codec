package goruntime

// ── SEQUENCE encoding helpers ──
//
// SEQUENCE encoding (X.691 #18):
//  1. Extension bit (if extensible)
//  2. Optional member bitmap (root)
//  3. Root members in order
//  4. Extension group(s): count, presence bitmap, open-type encoded values

// ── SEQUENCE / SEQUENCE OF / SET OF ──

// encodeLengthUPER encodes the length of a SEQUENCE OF / SET OF using UPER.
func encodeLengthUPER(b *BitBuffer, length, min, max int) error {
	if min >= 0 && max >= 0 {
		return encodeConstrainedIntUPER(b, int64(length), int64(min), int64(max))
	}
	if min >= 0 {
		return encodeSemiConstrainedIntUPER(b, int64(length-min))
	}
	return encodeLengthDeterminant(b, int64(length))
}

// encodeLengthAPER encodes the length of a SEQUENCE OF / SET OF using APER.
func encodeLengthAPER(b *BitBuffer, length, min, max int) error {
	if min >= 0 && max >= 0 {
		return encodeConstrainedIntAPER(b, int64(length), int64(min), int64(max))
	}
	if min >= 0 {
		b.AlignToByte()
		return encodeSemiConstrainedIntAPER(b, int64(length-min))
	}
	return aperEncodeLength(b, int64(length))
}

// decodeLengthUPER decodes a SEQUENCE OF / SET OF length using UPER.
func decodeLengthUPER(b *BitBuffer, min, max int) (int, error) {
	if min >= 0 && max >= 0 {
		v, err := decodeConstrainedIntUPER(b, int64(min), int64(max))
		return int(v), err
	}
	if min >= 0 {
		v, err := decodeSemiConstrainedIntUPER(b)
		return int(v) + min, err
	}
	v, _, err := decodeLengthDeterminant(b)
	return int(v), err
}

// decodeLengthAPER decodes a SEQUENCE OF / SET OF length using APER.
func decodeLengthAPER(b *BitBuffer, min, max int) (int, error) {
	if min >= 0 && max >= 0 {
		v, err := decodeConstrainedIntAPER(b, int64(min), int64(max))
		return int(v), err
	}
	if min >= 0 {
		b.AlignToByte()
		v, err := decodeSemiConstrainedIntAPER(b)
		return int(v) + min, err
	}
	v, _, err := aperDecodeLength(b)
	return int(v), err
}
