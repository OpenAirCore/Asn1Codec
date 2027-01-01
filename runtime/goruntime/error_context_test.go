package goruntime

import (
	"errors"
	"strings"
	"testing"
)

func TestWrapCodecError(t *testing.T) {
	b := NewBitBufferFromBytes([]byte{0}, APER)
	if err := WrapCodecError(nil, b, "decode", "Message"); err != nil {
		t.Fatalf("successful operation wrapped: %v", err)
	}
	err := WrapCodecError(ErrConstraintViolation, b, "decode", "Message.Field", "IE ID", 90)
	err = WrapCodecError(err, b, "decode", "Envelope")
	if !errors.Is(err, ErrConstraintViolation) {
		t.Fatalf("lost cause: %v", err)
	}
	for _, part := range []string{"Message.Field", "IE ID=90", "codec=aper", "bit=0", "remainingBits=8", "Envelope"} {
		if !strings.Contains(err.Error(), part) {
			t.Errorf("missing %q in %v", part, err)
		}
	}
	if err := WrapCodecError(ErrMissingCodec, nil, "encode", "Message"); !errors.Is(err, ErrMissingCodec) {
		t.Fatalf("nil buffer: %v", err)
	}
}

func TestListErrorContext(t *testing.T) {
	for _, codec := range []Codec{APER, UPER} {
		// Exercise both constrained and fragmented-length list branches.
		for _, max := range []int64{3, -1} {
			b := NewBitBuffer(codec)
			err := EncodeList(b, []int{0, 1}, 0, max, false, func(_ *BitBuffer, v *int) error {
				if *v == 1 {
					return ErrUnsupported
				}
				return nil
			})
			if !errors.Is(err, ErrUnsupported) || !strings.Contains(err.Error(), "item[1]") {
				t.Fatalf("encode: %v", err)
			}
			i := 0
			_, err = DecodeList(NewBitBufferFromBytes(b.Bytes(), codec), 0, max, false, func(_ *BitBuffer, _ *int) error {
				i++
				if i == 2 {
					return ErrUnsupported
				}
				return nil
			})
			if !errors.Is(err, ErrUnsupported) || !strings.Contains(err.Error(), "item[1]") {
				t.Fatalf("decode: %v", err)
			}
		}
	}
}
