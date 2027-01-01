package goruntime

import (
	"testing"
)

func TestBoolean(t *testing.T) {
	b := NewBitBuffer(UPER)
	if err := b.EncodeBoolean(true); err != nil {
		t.Fatal(err)
	}
	if err := b.EncodeBoolean(false); err != nil {
		t.Fatal(err)
	}
	if err := b.EncodeBoolean(true); err != nil {
		t.Fatal(err)
	}

	if b.BitLen() != 3 {
		t.Fatalf("expected 3 bits, got %d", b.BitLen())
	}

	// Decode
	b2 := NewBitBufferFromBytes(b.data, UPER)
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
	got, err = b2.DecodeBoolean()
	if err != nil {
		t.Fatal(err)
	}
	if !got {
		t.Error("expected true")
	}
}

func TestNull(t *testing.T) {
	b := NewBitBuffer(UPER)
	if err := b.EncodeNull(); err != nil {
		t.Fatal(err)
	}
	if b.BitLen() != 0 {
		t.Errorf("NULL should encode 0 bits, got %d", b.BitLen())
	}
}

func TestConstrainedInt(t *testing.T) {
	tests := []struct {
		value, min, max int64
		expectedBits    int
	}{
		{5, 1, 8, 3},     // range 7, needs 3 bits
		{0, 0, 1, 1},     // range 1, needs 1 bit
		{10, 0, 15, 4},   // range 15, needs 4 bits
		{0, 0, 0, 0},     // range 0, single value, 0 bits
		{22, 22, 32, 4},  // range 10, needs 4 bits
		{100, 0, 255, 8}, // range 255, needs 8 bits
	}

	for _, tc := range tests {
		b := NewBitBuffer(UPER)
		if err := b.EncodeConstrainedInt(tc.value, tc.min, tc.max); err != nil {
			t.Fatalf("encode value=%d [%d..%d] failed: %v", tc.value, tc.min, tc.max, err)
		}
		if tc.min != tc.max && b.BitLen() != tc.expectedBits {
			t.Errorf("value=%d [%d..%d]: expected %d bits, got %d",
				tc.value, tc.min, tc.max, tc.expectedBits, b.BitLen())
		}

		b2 := NewBitBufferFromBytes(b.data, UPER)
		decoded, err := b2.DecodeConstrainedInt(tc.min, tc.max)
		if err != nil {
			t.Fatalf("decode value=%d [%d..%d] failed: %v", tc.value, tc.min, tc.max, err)
		}
		if decoded != tc.value {
			t.Errorf("value=%d [%d..%d]: decoded %d", tc.value, tc.min, tc.max, decoded)
		}
	}
}

func TestConstrainedIntInvalidRange(t *testing.T) {
	b := NewBitBuffer(UPER)
	err := b.EncodeConstrainedInt(1, 5, 4)
	if err == nil {
		t.Fatal("expected invalid range error")
	}
}

func TestEnumerated(t *testing.T) {
	b := NewBitBuffer(UPER)
	if err := b.EncodeEnumerated(2, 5); err != nil {
		t.Fatal(err)
	}
	if err := b.EncodeEnumerated(0, 3); err != nil {
		t.Fatal(err)
	}

	b2 := NewBitBufferFromBytes(b.data, UPER)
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

func TestExtensibleEnumeratedRootValues(t *testing.T) {
	rootCount := int64(3) // active, suspended, unknown
	tests := []int64{0, 1, 2}
	for _, tc := range tests {
		b := NewBitBuffer(UPER)
		if err := b.EncodeBoolean(false); err != nil {
			t.Fatalf("encode root value %d failed: %v", tc, err)
		}
		if err := b.EncodeConstrainedInt(tc, 0, rootCount-1); err != nil {
			t.Fatalf("encode constrained int %d failed: %v", tc, err)
		}

		b2 := NewBitBufferFromBytes(b.Bytes(), UPER)
		ext, err := b2.DecodeBoolean()
		if err != nil {
			t.Fatalf("decode boolean root value %d failed: %v", tc, err)
		}
		if ext {
			t.Fatalf("root value %d: expected extension bit false", tc)
		}
		got, err := b2.DecodeConstrainedInt(0, rootCount-1)
		if err != nil {
			t.Fatalf("decode constrained int root value %d failed: %v", tc, err)
		}
		if got != tc {
			t.Errorf("root value %d: decoded %d", tc, got)
		}
	}
}

func TestExtensibleEnumeratedExtensionValues(t *testing.T) {
	rootCount := int64(3) // active, suspended, unknown
	tests := []struct {
		extIndex int64 // logical index - rootCount
	}{
		{0}, {1}, {10}, {127}, {255},
	}
	for _, tc := range tests {
		b := NewBitBuffer(UPER)
		if err := b.EncodeBoolean(true); err != nil {
			t.Fatalf("encode boolean ext value (root+%d) failed: %v", tc.extIndex, err)
		}
		if err := b.EncodeNormallySmallLength(tc.extIndex); err != nil {
			t.Fatalf("encode normally small (root+%d) failed: %v", tc.extIndex, err)
		}

		b2 := NewBitBufferFromBytes(b.Bytes(), UPER)
		ext, err := b2.DecodeBoolean()
		if err != nil {
			t.Fatalf("decode boolean ext value (root+%d) failed: %v", tc.extIndex, err)
		}
		if !ext {
			t.Fatalf("ext value (root+%d): expected extension bit true", tc.extIndex)
		}
		v, err := b2.DecodeNormallySmallLength()
		if err != nil {
			t.Fatalf("decode normally small (root+%d) failed: %v", tc.extIndex, err)
		}
		got := rootCount + v
		if got != rootCount+tc.extIndex {
			t.Errorf("ext value (root+%d): decoded %d", tc.extIndex, got)
		}
	}
}

func TestExtensibleEnumeratedRoundTrip(t *testing.T) {
	rootCount := int64(2)
	tests := []int64{0, 1, 2, 3, 10, 255}
	for _, tc := range tests {
		b := NewBitBuffer(UPER)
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

		b2 := NewBitBufferFromBytes(b.Bytes(), UPER)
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

func TestUPERSemiConstrainedSequenceOfLength(t *testing.T) {
	lowerBound := int64(1)
	tests := []int64{1, 2, 5, 10, 100}
	for _, n := range tests {
		b := NewBitBuffer(UPER)
		if err := b.EncodeSemiConstrainedInt(n-lowerBound, 0); err != nil {
			t.Fatalf("encode length %d failed: %v", n, err)
		}
		b2 := NewBitBufferFromBytes(b.Bytes(), UPER)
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

func TestOctetStringFixed(t *testing.T) {
	data := []byte{0xAB, 0xCD, 0xEF, 0x12}
	b := NewBitBuffer(UPER)
	if err := b.EncodeOctetString(data, 4, 4); err != nil {
		t.Fatal(err)
	}

	if b.BitLen() != 32 {
		t.Errorf("fixed length: expected 32 bits, got %d", b.BitLen())
	}

	b2 := NewBitBufferFromBytes(b.data, UPER)
	decoded, err := b2.DecodeOctetString(4, 4)
	if err != nil {
		t.Fatal(err)
	}
	if len(decoded) != 4 {
		t.Fatalf("expected 4 bytes, got %d", len(decoded))
	}
	for i, v := range data {
		if decoded[i] != v {
			t.Errorf("byte %d: expected 0x%02X, got 0x%02X", i, v, decoded[i])
		}
	}
}

func TestOctetStringConstrained(t *testing.T) {
	data := []byte{0x01, 0x02, 0x03}
	b := NewBitBuffer(UPER)
	if err := b.EncodeOctetString(data, 1, 10); err != nil {
		t.Fatal(err)
	}

	b2 := NewBitBufferFromBytes(b.data, UPER)
	decoded, err := b2.DecodeOctetString(1, 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(decoded) != 3 {
		t.Fatalf("expected 3 bytes, got %d", len(decoded))
	}
	for i, v := range data {
		if decoded[i] != v {
			t.Errorf("byte %d: expected 0x%02X, got 0x%02X", i, v, decoded[i])
		}
	}
}

func TestOctetStringUnconstrained(t *testing.T) {
	data := make([]byte, 100)
	for i := range data {
		data[i] = byte(i)
	}
	b := NewBitBuffer(UPER)
	if err := b.EncodeOctetString(data, 0, -1); err != nil {
		t.Fatal(err)
	}

	b2 := NewBitBufferFromBytes(b.data, UPER)
	decoded, err := b2.DecodeOctetString(0, -1)
	if err != nil {
		t.Fatal(err)
	}
	if len(decoded) != 100 {
		t.Fatalf("expected 100 bytes, got %d", len(decoded))
	}
	for i := range data {
		if decoded[i] != data[i] {
			t.Errorf("byte %d: expected 0x%02X, got 0x%02X", i, data[i], decoded[i])
		}
	}
}

func TestBitStringRoundTrip(t *testing.T) {
	// BIT STRING with 10 bits: 1010101010
	data := []byte{0xAA, 0x80} // binary: 10101010 10......
	bitLen := int64(10)

	b := NewBitBuffer(UPER)
	if err := b.EncodeBitString(data, bitLen, 0, 100); err != nil {
		t.Fatal(err)
	}

	b2 := NewBitBufferFromBytes(b.data, UPER)
	decoded, decodedBits, err := b2.DecodeBitString(0, 100)
	if err != nil {
		t.Fatal(err)
	}
	if decodedBits != bitLen {
		t.Errorf("expected %d bits, got %d", bitLen, decodedBits)
	}
	if decoded[0] != 0xAA || decoded[1] != 0x80 {
		t.Errorf("expected [0xAA, 0x80], got [0x%02X, 0x%02X]", decoded[0], decoded[1])
	}
}

func TestSemiConstrainedInt(t *testing.T) {
	b := NewBitBuffer(UPER)
	if err := b.EncodeSemiConstrainedInt(42, 0); err != nil {
		t.Fatalf("encode failed: %v", err)
	}
	if got := b.Bytes(); len(got) != 2 || got[0] != 0x01 || got[1] != 0x2A {
		t.Fatalf("expected 012a, got %x", got)
	}

	b2 := NewBitBufferFromBytes(b.data, UPER)
	decoded, err := b2.DecodeSemiConstrainedInt(0)
	if err != nil {
		t.Fatal(err)
	}
	if decoded != 42 {
		t.Errorf("expected 42, got %d", decoded)
	}
}

func TestSemiConstrainedIntLarge(t *testing.T) {
	b := NewBitBuffer(UPER)
	if err := b.EncodeSemiConstrainedInt(1000, 0); err != nil {
		t.Fatalf("encode failed: %v", err)
	}
	if got := b.Bytes(); len(got) != 3 || got[0] != 0x02 || got[1] != 0x03 || got[2] != 0xE8 {
		t.Fatalf("expected 0203e8, got %x", got)
	}

	b2 := NewBitBufferFromBytes(b.data, UPER)
	decoded, err := b2.DecodeSemiConstrainedInt(0)
	if err != nil {
		t.Fatal(err)
	}
	if decoded != 1000 {
		t.Errorf("expected 1000, got %d", decoded)
	}
}

func TestNormallySmallLengthLarge(t *testing.T) {
	b := NewBitBuffer(UPER)
	if err := b.EncodeNormallySmallLength(64); err != nil {
		t.Fatalf("encode failed: %v", err)
	}
	if got := b.Bytes(); len(got) != 3 || got[0] != 0x80 || got[1] != 0xA0 || got[2] != 0x00 {
		t.Fatalf("expected 80a000, got %x", got)
	}

	b2 := NewBitBufferFromBytes(b.data, UPER)
	got, err := b2.DecodeNormallySmallLength()
	if err != nil {
		t.Fatal(err)
	}
	if got != 64 {
		t.Fatalf("expected 64, got %d", got)
	}
}

func TestUnconstrainedIntRoundTrip(t *testing.T) {
	tests := []int64{0, 127, 128, -1, -128, -129, 1234568, -1234568}
	for _, tc := range tests {
		b := NewBitBuffer(UPER)
		if err := b.EncodeUnconstrainedInt(tc); err != nil {
			t.Fatalf("encode %d failed: %v", tc, err)
		}
		b2 := NewBitBufferFromBytes(b.Bytes(), UPER)
		got, err := b2.DecodeUnconstrainedInt()
		if err != nil {
			t.Fatalf("decode %d failed: %v", tc, err)
		}
		if got != tc {
			t.Fatalf("value %d decoded as %d", tc, got)
		}
	}
}

func TestOctetStringUnconstrainedLongLength(t *testing.T) {
	data := make([]byte, 128)
	for i := range data {
		data[i] = byte(i)
	}

	b := NewBitBuffer(UPER)
	if err := b.EncodeOctetString(data, 0, -1); err != nil {
		t.Fatalf("encode failed: %v", err)
	}
	if got := b.Bytes(); len(got) < 2 || got[0] != 0x80 || got[1] != 0x80 {
		t.Fatalf("expected prefix 8080, got %x", got[:min(len(got), 4)])
	}

	b2 := NewBitBufferFromBytes(b.data, UPER)
	decoded, err := b2.DecodeOctetString(0, -1)
	if err != nil {
		t.Fatalf("decode failed: %v", err)
	}
	if len(decoded) != len(data) {
		t.Fatalf("expected %d bytes, got %d", len(data), len(decoded))
	}
	for i := range data {
		if decoded[i] != data[i] {
			t.Fatalf("byte %d: expected 0x%02X, got 0x%02X", i, data[i], decoded[i])
		}
	}
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func TestSequenceRoundTrip(t *testing.T) {
	// Simulate SEQUENCE { id INTEGER(1..100), name OCTET STRING (SIZE(3)), active BOOLEAN }
	b := NewBitBuffer(UPER)
	if err := b.EncodeConstrainedInt(42, 1, 100); err != nil {
		t.Fatal(err)
	}
	if err := b.EncodeOctetString([]byte("ABC"), 3, 3); err != nil {
		t.Fatal(err)
	}
	if err := b.EncodeBoolean(true); err != nil {
		t.Fatal(err)
	}

	b2 := NewBitBufferFromBytes(b.data, UPER)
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
		t.Errorf("name: expected 'ABC', got '%s'", string(name))
	}
	if !active {
		t.Error("active: expected true")
	}
}

func TestChoiceRoundTrip(t *testing.T) {
	// Simulate CHOICE { intVal INTEGER(0..15), strVal OCTET STRING (SIZE(2)) }
	// Select intVal (index 0 of 2), value 10
	b := NewBitBuffer(UPER)
	if err := b.EncodeEnumerated(0, 2); err != nil {
		t.Fatal(err)
	}
	if err := b.EncodeConstrainedInt(10, 0, 15); err != nil {
		t.Fatal(err)
	}

	b2 := NewBitBufferFromBytes(b.data, UPER)
	index, err := b2.DecodeEnumerated(2)
	if err != nil {
		t.Fatal(err)
	}
	if index != 0 {
		t.Errorf("index: expected 0, got %d", index)
	}
	val, err := b2.DecodeConstrainedInt(0, 15)
	if err != nil {
		t.Fatal(err)
	}
	if val != 10 {
		t.Errorf("val: expected 10, got %d", val)
	}
}
