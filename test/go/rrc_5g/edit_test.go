package rrc

import (
	rrc "codeup.aliyun.com/radionxt/Asn1Codec/gen/go/rrc_5g"
	"codeup.aliyun.com/radionxt/Asn1Codec/runtime/goruntime"
	"testing"
)

func TestRrcExtensionEditAndReuse(t *testing.T) {
	v := rrc.RadioBearerConfig{Srb4_ToRelease_r17Present: true}
	b := goruntime.NewBitBuffer(goruntime.UPER)
	if e := v.Encode(b); e != nil {
		t.Fatal(e)
	}
	var decoded rrc.RadioBearerConfig
	if e := decoded.Decode(goruntime.NewBitBufferFromBytes(b.Bytes(), goruntime.UPER)); e != nil {
		t.Fatal(e)
	}
	decoded.Srb4_ToRelease_r17Present = false
	out := goruntime.NewBitBuffer(goruntime.UPER)
	if e := decoded.Encode(out); e != nil {
		t.Fatal(e)
	}
	var edited rrc.RadioBearerConfig
	if e := edited.Decode(goruntime.NewBitBufferFromBytes(out.Bytes(), goruntime.UPER)); e != nil {
		t.Fatal(e)
	}
	if edited.Srb4_ToRelease_r17Present {
		t.Fatal("raw overrode typed edit")
	}
	clean := goruntime.NewBitBuffer(goruntime.UPER)
	empty := rrc.RadioBearerConfig{}
	if e := empty.Encode(clean); e != nil {
		t.Fatal(e)
	}
	if e := decoded.Decode(goruntime.NewBitBufferFromBytes(clean.Bytes(), goruntime.UPER)); e != nil {
		t.Fatal(e)
	}
	if decoded.Srb4_ToRelease_r17Present {
		t.Fatal("reused object retained extension")
	}
}
