package nrppa

import (
	"testing"

	nrppa "codeup.aliyun.com/radionxt/Asn1Codec/gen/go/nrppa"
)

func TestNrppaValidateMismatchAndDuplicate(t *testing.T) {
	misc := nrppa.CauseMisc(nrppa.CauseMiscUnspecified)
	ie := nrppa.ErrorIndication_IEs{Id: nrppa.ProtocolIE_ID(nrppa.ProtocolIEID_id_Cause), Criticality: nrppa.CriticalityIgnore}
	if e := ie.Validate(); e == nil {
		t.Fatal("nil selected value accepted")
	}
	ie.Value.Present = nrppa.ErrorIndication_IEsValuePresentCause
	ie.Value.Cause = &nrppa.Cause{Present: nrppa.CausePresentMisc, Misc: &misc}
	if e := ie.Validate(); e != nil {
		t.Fatal(e)
	}
	ie.Criticality = nrppa.CriticalityReject
	if e := ie.Validate(); e == nil {
		t.Fatal("wrong criticality accepted")
	}
	ie.Criticality = nrppa.CriticalityIgnore
	v := nrppa.ErrorIndication{ProtocolIEs: []nrppa.ErrorIndication_IEs{ie, ie}}
	if e := v.Validate(); e == nil {
		t.Fatal("duplicate IDs accepted")
	}
}
