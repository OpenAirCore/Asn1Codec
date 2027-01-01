package goruntime

import (
	"bytes"
	"testing"
)

func TestExtensionBitmapLengthBoundaries(t *testing.T) {
	for _, c := range []Codec{UPER, APER} {
		for _, n := range []int64{1, 63, 64, 65, 127, 128, 16383} {
			b := NewBitBuffer(c)
			if e := b.EncodeExtensionBitmapLength(n); e != nil {
				t.Fatal(e)
			}
			v, e := NewBitBufferFromBytes(b.Bytes(), c).DecodeExtensionBitmapLength()
			if e != nil || v != n {
				t.Fatalf("%s %d: %d %v", c.Name(), n, v, e)
			}
		}
	}
}

func TestListFragmentWireFormat(t *testing.T) {
	for _, c := range []Codec{UPER, APER} {
		for _, n := range []int{16384, 16385, 65536} {
			b := NewBitBuffer(c)
			e := EncodeList(b, make([]byte, n), 0, -1, false, func(b *BitBuffer, v *byte) error { b.WriteBits(uint64(*v), 8); return nil })
			if e != nil {
				t.Fatal(e)
			}
			header := byte(0xc1)
			if n == 65536 {
				header = 0xc4
			}
			want := append([]byte{header}, make([]byte, n-n%16384)...)
			want = append(want, byte(n%16384))
			want = append(want, make([]byte, n%16384)...)
			if !bytes.Equal(b.Bytes(), want) {
				t.Fatalf("%s length %d wire mismatch", c.Name(), n)
			}
		}
	}
}
