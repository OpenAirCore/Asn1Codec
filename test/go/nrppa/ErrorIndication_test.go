package nrppa

import (
	"encoding/json"
	"testing"

	nrppa "codeup.aliyun.com/radionxt/Asn1Codec/gen/go/nrppa"
	"codeup.aliyun.com/radionxt/Asn1Codec/runtime/goruntime"

	"github.com/stretchr/testify/require"
)

func TestNrppaErrorIndicationDecodeEncode(t *testing.T) {
	input := []byte{0x00, 0x00, 0x40, 0x00, 0x05, 0x38, 0x00, 0x01, 0x00, 0x00, 0x40, 0x01, 0x80}

	buf := goruntime.NewBitBufferFromBytes(input, goruntime.APER)
	var decoded nrppa.NRPPA_PDU
	require.NoError(t, decoded.Decode(buf))
	require.Equal(t, nrppa.NRPPA_PDUPresentInitiatingMessage, decoded.Present)
	require.Equal(t, nrppa.ProcedureCode(nrppa.ProcedureCode_id_errorIndication), decoded.InitiatingMessage.ProcedureCode)
	require.Equal(t, nrppa.CriticalityIgnore, decoded.InitiatingMessage.Criticality)
	require.Equal(t, nrppa.NRPPATransactionID(5), decoded.InitiatingMessage.NrppatransactionID)
	require.Equal(t, nrppa.InitiatingMessageValuePresentErrorIndication, decoded.InitiatingMessage.Value.Present)
	require.NotNil(t, decoded.InitiatingMessage.Value.ErrorIndication)
	require.NoError(t, decoded.InitiatingMessage.Value.ErrorIndication.Validate())

	expectedJson := `{
  "Present": 1,
  "InitiatingMessage": {
    "Criticality": 1,
    "NrppatransactionID": 5,
    "Value": {
      "Present": 8,
      "ErrorIndication": {
        "ProtocolIEs": [
          {
            "Criticality": 1,
            "Value": {
              "Cause": {
                "Present": 3,
                "Misc": 0
              }
            }
          }
        ]
      }
    }
  }
}`

	jsonStr, err := json.MarshalIndent(decoded, "", "  ")
	require.NoError(t, err)
	t.Logf("Decoded JSON: %s", string(jsonStr))
	require.Equal(t, expectedJson, string(jsonStr))

	out := goruntime.NewBitBuffer(goruntime.APER)
	require.NoError(t, decoded.Encode(out))
	require.Equal(t, input, out.Bytes())
}
