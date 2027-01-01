package goruntime

import "testing"

func TestBitStringEqual(t *testing.T) {
	a := BitString{Data: []byte{0xa8}, BitLen: 6}
	if !a.Equal(BitString{Data: []byte{0xa8}, BitLen: 6}) {
		t.Fatal("expected equal bit strings")
	}
	if !a.Equal(BitString{Data: []byte{0xab}, BitLen: 6}) {
		t.Fatal("expected trailing unused bits to be ignored")
	}
	if a.Equal(BitString{Data: []byte{0xa8}, BitLen: 7}) {
		t.Fatal("expected different bit lengths to differ")
	}
	if a.Equal(BitString{Data: []byte{0x28}, BitLen: 6}) {
		t.Fatal("expected different bits to differ")
	}
}
