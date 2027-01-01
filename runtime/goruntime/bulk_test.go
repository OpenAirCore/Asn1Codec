package goruntime

import (
	"bytes"
	"testing"
)

func TestBulkBytesAtEveryAlignment(t *testing.T) {
	for offset := 0; offset < 8; offset++ {
		data := []byte{0, 0xff, 0x81, 0x42}
		b := NewBitBuffer(UPER)
		b.WriteBits(0x7f, offset)
		b.WriteBytes(data)
		d := NewBitBufferFromBytes(b.Bytes(), UPER)
		_, _ = d.ReadBits(offset)
		out, e := d.ReadBytes(int64(len(data)))
		if e != nil || !bytes.Equal(out, data) {
			t.Fatalf("offset %d: %x %v", offset, out, e)
		}
		out[0] = 3
		if data[0] != 0 {
			t.Fatal("aliased caller input")
		}
	}
}

func TestBulkReadUnderflowAtomic(t *testing.T) {
	b := NewBitBufferFromBytes([]byte{1}, UPER)
	if _, e := b.ReadBytes(2); e != ErrBufferUnderflow {
		t.Fatal(e)
	}
	if b.BitLen() != 0 {
		t.Fatal("underflow advanced cursor")
	}
}
