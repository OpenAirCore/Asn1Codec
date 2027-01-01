package ngap

import (
	ngap "codeup.aliyun.com/radionxt/Asn1Codec/gen/go/ngap"
	"codeup.aliyun.com/radionxt/Asn1Codec/runtime/goruntime"
	"testing"
)

func FuzzNgapDecode(f *testing.F) {
	f.Add([]byte{0, 0x29, 0, 0x12, 0, 0, 2, 0, 0x72, 0, 5, 2, 0x90, 0x89, 0, 3, 0, 0xf, 0x40, 2, 0, 0})
	f.Add([]byte{})
	f.Fuzz(func(t *testing.T, data []byte) {
		if len(data) > 65536 {
			t.Skip()
		}
		b := goruntime.NewBitBufferFromBytes(data, goruntime.APER)
		b.SetDecodeLimits(goruntime.DecodeLimits{MaxAllocatedBytes: 1 << 20, MaxElements: 4096, MaxDepth: 32})
		var v ngap.NGAP_PDU
		_ = v.Decode(b)
	})
}
