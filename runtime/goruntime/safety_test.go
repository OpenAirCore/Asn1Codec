package goruntime

import (
	"errors"
	"testing"
)

func TestRejectInvalidIntegers(t *testing.T) {
	for _, c := range []Codec{UPER, APER} {
		t.Run(c.Name(), func(t *testing.T) {
			if e := NewBitBuffer(c).EncodeConstrainedInt(2, 1, 1); !errors.Is(e, ErrConstraintViolation) {
				t.Fatalf("fixed integer: %v", e)
			}
			if _, e := NewBitBufferFromBytes([]byte{0xe0}, c).DecodeConstrainedInt(0, 5); !errors.Is(e, ErrConstraintViolation) {
				t.Fatalf("invalid offset: %v", e)
			}
			for _, data := range [][]byte{{0}, {9, 0, 0, 0, 0, 0, 0, 0, 0, 0}, {8, 255, 255, 255, 255, 255, 255, 255, 255}} {
				if _, e := NewBitBufferFromBytes(data, c).DecodeSemiConstrainedInt(0); !errors.Is(e, ErrConstraintViolation) {
					t.Fatalf("semi %x: %v", data, e)
				}
			}
		})
	}
}

func TestBERRejectMalformedInput(t *testing.T) {
	for _, data := range [][]byte{{}, {4, 3, 0xaa}, {4, 0x80}, {4, 0x88, 255, 255, 255, 255, 255, 255, 255, 255}} {
		b := NewBitBufferFromBytes(data, nil)
		_ = b.DecodeBEROctetString()
		if b.Err() == nil {
			t.Fatalf("accepted %x", data)
		}
	}
	b := NewBitBufferFromBytes([]byte{6, 2, 42, 0x80}, nil)
	_ = b.DecodeBERObjectIdentifier()
	if b.Err() == nil {
		t.Fatal("accepted truncated OID")
	}
}

func TestDecodeBudgets(t *testing.T) {
	b := NewBitBufferFromBytes([]byte{1, 2}, UPER)
	b.SetDecodeLimits(DecodeLimits{MaxAllocatedBytes: 1, MaxElements: 1, MaxDepth: 1})
	if e := b.CheckAllocation(2, 1); !errors.Is(e, ErrResourceLimit) {
		t.Fatalf("budget: %v", e)
	}
	if e := b.CheckAllocation(-1, 1); e == nil {
		t.Fatal("negative length")
	}
	if e := b.EnterDecode(); e != nil {
		t.Fatal(e)
	}
	if e := b.EnterDecode(); !errors.Is(e, ErrResourceLimit) {
		t.Fatalf("depth: %v", e)
	}
	b.LeaveDecode()
	child := b.NewChildBuffer([]byte{0})
	if e := child.CheckAllocation(1, 1); e != nil {
		t.Fatal(e)
	}
	if e := b.CheckAllocation(1, 1); !errors.Is(e, ErrResourceLimit) {
		t.Fatalf("shared budget: %v", e)
	}
}
