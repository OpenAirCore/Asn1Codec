package ngap

import (
	ngap "codeup.aliyun.com/radionxt/Asn1Codec/gen/go/ngap"
	"testing"
)

func TestNgapValidateMandatoryAndMismatch(t *testing.T) {
	v := ngap.InitialUEMessage{}
	if e := v.Validate(); e == nil {
		t.Fatal("missing mandatory IEs accepted")
	}
	ie := ngap.InitialUEMessage_IEs{Id: ngap.ProtocolIE_ID(ngap.ProtocolIEID_id_RAN_UE_NGAP_ID), Criticality: ngap.CriticalityReject}
	if e := ie.Validate(); e == nil {
		t.Fatal("nil selected value accepted")
	}
	id := ngap.RAN_UE_NGAP_ID(3)
	ie.Value.Present = ngap.InitialUEMessage_IEsValuePresentRAN_UE_NGAP_ID
	ie.Value.RAN_UE_NGAP_ID = &id
	if e := ie.Validate(); e != nil {
		t.Fatal(e)
	}
	ie.Criticality = ngap.CriticalityIgnore
	if e := ie.Validate(); e == nil {
		t.Fatal("wrong criticality accepted")
	}
	ie.Criticality = ngap.CriticalityReject
	v.ProtocolIEs = []ngap.InitialUEMessage_IEs{ie, ie}
	if e := v.Validate(); e == nil {
		t.Fatal("duplicate IDs accepted")
	}
}
