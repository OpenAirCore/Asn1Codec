package xnap

import (
	"testing"

	xnap "codeup.aliyun.com/radionxt/Asn1Codec/gen/go/xnap"
)

func TestXnapValidateMandatoryAndMismatch(t *testing.T) {
	v := xnap.XnSetupRequest{}
	if e := v.Validate(); e == nil {
		t.Fatal("missing mandatory IEs accepted")
	}
	ie := xnap.XnSetupRequest_IEs{Id: xnap.ProtocolIE_ID(xnap.ProtocolIEID_id_GlobalNG_RAN_node_ID), Criticality: xnap.CriticalityReject}
	if e := ie.Validate(); e == nil {
		t.Fatal("nil selected value accepted")
	}
	node := &xnap.GlobalNG_RANNode_ID{Present: xnap.GlobalNG_RANNode_IDPresentGNB, GNB: &xnap.GlobalgNB_ID{}}
	ie.Value.Present = xnap.XnSetupRequest_IEsValuePresentGlobalNG_RANNode_ID
	ie.Value.GlobalNG_RANNode_ID = node
	if e := ie.Validate(); e != nil {
		t.Fatal(e)
	}
	ie.Criticality = xnap.CriticalityIgnore
	if e := ie.Validate(); e == nil {
		t.Fatal("wrong criticality accepted")
	}
	ie.Criticality = xnap.CriticalityReject
	v.ProtocolIEs = []xnap.XnSetupRequest_IEs{ie, ie}
	if e := v.Validate(); e == nil {
		t.Fatal("duplicate IDs accepted")
	}
}
