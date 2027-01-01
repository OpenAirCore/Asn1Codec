package ngap

import (
	ngap "codeup.aliyun.com/radionxt/Asn1Codec/gen/go/ngap"
	"codeup.aliyun.com/radionxt/Asn1Codec/runtime/goruntime"
	"testing"
)

func BenchmarkNgapUEContextReleaseRoundTrip(b *testing.B) {
	goruntime.SetLogger(goruntime.DiscardLogger())
	input := []byte{0, 0x29, 0, 0x12, 0, 0, 2, 0, 0x72, 0, 5, 2, 0x90, 0x89, 0, 3, 0, 0xf, 0x40, 2, 0, 0}
	b.ReportAllocs()
	b.SetBytes(int64(len(input)))
	for i := 0; i < b.N; i++ {
		var v ngap.NGAP_PDU
		if e := v.Decode(goruntime.NewBitBufferFromBytes(input, goruntime.APER)); e != nil {
			b.Fatal(e)
		}
		if e := v.Encode(goruntime.NewBitBuffer(goruntime.APER)); e != nil {
			b.Fatal(e)
		}
	}
}
