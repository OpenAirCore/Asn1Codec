package ngap

import (
	ngap "codeup.aliyun.com/radionxt/Asn1Codec/gen/go/ngap"
	"codeup.aliyun.com/radionxt/Asn1Codec/runtime/goruntime"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
)

// NG Application Protocol (UEContextReleaseRequest)
//     NGAP-PDU: initiatingMessage (0)
//         initiatingMessage
//             procedureCode: id-UEContextReleaseRequest (42)
//             criticality: ignore (1)
//             value
//                 UEContextReleaseRequest
//                     protocolIEs: 3 items
//                         Item 0: id-AMF-UE-NGAP-ID
//                             ProtocolIE-Field
//                                 id: id-AMF-UE-NGAP-ID (10)
//                                 criticality: reject (0)
//                                 value
//                                     AMF-UE-NGAP-ID: 37001
//                         Item 1: id-RAN-UE-NGAP-ID
//                             ProtocolIE-Field
//                                 id: id-RAN-UE-NGAP-ID (85)
//                                 criticality: reject (0)
//                                 value
//                                     RAN-UE-NGAP-ID: 3
//                         Item 2: id-Cause
//                             ProtocolIE-Field
//                                 id: id-Cause (15)
//                                 criticality: ignore (1)
//                                 value
//                                     Cause: radioNetwork (0)
//                                         radioNetwork: unspecified (0)

func TestNgapUEContextReleaseRequesttDecodeEncode(t *testing.T) {
	input := []byte{0x0, 0x2a, 0x40, 0x16, 0x0, 0x0, 0x3, 0x0, 0xa, 0x0, 0x3, 0x20, 0x90, 0x89, 0x0, 0x55, 0x0, 0x2, 0x0, 0x3, 0x0, 0xf, 0x40, 0x2, 0x0, 0x0}

	// decode
	buf1 := goruntime.NewBitBufferFromBytes(input, goruntime.APER)
	var decoded ngap.NGAP_PDU
	require.NoError(t, decoded.Decode(buf1))
	require.Equal(t, ngap.ProcedureCode(ngap.ProcedureCode_id_UEContextReleaseRequest), decoded.InitiatingMessage.ProcedureCode)
	require.Equal(t, ngap.CriticalityIgnore, decoded.InitiatingMessage.Criticality)
	require.Equal(t, ngap.InitiatingMessageValuePresentUEContextReleaseRequest, decoded.InitiatingMessage.Value.Present)
	require.NotNil(t, decoded.InitiatingMessage.Value.UEContextReleaseRequest)
	require.NotEmpty(t, decoded.InitiatingMessage.Value.UEContextReleaseRequest.ProtocolIEs)

	expectedJson := `{
  "Present": 1,
  "InitiatingMessage": {
    "ProcedureCode": 42,
    "Criticality": 1,
    "Value": {
      "Present": 60,
      "UEContextReleaseRequest": {
        "ProtocolIEs": [
          {
            "Id": 10,
            "Value": {
              "AMF_UE_NGAP_ID": 37001
            }
          },
          {
            "Id": 85,
            "Value": {
              "Present": 1,
              "RAN_UE_NGAP_ID": 3
            }
          },
          {
            "Id": 15,
            "Criticality": 1,
            "Value": {
              "Present": 3,
              "Cause": {
                "Present": 1,
                "RadioNetwork": 0
              }
            }
          }
        ]
      }
    }
  }
}`

	jsonStr, _ := json.MarshalIndent(decoded, "", "  ")
	t.Logf("Decoded JSON: %s", string(jsonStr))
	require.Equal(t, expectedJson, string(jsonStr))

	// encode
	buf2 := goruntime.NewBitBuffer(goruntime.APER)
	require.NoError(t, decoded.Encode(buf2))

	require.Equal(t, input, buf2.Bytes())
}
