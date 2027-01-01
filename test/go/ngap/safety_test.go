package ngap

import (
	ngap "codeup.aliyun.com/radionxt/Asn1Codec/gen/go/ngap"
	"codeup.aliyun.com/radionxt/Asn1Codec/runtime/goruntime"
	"testing"
)

func TestNgapUnknownIEConsumesPayload(t *testing.T) {
	b := goruntime.NewBitBuffer(goruntime.APER)
	_ = b.EncodeConstrainedInt(65000, 0, 65535)
	_ = b.EncodeConstrainedInt(1, 0, 2)
	_ = b.EncodeOctetString([]byte{0xaa, 0xbb}, 0, -1)
	_ = b.EncodeConstrainedInt(ngap.ProtocolIEID_id_RRCEstablishmentCause, 0, 65535)
	_ = b.EncodeConstrainedInt(1, 0, 2)
	_ = b.EncodeOctetString([]byte{0}, 0, -1)
	d := goruntime.NewBitBufferFromBytes(b.Bytes(), goruntime.APER)
	var first, second ngap.InitialUEMessage_IEs
	if e := first.Decode(d); e != nil {
		t.Fatal(e)
	}
	if e := second.Decode(d); e != nil {
		t.Fatal(e)
	}
	if int64(second.Id) != ngap.ProtocolIEID_id_RRCEstablishmentCause {
		t.Fatalf("wrong next IE: %d", second.Id)
	}
	if d.BitLen() != len(b.Bytes())*8 {
		t.Fatalf("consumed %d/%d", d.BitLen(), len(b.Bytes())*8)
	}
}

func TestNgapTruncatedExtensionRejected(t *testing.T) {
	var v ngap.InitialUEMessage
	if e := v.Decode(goruntime.NewBitBufferFromBytes([]byte{0x80, 0, 0}, goruntime.APER)); e == nil {
		t.Fatal("accepted truncated extension")
	}
}
