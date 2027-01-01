package ngaputils

import (
	ngap "codeup.aliyun.com/radionxt/Asn1Codec/gen/go/ngap"
	"testing"
)

func TestContainingValueReturnsError(t *testing.T) {
	if _, e := GetContainingRaw(ngap.PDUSessionResourceSetupItemSUReq{}); e == nil {
		t.Fatal("non-pointer accepted")
	}
}

func TestContainingTypedAccessors(t *testing.T) {
	var v ngap.PDUSessionResourceSetupItemSUReq
	data := []byte{1, 2, 3}
	if e := v.SetPDUSessionResourceSetupRequestTransferRaw(data); e != nil {
		t.Fatal(e)
	}
	data[0] = 9
	if got := v.GetPDUSessionResourceSetupRequestTransferRaw(); len(got) != 3 || got[0] != 1 {
		t.Fatal(got)
	}
	if v.PDUSessionResourceSetupRequestTransfer != nil {
		t.Fatal("raw mode kept stale typed value")
	}
}
