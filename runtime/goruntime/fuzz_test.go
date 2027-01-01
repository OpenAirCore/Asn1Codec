package goruntime

import "testing"

func FuzzPrimitiveDecode(f *testing.F) {
	for _, seed := range [][]byte{{}, {0}, {255}, {8, 255, 255, 255, 255, 255, 255, 255, 255}, {4, 0x88, 255, 255, 255, 255, 255, 255, 255, 255}, {6, 2, 42, 0x80}} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, data []byte) {
		if len(data) > 65536 {
			t.Skip()
		}
		for _, c := range []Codec{UPER, APER} {
			for _, decode := range []func(*BitBuffer){func(b *BitBuffer) { _, _ = b.DecodeOctetString(0, -1) }, func(b *BitBuffer) { _, _, _ = b.DecodeBitString(0, -1) }, func(b *BitBuffer) { _, _, _ = b.DecodeExtensibleBitString(2, 4) }, func(b *BitBuffer) { _, _ = b.DecodeSemiConstrainedInt(0) }} {
				b := NewBitBufferFromBytes(data, c)
				b.SetDecodeLimits(DecodeLimits{MaxAllocatedBytes: 1 << 20, MaxElements: 65536, MaxDepth: 32})
				decode(b)
			}
		}
		for _, decode := range []func(*BitBuffer){func(b *BitBuffer) { _ = b.DecodeBEROctetString() }, func(b *BitBuffer) { _ = b.DecodeBERObjectIdentifier() }, func(b *BitBuffer) { _ = b.DecodeBERInteger() }} {
			b := NewBitBufferFromBytes(data, nil)
			decode(b)
		}
	})
}
