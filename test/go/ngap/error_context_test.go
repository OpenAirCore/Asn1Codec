package ngap

import (
	"errors"
	"strings"
	"testing"

	ngap "codeup.aliyun.com/radionxt/Asn1Codec/gen/go/ngap"
	"codeup.aliyun.com/radionxt/Asn1Codec/runtime/goruntime"
)

func requireErrorContext(t *testing.T, err, cause error, parts ...string) {
	t.Helper()
	if !errors.Is(err, cause) {
		t.Fatalf("got %v, want cause %v", err, cause)
	}
	for _, part := range parts {
		if !strings.Contains(err.Error(), part) {
			t.Errorf("error %q does not contain %q", err, part)
		}
	}
	t.Log(err)
}

func TestNgapEncodeErrorContext(t *testing.T) {
	id := ngap.RAN_UE_NGAP_ID(-1)
	v := ngap.InitialUEMessage{ProtocolIEs: []ngap.InitialUEMessage_IEs{{
		Id:          ngap.ProtocolIE_ID(ngap.ProtocolIEID_id_RAN_UE_NGAP_ID),
		Criticality: ngap.CriticalityReject,
		Value: ngap.InitialUEMessage_IEsValue{
			Present:        ngap.InitialUEMessage_IEsValuePresentRAN_UE_NGAP_ID,
			RAN_UE_NGAP_ID: &id,
		},
	}}}
	err := v.Encode(goruntime.NewBitBuffer(goruntime.APER))
	requireErrorContext(t, err, goruntime.ErrConstraintViolation,
		"encode", "aper", "InitialUEMessage.ProtocolIEs", "[0]", "IE ID=85", "RAN_UE_NGAP_ID", "bit=", "-1", "4294967295")
}

func TestNgapDecodeIEErrorContext(t *testing.T) {
	for _, tc := range []struct {
		name    string
		payload []byte
		cause   error
	}{
		{"truncated", nil, goruntime.ErrBufferUnderflow},
		// Extension bit=0, root enum index=15, allowed range=0..9.
		{"constraint", []byte{0x78}, goruntime.ErrConstraintViolation},
	} {
		t.Run(tc.name, func(t *testing.T) {
			b := goruntime.NewBitBuffer(goruntime.APER)
			for _, err := range []error{
				b.EncodeBoolean(false),
				b.EncodeConstrainedInt(1, 0, 65535),
				b.EncodeConstrainedInt(ngap.ProtocolIEID_id_RRCEstablishmentCause, 0, 65535),
				b.EncodeEnumerated(1, 3),
				b.EncodeOctetString(tc.payload, 0, -1),
			} {
				if err != nil {
					t.Fatal(err)
				}
			}
			var v ngap.InitialUEMessage
			err := v.Decode(goruntime.NewBitBufferFromBytes(b.Bytes(), goruntime.APER))
			requireErrorContext(t, err, tc.cause,
				"decode", "aper", "InitialUEMessage.ProtocolIEs", "[0]", "IE ID=90", "RRCEstablishmentCause", "bit=")
		})
	}
}

func TestNgapDecodeProcedureErrorContext(t *testing.T) {
	b := goruntime.NewBitBuffer(goruntime.APER)
	if err := b.EncodeConstrainedInt(ngap.ProcedureCode_id_InitialUEMessage, 0, 255); err != nil {
		t.Fatal(err)
	}
	if err := b.EncodeEnumerated(int64(ngap.CriticalityReject), 3); err != nil {
		t.Fatal(err)
	}
	if err := b.EncodeOctetString(nil, 0, -1); err != nil {
		t.Fatal(err)
	}
	var v ngap.InitiatingMessage
	err := v.Decode(goruntime.NewBitBufferFromBytes(b.Bytes(), goruntime.APER))
	requireErrorContext(t, err, goruntime.ErrConstraintViolation,
		"decode", "InitiatingMessage", "procedureCode=15", "criticality=0", "expected", "1", "InitialUEMessage")
}
