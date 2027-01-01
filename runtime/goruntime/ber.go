package goruntime

import "fmt"

// ── BER Tag ──

const (
	berTagUniversal       = 0x00
	berTagConstructed     = 0x20
	berTagContextSpecific = 0x80
)

// EncodeBERTag encodes an ASN.1 BER tag (universal class, tag number 0-30).
func (b *BitBuffer) EncodeBERTag(tag byte, constructed bool) {
	t := tag & 0x1F
	if constructed {
		t |= berTagConstructed
	}
	Log.Debugf("BER EncodeTag tag=%d constructed=%v encoded=%d", tag, constructed, t)
	b.appendByte(t)
}

// EncodeBERContextTag encodes a context-specific tag (class 0x80).
func (b *BitBuffer) EncodeBERContextTag(tag byte, constructed bool) {
	t := berTagContextSpecific | (tag & 0x1F)
	if constructed {
		t |= berTagConstructed
	}
	Log.Debugf("BER EncodeContextTag tag=%d constructed=%v encoded=%d", tag, constructed, t)
	b.appendByte(t)
}

// DecodeBERTag decodes a BER tag. Returns (tag number, constructed flag).
// For universal tags, tag number = raw tag & 0x1F.
// For context-specific, returns the raw tag byte.
func (b *BitBuffer) DecodeBERTag() (byte, bool) {
	t := b.readByte()
	constructed := (t & berTagConstructed) != 0
	tagNum := t & 0x1F
	// Return full tag for context-specific, just number for universal
	if (t & 0xC0) == berTagContextSpecific {
		Log.Debugf("BER DecodeContextTag tag=%d constructed=%v", t, constructed)
		return t, constructed
	}
	Log.Debugf("BER DecodeTag tag=%d constructed=%v", tagNum, constructed)
	return tagNum, constructed
}

// ── BER Length ──

// EncodeBERLength encodes a definite length.
// Short form: length < 128 encoded in 1 byte (high bit = 0).
// Long form: length >= 128 encoded as 0x80|n followed by n bytes (big-endian).
func (b *BitBuffer) EncodeBERLength(length int) {
	Log.Debugf("BER EncodeLength length=%d", length)
	if length < 128 {
		b.appendByte(byte(length))
	} else {
		n := byteLenForValue(uint64(length))
		b.appendByte(0x80 | byte(n))
		for i := n - 1; i >= 0; i-- {
			b.appendByte(byte(length >> (i * 8)))
		}
	}
}

// DecodeBERLength decodes a definite length.
func (b *BitBuffer) DecodeBERLength() int {
	first := b.readByte()
	if first < 128 {
		Log.Debugf("BER DecodeLength length=%d", first)
		return int(first)
	}
	n := int(first & 0x7F)
	if n == 0 || n > 8 {
		b.setError(fmt.Errorf("%w: unsupported BER length form", ErrConstraintViolation))
		return 0
	}
	var length int
	for i := 0; i < n; i++ {
		v := int(b.readByte())
		if length > (int(^uint(0)>>1)-v)/256 {
			b.setError(ErrConstraintViolation)
			return 0
		}
		length = (length << 8) | v
	}
	Log.Debugf("BER DecodeLength length=%d", length)
	return length
}

// ── BER BOOLEAN ──

// EncodeBERBoolean encodes a BER BOOLEAN (universal tag 1).
func (b *BitBuffer) EncodeBERBoolean(v bool) {
	Log.Debugf("BER EncodeBoolean value=%v", v)
	b.EncodeBERTag(1, false)
	b.EncodeBERLength(1)
	if v {
		b.appendByte(0xFF)
	} else {
		b.appendByte(0x00)
	}
}

// DecodeBERBoolean decodes a BER BOOLEAN.
func (b *BitBuffer) DecodeBERBoolean() bool {
	_, _ = b.DecodeBERTag()
	length := b.DecodeBERLength()
	v := b.readByte()
	_ = length
	result := v != 0
	Log.Debugf("BER DecodeBoolean result=%v", result)
	return result
}

// ── BER INTEGER ──

// EncodeBERInteger encodes a BER INTEGER (universal tag 2).
func (b *BitBuffer) EncodeBERInteger(v int64) {
	Log.Debugf("BER EncodeInteger value=%d", v)
	b.EncodeBERTag(2, false)
	data := encodeTwosComplement(v)
	b.EncodeBERLength(len(data))
	for _, bt := range data {
		b.appendByte(bt)
	}
}

// DecodeBERInteger decodes a BER INTEGER.
func (b *BitBuffer) DecodeBERInteger() int64 {
	_, _ = b.DecodeBERTag()
	length := b.DecodeBERLength()
	if b.checkReadBytes(int64(length)) != nil {
		return 0
	}
	data := make([]byte, length)
	for i := 0; i < length; i++ {
		data[i] = b.readByte()
	}
	result := decodeTwosComplement(data)
	Log.Debugf("BER DecodeInteger result=%d", result)
	return result
}

// ── BER NULL ──

// EncodeBERNull encodes a BER NULL (universal tag 5, length 0).
func (b *BitBuffer) EncodeBERNull() {
	Log.Debugf("BER EncodeNull")
	b.EncodeBERTag(5, false)
	b.EncodeBERLength(0)
}

// DecodeBERNull decodes a BER NULL.
func (b *BitBuffer) DecodeBERNull() {
	Log.Debugf("BER DecodeNull")
	_, _ = b.DecodeBERTag()
	b.DecodeBERLength()
}

// ── BER ENUMERATED ──

// EncodeBEREnumerated encodes a BER ENUMERATED (universal tag 10, INTEGER body).
func (b *BitBuffer) EncodeBEREnumerated(index int) {
	Log.Debugf("BER EncodeEnumerated index=%d", index)
	b.EncodeBERTag(10, false)
	data := encodeTwosComplement(int64(index))
	b.EncodeBERLength(len(data))
	for _, bt := range data {
		b.appendByte(bt)
	}
}

// DecodeBEREnumerated decodes a BER ENUMERATED.
func (b *BitBuffer) DecodeBEREnumerated() int {
	Log.Debugf("BER DecodeEnumerated")
	_, _ = b.DecodeBERTag()
	length := b.DecodeBERLength()
	if b.checkReadBytes(int64(length)) != nil {
		return 0
	}
	data := make([]byte, length)
	for i := 0; i < length; i++ {
		data[i] = b.readByte()
	}
	result := int(decodeTwosComplement(data))
	Log.Debugf("BER DecodeEnumerated result index=%d", result)
	return result
}

// ── BER OCTET STRING ──

// EncodeBEROctetString encodes a BER OCTET STRING (universal tag 4).
func (b *BitBuffer) EncodeBEROctetString(data []byte) {
	Log.Debugf("BER EncodeOctetString length=%d", len(data))
	b.EncodeBERTag(4, false)
	b.EncodeBERLength(len(data))
	for _, bt := range data {
		b.appendByte(bt)
	}
}

// DecodeBEROctetString decodes a BER OCTET STRING.
func (b *BitBuffer) DecodeBEROctetString() []byte {
	Log.Debugf("BER DecodeOctetString")
	_, _ = b.DecodeBERTag()
	length := b.DecodeBERLength()
	if b.checkReadBytes(int64(length)) != nil {
		return nil
	}
	data := make([]byte, length)
	for i := 0; i < length; i++ {
		data[i] = b.readByte()
	}
	Log.Debugf("BER DecodeOctetString result length=%d", len(data))
	return data
}

// ── BER SEQUENCE ──

// EncodeBERSequenceStart writes the SEQUENCE tag (universal tag 16, constructed).
// The caller must call EncodeBERSequenceEnd to finalize the length.
func (b *BitBuffer) EncodeBERSequenceStart() {
	Log.Debugf("BER EncodeSequenceStart")
	b.EncodeBERTag(16, true)
	// Placeholder for length - filled in by EncodeBEREnd
	b.seqStack = append(b.seqStack, len(b.data))
	b.appendByte(0) // placeholder
}

// DecodeBERSequenceStart reads the SEQUENCE tag and length.
func (b *BitBuffer) DecodeBERSequenceStart() {
	Log.Debugf("BER DecodeSequenceStart")
	_, _ = b.DecodeBERTag()
	b.DecodeBERLength()
}

// EncodeBEREnd finalizes a constructed type by filling in the length.
func (b *BitBuffer) EncodeBEREnd() {
	if len(b.seqStack) == 0 {
		return
	}
	startPos := b.seqStack[len(b.seqStack)-1]
	b.seqStack = b.seqStack[:len(b.seqStack)-1]

	contentLen := len(b.data) - startPos - 1 // minus placeholder
	Log.Debugf("BER EncodeEnd contentLen=%d", contentLen)

	// Encode the length at the placeholder position
	// We need to insert/replace the placeholder with proper length encoding
	lengthBytes := b.encodeLengthBytes(contentLen)
	b.patchAt(startPos, lengthBytes)
}

// DecodeBEREnd is a no-op for decoding (the length was already consumed).
func (b *BitBuffer) DecodeBEREnd() {
	Log.Debugf("BER DecodeEnd")
}

// ── BER OBJECT IDENTIFIER ──

// EncodeBERObjectIdentifier encodes a BER OID (universal tag 6).
func (b *BitBuffer) EncodeBERObjectIdentifier(arcs []int) {
	Log.Debugf("BER EncodeObjectIdentifier arcs=%v", arcs)
	b.EncodeBERTag(6, false)
	// Encode OID content
	content := b.encodeOIDContent(arcs)
	b.EncodeBERLength(len(content))
	for _, bt := range content {
		b.appendByte(bt)
	}
}

// DecodeBERObjectIdentifier decodes a BER OID.
func (b *BitBuffer) DecodeBERObjectIdentifier() []int {
	Log.Debugf("BER DecodeObjectIdentifier")
	_, _ = b.DecodeBERTag()
	length := b.DecodeBERLength()
	if b.checkReadBytes(int64(length)) != nil {
		return nil
	}
	data := make([]byte, length)
	for i := 0; i < length; i++ {
		data[i] = b.readByte()
	}
	result := b.decodeOIDContent(data)
	Log.Debugf("BER DecodeObjectIdentifier result arcs=%v", result)
	return result
}

// ── Additional BitBuffer byte-level operations ──

// seqStack tracks SEQUENCE start positions for length patching.
type seqStackEntry struct {
	start int
}

func (b *BitBuffer) appendByte(v byte) {
	b.data = append(b.data, v)
	b.bitPos = len(b.data) * 8
}

func (b *BitBuffer) readByte() byte {
	idx := b.bitPos / 8
	if idx >= len(b.data) {
		b.setError(ErrBufferUnderflow)
		return 0
	}
	b.bitPos += 8
	return b.data[idx]
}

func (b *BitBuffer) encodeLengthBytes(length int) []byte {
	var result []byte
	if length < 128 {
		result = append(result, byte(length))
	} else {
		n := byteLenForValue(uint64(length))
		result = append(result, 0x80|byte(n))
		for i := n - 1; i >= 0; i-- {
			result = append(result, byte(length>>(i*8)))
		}
	}
	return result
}

func (b *BitBuffer) patchAt(pos int, replacement []byte) {
	// Replace placeholder byte(s) at pos with the actual length bytes
	oldLen := len(b.data) - pos - 1 // the content after the placeholder
	content := make([]byte, oldLen)
	copy(content, b.data[pos+1:])

	b.data = b.data[:pos]
	b.data = append(b.data, replacement...)
	b.data = append(b.data, content...)
	b.bitPos = len(b.data) * 8
}

func (b *BitBuffer) encodeOIDContent(arcs []int) []byte {
	if len(arcs) < 2 {
		return nil
	}
	var result []byte
	// First two arcs encoded as 40*arc[0] + arc[1]
	result = append(result, byte(40*arcs[0]+arcs[1]))
	// Remaining arcs encoded as base-128 with high bit continuation
	for _, arc := range arcs[2:] {
		result = append(result, encodeBase128(arc)...)
	}
	return result
}

func (b *BitBuffer) decodeOIDContent(data []byte) []int {
	if len(data) == 0 {
		return nil
	}
	var arcs []int
	arcs = append(arcs, int(data[0])/40)
	arcs = append(arcs, int(data[0])%40)

	pos := 1
	for pos < len(data) {
		var arc int
		for {
			if pos >= len(data) {
				b.setError(ErrBufferUnderflow)
				return nil
			}
			if arc > int(^uint(0)>>1)>>7 {
				b.setError(ErrConstraintViolation)
				return nil
			}
			arc = (arc << 7) | int(data[pos]&0x7F)
			if data[pos]&0x80 == 0 {
				pos++
				break
			}
			pos++
		}
		arcs = append(arcs, arc)
	}
	return arcs
}

// ── Helpers ──

func encodeTwosComplement(v int64) []byte {
	return encodeTwosComplementInteger(v)
}

func decodeTwosComplement(data []byte) int64 {
	v, _ := decodeTwosComplementInteger(data)
	return v
}

func encodeBase128(v int) []byte {
	var result []byte
	if v == 0 {
		return []byte{0}
	}
	for v > 0 {
		result = append([]byte{byte(v & 0x7F)}, result...)
		v >>= 7
	}
	// Set high bit on all but the last byte
	for i := 0; i < len(result)-1; i++ {
		result[i] |= 0x80
	}
	return result
}
