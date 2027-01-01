package f1ap

import (
	"testing"

	f1ap "codeup.aliyun.com/radionxt/Asn1Codec/gen/go/f1ap"
)

func TestF1apValidateMandatoryAndMismatch(t *testing.T) {
	v := f1ap.F1SetupRequest{}
	if e := v.Validate(); e == nil {
		t.Fatal("missing mandatory IEs accepted")
	}
	ie := f1ap.F1SetupRequestIEs{Id: f1ap.ProtocolIE_ID(f1ap.ProtocolIEID_id_TransactionID), Criticality: f1ap.CriticalityReject}
	if e := ie.Validate(); e == nil {
		t.Fatal("nil selected value accepted")
	}
	id := f1ap.TransactionID(3)
	ie.Value.Present = f1ap.F1SetupRequestIEsValuePresentTransactionID
	ie.Value.TransactionID = &id
	if e := ie.Validate(); e != nil {
		t.Fatal(e)
	}
	ie.Criticality = f1ap.CriticalityIgnore
	if e := ie.Validate(); e == nil {
		t.Fatal("wrong criticality accepted")
	}
	ie.Criticality = f1ap.CriticalityReject
	v.ProtocolIEs = []f1ap.F1SetupRequestIEs{ie, ie}
	if e := v.Validate(); e == nil {
		t.Fatal("duplicate IDs accepted")
	}
}
