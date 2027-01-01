package e1ap

import (
	"testing"

	e1ap "codeup.aliyun.com/radionxt/Asn1Codec/gen/go/e1ap"
)

func TestE1apValidateMandatoryAndMismatch(t *testing.T) {
	v := e1ap.BearerContextSetupRequest{}
	if e := v.Validate(); e == nil {
		t.Fatal("missing mandatory IEs accepted")
	}
	ie := e1ap.BearerContextSetupRequestIEs{Id: e1ap.ProtocolIE_ID(e1ap.ProtocolIEID_id_gNB_CU_CP_UE_E1AP_ID), Criticality: e1ap.CriticalityReject}
	if e := ie.Validate(); e == nil {
		t.Fatal("nil selected value accepted")
	}
	id := e1ap.GNB_CU_CP_UE_E1AP_ID(3)
	ie.Value.Present = e1ap.BearerContextSetupRequestIEsValuePresentGNB_CU_CP_UE_E1AP_ID
	ie.Value.GNB_CU_CP_UE_E1AP_ID = &id
	if e := ie.Validate(); e != nil {
		t.Fatal(e)
	}
	ie.Criticality = e1ap.CriticalityIgnore
	if e := ie.Validate(); e == nil {
		t.Fatal("wrong criticality accepted")
	}
	ie.Criticality = e1ap.CriticalityReject
	v.ProtocolIEs = []e1ap.BearerContextSetupRequestIEs{ie, ie}
	if e := v.Validate(); e == nil {
		t.Fatal("duplicate IDs accepted")
	}
}
