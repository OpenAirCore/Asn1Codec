package goruntime

import (
	"testing"
)

func TestWriteReadBit(t *testing.T) {
	b := NewBitBuffer(UPER)
	b.WriteBit(1)
	b.WriteBit(0)
	b.WriteBit(1)
	b.WriteBit(1)

	if b.BitLen() != 4 {
		t.Fatalf("expected 4 bits, got %d", b.BitLen())
	}

	// Verify byte content: 1011 -> 0xB0 (in MSB-first encoding)
	if len(b.data) != 1 {
		t.Fatalf("expected 1 byte, got %d", len(b.data))
	}
	if b.data[0] != 0xB0 {
		t.Errorf("expected 0xB0, got 0x%02X", b.data[0])
	}
}

func TestReadBits(t *testing.T) {
	// 0xB0 = 10110000, reading 4 bits gives 1011 = 11
	b := NewBitBufferFromBytes([]byte{0xB0}, UPER)
	val, err := b.ReadBits(4)
	if err != nil {
		t.Fatal(err)
	}
	if val != 11 {
		t.Errorf("expected 11, got %d", val)
	}
}

func TestWriteReadBits(t *testing.T) {
	b := NewBitBuffer(UPER)
	b.WriteBits(0x0B, 4) // 1011
	if b.BitLen() != 4 {
		t.Fatalf("expected 4 bits, got %d", b.BitLen())
	}
	if b.data[0] != 0xB0 {
		t.Errorf("expected 0xB0, got 0x%02X", b.data[0])
	}

	// Read back
	b2 := NewBitBufferFromBytes(b.data, UPER)
	val, err := b2.ReadBits(4)
	if err != nil {
		t.Fatal(err)
	}
	if val != 0x0B {
		t.Errorf("expected 0x0B, got 0x%X", val)
	}
}

func TestWriteReadBitsByteAlignedFastPath(t *testing.T) {
	b := NewBitBuffer(UPER)
	b.WriteBits(0xABCDEF, 24)
	if b.BitLen() != 24 {
		t.Fatalf("expected 24 bits, got %d", b.BitLen())
	}
	if got := b.Bytes(); len(got) != 3 || got[0] != 0xAB || got[1] != 0xCD || got[2] != 0xEF {
		t.Fatalf("expected abcdef, got %x", got)
	}

	b2 := NewBitBufferFromBytes(b.Bytes(), UPER)
	got, err := b2.ReadBits(24)
	if err != nil {
		t.Fatal(err)
	}
	if got != 0xABCDEF {
		t.Fatalf("expected 0xABCDEF, got 0x%X", got)
	}
}

func TestWriteBitsByteAlignedAfterAlignPadsGap(t *testing.T) {
	b := NewBitBuffer(APER)
	b.WriteBit(1)
	b.AlignToByte()
	b.WriteBits(0xABCD, 16)

	if got := b.Bytes(); len(got) != 3 || got[0] != 0x80 || got[1] != 0xAB || got[2] != 0xCD {
		t.Fatalf("expected 80abcd, got %x", got)
	}
}

func TestReadBitsByteAlignedUnderflow(t *testing.T) {
	b := NewBitBufferFromBytes([]byte{0xAB}, UPER)
	_, err := b.ReadBits(16)
	if err != ErrBufferUnderflow {
		t.Fatalf("expected ErrBufferUnderflow, got %v", err)
	}
	if b.Err() != ErrBufferUnderflow {
		t.Fatalf("expected buffer ErrBufferUnderflow, got %v", b.Err())
	}
	if b.BitLen() != 0 {
		t.Fatalf("underflow should not advance bit position, got %d", b.BitLen())
	}
}

func TestWriteReadRoundTrip(t *testing.T) {
	b := NewBitBuffer(UPER)
	// Write known pattern: bits 1,0,1,1,0,1,0,0 = 0xB4
	for _, bit := range []int{1, 0, 1, 1, 0, 1, 0, 0} {
		b.WriteBit(bit)
	}

	b2 := NewBitBufferFromBytes(b.data, UPER)
	for _, expected := range []int{1, 0, 1, 1, 0, 1, 0, 0} {
		got, err := b2.ReadBit()
		if err != nil {
			t.Fatal(err)
		}
		if got != expected {
			t.Errorf("bit mismatch: expected %d, got %d", expected, got)
		}
	}
}

func TestAlignToByte(t *testing.T) {
	b := NewBitBuffer(UPER)
	b.WriteBit(1)
	b.WriteBit(1) // 2 bits written
	b.AlignToByte()

	if b.BitLen() != 8 {
		t.Errorf("expected 8 bits after align, got %d", b.BitLen())
	}
	// The 2 bits written (11) + 6 zero bits → 11000000 = 0xC0
	if b.data[0] != 0xC0 {
		t.Errorf("expected 0xC0, got 0x%02X", b.data[0])
	}
}

func TestAlignToByteDoesNotMutateDecodeBuffer(t *testing.T) {
	src := []byte{0xA0}
	b := NewBitBufferFromBytes(src, APER)
	got, err := b.ReadBit()
	if err != nil {
		t.Fatal(err)
	}
	if got != 1 {
		t.Fatalf("expected first bit 1, got %d", got)
	}
	b.AlignToByte()
	if len(b.data) != 1 || b.data[0] != 0xA0 {
		t.Fatalf("decode align mutated buffer: got %x", b.data)
	}
}

func TestReadBitUnderflowReturnsError(t *testing.T) {
	b := NewBitBufferFromBytes([]byte{}, UPER)
	_, err := b.ReadBit()
	if err != ErrBufferUnderflow {
		t.Fatalf("expected ErrBufferUnderflow, got %v", err)
	}
}

func TestMissingCodecReturnsError(t *testing.T) {
	tests := []struct {
		name string
		fn   func(*BitBuffer) error
	}{
		{"EncodeBoolean", func(b *BitBuffer) error { return b.EncodeBoolean(true) }},
		{"DecodeBoolean", func(b *BitBuffer) error { _, err := b.DecodeBoolean(); return err }},
		{"EncodeNull", func(b *BitBuffer) error { return b.EncodeNull() }},
		{"EncodeConstrainedInt", func(b *BitBuffer) error { return b.EncodeConstrainedInt(1, 0, 2) }},
		{"DecodeConstrainedInt", func(b *BitBuffer) error { _, err := b.DecodeConstrainedInt(0, 2); return err }},
		{"EncodeSemiConstrainedInt", func(b *BitBuffer) error { return b.EncodeSemiConstrainedInt(1, 0) }},
		{"DecodeSemiConstrainedInt", func(b *BitBuffer) error { _, err := b.DecodeSemiConstrainedInt(0); return err }},
		{"EncodeUnconstrainedInt", func(b *BitBuffer) error { return b.EncodeUnconstrainedInt(1) }},
		{"DecodeUnconstrainedInt", func(b *BitBuffer) error { _, err := b.DecodeUnconstrainedInt(); return err }},
		{"EncodeEnumerated", func(b *BitBuffer) error { return b.EncodeEnumerated(0, 1) }},
		{"DecodeEnumerated", func(b *BitBuffer) error { _, err := b.DecodeEnumerated(1); return err }},
		{"EncodeOctetString", func(b *BitBuffer) error { return b.EncodeOctetString([]byte{1}, 0, -1) }},
		{"DecodeOctetString", func(b *BitBuffer) error { _, err := b.DecodeOctetString(0, -1); return err }},
		{"EncodeBitString", func(b *BitBuffer) error { return b.EncodeBitString([]byte{0x80}, 1, 0, -1) }},
		{"DecodeBitString", func(b *BitBuffer) error { _, _, err := b.DecodeBitString(0, -1); return err }},
		{"EncodeExtensibleBitString", func(b *BitBuffer) error { return b.EncodeExtensibleBitString([]byte{0x80}, 1, 0, -1) }},
		{"DecodeExtensibleBitString", func(b *BitBuffer) error { _, _, err := b.DecodeExtensibleBitString(0, -1); return err }},
		{"EncodeNormallySmallLength", func(b *BitBuffer) error { return b.EncodeNormallySmallLength(1) }},
		{"DecodeNormallySmallLength", func(b *BitBuffer) error { _, err := b.DecodeNormallySmallLength(); return err }},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			b := NewBitBuffer(nil)
			if err := tc.fn(b); err != ErrMissingCodec {
				t.Fatalf("expected ErrMissingCodec, got %v", err)
			}
			if b.Err() != ErrMissingCodec {
				t.Fatalf("expected buffer ErrMissingCodec, got %v", b.Err())
			}
		})
	}
}

func TestMultiByte(t *testing.T) {
	b := NewBitBuffer(UPER)
	// Write 16 bits: 0xABCD
	for i := 15; i >= 0; i-- {
		bit := int((0xABCD >> i) & 1)
		b.WriteBit(bit)
	}

	if len(b.data) != 2 {
		t.Fatalf("expected 2 bytes, got %d", len(b.data))
	}
	if b.data[0] != 0xAB || b.data[1] != 0xCD {
		t.Errorf("expected [0xAB, 0xCD], got [0x%02X, 0x%02X]", b.data[0], b.data[1])
	}

	// Read back
	b2 := NewBitBufferFromBytes(b.data, UPER)
	val, err := b2.ReadBits(16)
	if err != nil {
		t.Fatal(err)
	}
	if val != 0xABCD {
		t.Errorf("expected 0xABCD, got 0x%X", val)
	}
}
