package goruntime

import (
	"bytes"
	"testing"
)

func TestBERTagEncodeDecode(t *testing.T) {
	b := NewBitBuffer(nil) // codec can be nil for BER byte-level ops

	// Universal class, primitive, tag 2 (INTEGER)
	b.EncodeBERTag(2, false)
	// Universal class, constructed, tag 16 (SEQUENCE)
	b.EncodeBERTag(16, true)
	// Context-specific, primitive, tag 0
	b.EncodeBERContextTag(0, false)

	data := b.Bytes()
	b2 := NewBitBufferFromBytes(data, nil)

	tag, constructed := b2.DecodeBERTag()
	if tag != 2 || constructed {
		t.Errorf("expected tag=2 primitive, got tag=%d constructed=%v", tag, constructed)
	}

	tag, constructed = b2.DecodeBERTag()
	if tag != 16 || !constructed {
		t.Errorf("expected tag=16 constructed, got tag=%d constructed=%v", tag, constructed)
	}

	tag, constructed = b2.DecodeBERTag()
	if tag != 0x80 || constructed {
		t.Errorf("expected context tag 0, got tag=0x%02X", tag)
	}
}

func TestBERLengthShort(t *testing.T) {
	tests := []int{0, 1, 42, 127}
	for _, length := range tests {
		b := NewBitBuffer(nil)
		b.EncodeBERLength(length)

		b2 := NewBitBufferFromBytes(b.Bytes(), nil)
		decoded := b2.DecodeBERLength()
		if decoded != length {
			t.Errorf("length=%d: decoded %d", length, decoded)
		}
	}
}

func TestBERLengthLong(t *testing.T) {
	tests := []int{128, 255, 1000, 65535, 100000}
	for _, length := range tests {
		b := NewBitBuffer(nil)
		b.EncodeBERLength(length)

		b2 := NewBitBufferFromBytes(b.Bytes(), nil)
		decoded := b2.DecodeBERLength()
		if decoded != length {
			t.Errorf("length=%d: decoded %d", length, decoded)
		}
	}
}

func TestBERBoolean(t *testing.T) {
	b := NewBitBuffer(nil)
	b.EncodeBERBoolean(true)
	b.EncodeBERBoolean(false)

	b2 := NewBitBufferFromBytes(b.Bytes(), nil)
	if !b2.DecodeBERBoolean() {
		t.Error("expected true")
	}
	if b2.DecodeBERBoolean() {
		t.Error("expected false")
	}
}

func TestBERInteger(t *testing.T) {
	tests := []int64{0, 1, -1, 127, 128, -128, 255, 1000, -1000, 65535}
	for _, v := range tests {
		b := NewBitBuffer(nil)
		b.EncodeBERInteger(v)

		b2 := NewBitBufferFromBytes(b.Bytes(), nil)
		decoded := b2.DecodeBERInteger()
		if decoded != v {
			t.Errorf("value=%d: decoded %d", v, decoded)
		}
	}
}

func TestBEROctetString(t *testing.T) {
	tests := [][]byte{
		{},
		{0x01},
		{0x01, 0x02, 0x03},
		bytes.Repeat([]byte{0xAB}, 200),
	}
	for _, data := range tests {
		b := NewBitBuffer(nil)
		b.EncodeBEROctetString(data)

		b2 := NewBitBufferFromBytes(b.Bytes(), nil)
		decoded := b2.DecodeBEROctetString()
		if !bytes.Equal(decoded, data) {
			t.Errorf("data len=%d: decoded len=%d", len(data), len(decoded))
		}
	}
}

func TestBERNull(t *testing.T) {
	b := NewBitBuffer(nil)
	b.EncodeBERNull()

	b2 := NewBitBufferFromBytes(b.Bytes(), nil)
	b2.DecodeBERNull()
}

func TestBEREnumerated(t *testing.T) {
	b := NewBitBuffer(nil)
	b.EncodeBEREnumerated(2)
	b.EncodeBEREnumerated(0)

	b2 := NewBitBufferFromBytes(b.Bytes(), nil)
	if v := b2.DecodeBEREnumerated(); v != 2 {
		t.Errorf("expected 2, got %d", v)
	}
	if v := b2.DecodeBEREnumerated(); v != 0 {
		t.Errorf("expected 0, got %d", v)
	}
}

func TestBERSequenceRoundTrip(t *testing.T) {
	b := NewBitBuffer(nil)
	// SEQUENCE { INTEGER 42, BOOLEAN true, OCTET STRING "ABC" }
	b.EncodeBERSequenceStart()
	b.EncodeBERInteger(42)
	b.EncodeBERBoolean(true)
	b.EncodeBEROctetString([]byte("ABC"))
	b.EncodeBEREnd()

	b2 := NewBitBufferFromBytes(b.Bytes(), nil)
	b2.DecodeBERSequenceStart()
	if v := b2.DecodeBERInteger(); v != 42 {
		t.Errorf("expected 42, got %d", v)
	}
	if !b2.DecodeBERBoolean() {
		t.Error("expected true")
	}
	if s := b2.DecodeBEROctetString(); string(s) != "ABC" {
		t.Errorf("expected ABC, got %s", string(s))
	}
	b2.DecodeBEREnd()
}

func TestBEROID(t *testing.T) {
	b := NewBitBuffer(nil)
	oid := []int{1, 2, 840, 113549}
	b.EncodeBERObjectIdentifier(oid)

	b2 := NewBitBufferFromBytes(b.Bytes(), nil)
	decoded := b2.DecodeBERObjectIdentifier()
	if len(decoded) != len(oid) {
		t.Fatalf("expected %d arcs, got %d", len(oid), len(decoded))
	}
	for i, v := range oid {
		if decoded[i] != v {
			t.Errorf("arc[%d]: expected %d, got %d", i, v, decoded[i])
		}
	}
}
