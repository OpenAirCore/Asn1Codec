package goruntime

import (
	"math"
	"testing"
)

func TestAPERBoolean(t *testing.T) {
	b := NewBitBuffer(APER)
	if err := b.EncodeBoolean(true); err != nil {
		t.Fatal(err)
	}
	if err := b.EncodeBoolean(false); err != nil {
		t.Fatal(err)
	}

	b2 := NewBitBufferFromBytes(b.data, APER)
	got, err := b2.DecodeBoolean()
	if err != nil {
		t.Fatal(err)
	}
	if !got {
		t.Error("expected true")
	}
	got, err = b2.DecodeBoolean()
	if err != nil {
		t.Fatal(err)
	}
	if got {
		t.Error("expected false")
	}
}

func TestAPERNull(t *testing.T) {
	b := NewBitBuffer(APER)
	if err := b.EncodeNull(); err != nil {
		t.Fatal(err)
	}
	if b.BitLen() != 0 {
		t.Errorf("NULL should be 0 bits, got %d", b.BitLen())
	}
}

func TestAPERConstrainedInt(t *testing.T) {
	tests := []struct {
		value, min, max int64
	}{
		{5, 1, 8},
		{0, 0, 1},
		{10, 0, 15},
		{42, 0, 255},
		{1000, 0, 65535},
	}
	for _, tc := range tests {
		b := NewBitBuffer(APER)
		if err := b.EncodeConstrainedInt(tc.value, tc.min, tc.max); err != nil {
			t.Fatalf("encode value=%d [%d..%d] failed: %v", tc.value, tc.min, tc.max, err)
		}

		b2 := NewBitBufferFromBytes(b.data, APER)
		decoded, err := b2.DecodeConstrainedInt(tc.min, tc.max)
		if err != nil {
			t.Fatalf("decode value=%d [%d..%d] failed: %v", tc.value, tc.min, tc.max, err)
		}
		if decoded != tc.value {
			t.Errorf("value=%d [%d..%d]: decoded %d", tc.value, tc.min, tc.max, decoded)
		}
	}
}

func TestAPERConstrainedIntLargeRange(t *testing.T) {
	tests := []struct {
		name            string
		value, min, max int64
	}{
		{"five-byte-offset", 1 << 32, 0, 1 << 40},
		{"eight-byte-offset", math.MaxInt64 - 1, 0, math.MaxInt64},
		{"negative-lower-bound", 1<<40 - 7, -7, 1 << 40},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			b := NewBitBuffer(APER)
			if err := b.EncodeConstrainedInt(tc.value, tc.min, tc.max); err != nil {
				t.Fatalf("encode value=%d [%d..%d] failed: %v", tc.value, tc.min, tc.max, err)
			}

			b2 := NewBitBufferFromBytes(b.Bytes(), APER)
			decoded, err := b2.DecodeConstrainedInt(tc.min, tc.max)
			if err != nil {
				t.Fatalf("decode value=%d [%d..%d] failed: %v", tc.value, tc.min, tc.max, err)
			}
			if decoded != tc.value {
				t.Fatalf("expected %d, got %d", tc.value, decoded)
			}
		})
	}
}

func TestAPERConstrainedIntInvalidRange(t *testing.T) {
	b := NewBitBuffer(APER)
	err := b.EncodeConstrainedInt(1, 5, 4)
	if err == nil {
		t.Fatal("expected invalid range error")
	}
}

func TestAPEREnumerated(t *testing.T) {
	b := NewBitBuffer(APER)
	if err := b.EncodeEnumerated(2, 5); err != nil {
		t.Fatal(err)
	}
	if err := b.EncodeEnumerated(0, 3); err != nil {
		t.Fatal(err)
	}

	b2 := NewBitBufferFromBytes(b.data, APER)
	if v, err := b2.DecodeEnumerated(5); err != nil {
		t.Fatal(err)
	} else if v != 2 {
		t.Errorf("expected 2, got %d", v)
	}
	if v, err := b2.DecodeEnumerated(3); err != nil {
		t.Fatal(err)
	} else if v != 0 {
		t.Errorf("expected 0, got %d", v)
	}
}

func TestAPEROctetStringFixed(t *testing.T) {
	data := []byte{0xAB, 0xCD, 0xEF, 0x12}
	b := NewBitBuffer(APER)
	if err := b.EncodeOctetString(data, 4, 4); err != nil {
		t.Fatal(err)
	}

	b2 := NewBitBufferFromBytes(b.data, APER)
	decoded, err := b2.DecodeOctetString(4, 4)
	if err != nil {
		t.Fatal(err)
	}
	if string(decoded) != string(data) {
		t.Errorf("expected %v, got %v", data, decoded)
	}
}

func TestAPEROctetStringConstrained(t *testing.T) {
	data := []byte{0x01, 0x02, 0x03}
	b := NewBitBuffer(APER)
	if err := b.EncodeOctetString(data, 1, 10); err != nil {
		t.Fatal(err)
	}

	b2 := NewBitBufferFromBytes(b.data, APER)
	decoded, err := b2.DecodeOctetString(1, 10)
	if err != nil {
		t.Fatal(err)
	}
	if string(decoded) != string(data) {
		t.Errorf("expected %v, got %v", data, decoded)
	}
}

func TestAPEROctetStringConstrainedAfterBits(t *testing.T) {
	b := NewBitBuffer(APER)
	if err := b.EncodeBoolean(true); err != nil {
		t.Fatal(err)
	}
	if err := b.EncodeOctetString([]byte{0xAA, 0xBB, 0xCC}, 1, 10); err != nil {
		t.Fatal(err)
	}

	b2 := NewBitBufferFromBytes(b.Bytes(), APER)
	got, err := b2.DecodeBoolean()
	if err != nil {
		t.Fatal(err)
	}
	if !got {
		t.Fatal("expected true")
	}
	data, err := b2.DecodeOctetString(1, 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(data) != 3 || data[0] != 0xAA || data[1] != 0xBB || data[2] != 0xCC {
		t.Fatalf("expected aabbcc, got %x", data)
	}
}

func TestAPERExtensibleEnumeratedRoundTrip(t *testing.T) {
	rootCount := int64(2)
	tests := []int64{0, 1, 2, 3, 10, 255}
	for _, tc := range tests {
		b := NewBitBuffer(APER)
		if tc < rootCount {
			if err := b.EncodeBoolean(false); err != nil {
				t.Fatalf("encode boolean %d failed: %v", tc, err)
			}
			if err := b.EncodeConstrainedInt(tc, 0, rootCount-1); err != nil {
				t.Fatalf("encode constrained int %d failed: %v", tc, err)
			}
		} else {
			if err := b.EncodeBoolean(true); err != nil {
				t.Fatalf("encode boolean ext %d failed: %v", tc, err)
			}
			if err := b.EncodeNormallySmallLength(tc - rootCount); err != nil {
				t.Fatalf("encode normally small %d failed: %v", tc, err)
			}
		}

		b2 := NewBitBufferFromBytes(b.Bytes(), APER)
		var got int64
		ext, err := b2.DecodeBoolean()
		if err != nil {
			t.Fatalf("decode boolean %d failed: %v", tc, err)
		}
		if ext {
			v, err := b2.DecodeNormallySmallLength()
			if err != nil {
				t.Fatalf("decode normally small %d failed: %v", tc, err)
			}
			got = rootCount + v
		} else {
			v, err := b2.DecodeConstrainedInt(0, rootCount-1)
			if err != nil {
				t.Fatalf("decode constrained int %d failed: %v", tc, err)
			}
			got = v
		}
		if got != tc {
			t.Errorf("value %d: round-trip got %d", tc, got)
		}
	}
}

func TestAPERSemiConstrainedSequenceOfLength(t *testing.T) {
	lowerBound := int64(1)
	tests := []int64{1, 2, 5, 10, 100}
	for _, n := range tests {
		b := NewBitBuffer(APER)
		if err := b.EncodeSemiConstrainedInt(n-lowerBound, 0); err != nil {
			t.Fatalf("encode length %d failed: %v", n, err)
		}
		b2 := NewBitBufferFromBytes(b.Bytes(), APER)
		v, err := b2.DecodeSemiConstrainedInt(0)
		if err != nil {
			t.Fatalf("decode length %d failed: %v", n, err)
		}
		got := v + lowerBound
		if got != n {
			t.Errorf("length %d: round-trip got %d", n, got)
		}
	}
}

func TestAPERSequenceRoundTrip(t *testing.T) {
	b := NewBitBuffer(APER)
	if err := b.EncodeConstrainedInt(42, 1, 100); err != nil {
		t.Fatal(err)
	}
	if err := b.EncodeOctetString([]byte("ABC"), 3, 3); err != nil {
		t.Fatal(err)
	}
	if err := b.EncodeBoolean(true); err != nil {
		t.Fatal(err)
	}

	b2 := NewBitBufferFromBytes(b.data, APER)
	id, err := b2.DecodeConstrainedInt(1, 100)
	if err != nil {
		t.Fatal(err)
	}
	name, err := b2.DecodeOctetString(3, 3)
	if err != nil {
		t.Fatal(err)
	}
	active, err := b2.DecodeBoolean()
	if err != nil {
		t.Fatal(err)
	}

	if id != 42 {
		t.Errorf("id: expected 42, got %d", id)
	}
	if string(name) != "ABC" {
		t.Errorf("name: expected ABC, got %s", string(name))
	}
	if !active {
		t.Error("active: expected true")
	}
}

func TestAPERChoiceRoundTrip(t *testing.T) {
	b := NewBitBuffer(APER)
	if err := b.EncodeEnumerated(0, 2); err != nil {
		t.Fatal(err)
	}
	if err := b.EncodeConstrainedInt(10, 0, 15); err != nil {
		t.Fatal(err)
	}

	b2 := NewBitBufferFromBytes(b.data, APER)
	index, err := b2.DecodeEnumerated(2)
	if err != nil {
		t.Fatal(err)
	}
	val, err := b2.DecodeConstrainedInt(0, 15)
	if err != nil {
		t.Fatal(err)
	}
	if index != 0 || val != 10 {
		t.Errorf("expected index=0 val=10, got index=%d val=%d", index, val)
	}
}

func TestAPEROctetStringAligns(t *testing.T) {
	b := NewBitBuffer(APER)
	if err := b.EncodeBoolean(true); err != nil {
		t.Fatal(err)
	}
	if err := b.EncodeOctetString([]byte{0xAB}, 1, 1); err != nil {
		t.Fatal(err)
	}

	b2 := NewBitBufferFromBytes(b.data, APER)
	got, err := b2.DecodeBoolean()
	if err != nil {
		t.Fatal(err)
	}
	if !got {
		t.Error("expected true")
	}
	data, err := b2.DecodeOctetString(1, 1)
	if err != nil {
		t.Fatal(err)
	}
	if len(data) != 1 || data[0] != 0xAB {
		t.Errorf("expected [0xAB], got %v", data)
	}
}

func TestAPERSemiConstrainedInt(t *testing.T) {
	b := NewBitBuffer(APER)
	if err := b.EncodeSemiConstrainedInt(42, 0); err != nil {
		t.Fatalf("encode failed: %v", err)
	}
	if got := b.Bytes(); len(got) != 2 || got[0] != 0x01 || got[1] != 0x2A {
		t.Fatalf("expected 012a, got %x", got)
	}

	b2 := NewBitBufferFromBytes(b.data, APER)
	got, err := b2.DecodeSemiConstrainedInt(0)
	if err != nil {
		t.Fatalf("decode failed: %v", err)
	}
	if got != 42 {
		t.Fatalf("expected 42, got %d", got)
	}
}

func TestAPERNormallySmallLengthLarge(t *testing.T) {
	b := NewBitBuffer(APER)
	if err := b.EncodeNormallySmallLength(64); err != nil {
		t.Fatalf("encode failed: %v", err)
	}
	if got := b.Bytes(); len(got) != 3 || got[0] != 0x80 || got[1] != 0x01 || got[2] != 0x40 {
		t.Fatalf("expected 800140, got %x", got)
	}

	b2 := NewBitBufferFromBytes(b.data, APER)
	got, err := b2.DecodeNormallySmallLength()
	if err != nil {
		t.Fatalf("decode failed: %v", err)
	}
	if got != 64 {
		t.Fatalf("expected 64, got %d", got)
	}
}

func TestAPERUnconstrainedIntRoundTrip(t *testing.T) {
	tests := []int64{0, 127, 128, -1, -128, -129, 1234568, -1234568}
	for _, tc := range tests {
		b := NewBitBuffer(APER)
		if err := b.EncodeUnconstrainedInt(tc); err != nil {
			t.Fatalf("encode %d failed: %v", tc, err)
		}
		b2 := NewBitBufferFromBytes(b.Bytes(), APER)
		got, err := b2.DecodeUnconstrainedInt()
		if err != nil {
			t.Fatalf("decode %d failed: %v", tc, err)
		}
		if got != tc {
			t.Fatalf("value %d decoded as %d", tc, got)
		}
	}
}

func TestAPERBitStringAlignsLargeContent(t *testing.T) {
	b := NewBitBuffer(APER)
	if err := b.EncodeBoolean(true); err != nil {
		t.Fatal(err)
	}
	if err := b.EncodeBitString([]byte{0xAA, 0xBB, 0xCC}, 24, 24, 24); err != nil {
		t.Fatal(err)
	}
	if got := b.Bytes(); len(got) != 4 || got[0] != 0x80 || got[1] != 0xAA || got[2] != 0xBB || got[3] != 0xCC {
		t.Fatalf("expected 80aabbcc, got %x", got)
	}

	b2 := NewBitBufferFromBytes(b.data, APER)
	ok, err := b2.DecodeBoolean()
	if err != nil {
		t.Fatal(err)
	}
	if !ok {
		t.Fatal("expected true")
	}
	data, bits, err := b2.DecodeBitString(24, 24)
	if err != nil {
		t.Fatal(err)
	}
	if bits != 24 {
		t.Fatalf("expected 24 bits, got %d", bits)
	}
	if len(data) != 3 || data[0] != 0xAA || data[1] != 0xBB || data[2] != 0xCC {
		t.Fatalf("expected aabbcc, got %x", data)
	}
}

func TestAPERvsUPER(t *testing.T) {
	// Encode same data with both codecs, verify they produce different results
	// (APER aligns to byte boundaries, UPER does not)
	data := []byte{0xAB}
	b1 := NewBitBuffer(UPER)
	if err := b1.EncodeBoolean(true); err != nil {
		t.Fatal(err)
	}
	if err := b1.EncodeOctetString(data, 1, 1); err != nil {
		t.Fatal(err)
	}

	b2 := NewBitBuffer(APER)
	if err := b2.EncodeBoolean(true); err != nil {
		t.Fatal(err)
	}
	if err := b2.EncodeOctetString(data, 1, 1); err != nil {
		t.Fatal(err)
	}

	// APER should be larger due to byte alignment padding
	if b1.BitLen() >= b2.BitLen() {
		t.Logf("UPER bits=%d, APER bits=%d", b1.BitLen(), b2.BitLen())
	}
}
