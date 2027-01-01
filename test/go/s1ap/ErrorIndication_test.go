package ngap

import (
	"encoding/json"
	"testing"

	s1ap "codeup.aliyun.com/radionxt/Asn1Codec/gen/go/s1ap"
	"codeup.aliyun.com/radionxt/Asn1Codec/runtime/goruntime"

	"github.com/stretchr/testify/require"
)

// Captured from s1ap.pcap frame 1090 (19 octets, APER).
//     SACK (Ack=15, Arwnd=81920) , ErrorIndication [RadioNetwork-cause=unknown-enb-ue-s1ap-id]
//
// S1 Application Protocol
//     S1AP-PDU: initiatingMessage (0)
//         initiatingMessage
//             procedureCode: id-ErrorIndication (15)
//             criticality: ignore (1)
//             value
//                 ErrorIndication
//                     protocolIEs: 2 items
//                         Item 0: id-eNB-UE-S1AP-ID
//                             ProtocolIE-Field
//                                 id: id-eNB-UE-S1AP-ID (8)
//                                 criticality: ignore (1)
//                                 value
//                                     ENB-UE-S1AP-ID: 1
//                         Item 1: id-Cause
//                             ProtocolIE-Field
//                                 id: id-Cause (2)
//                                 criticality: ignore (1)
//                                 value
//                                     Cause: radioNetwork (0)
//                                         radioNetwork: unknown-enb-ue-s1ap-id (14)

func TestS1apErrorIndicationDecodeEncode(t *testing.T) {
	input := []byte{
		0x0, 0xf, 0x40, 0xf, 0x0, 0x0, 0x2, 0x0, 0x8, 0x40, 0x2, 0x0,
		0x1, 0x0, 0x2, 0x40, 0x2, 0x1, 0xc0}

	// decode
	buf1 := goruntime.NewBitBufferFromBytes(input, goruntime.APER)
	var decoded s1ap.S1AP_PDU
	require.NoError(t, decoded.Decode(buf1))
	require.Equal(t, s1ap.ProcedureCode(s1ap.ProcedureCode_id_ErrorIndication), decoded.InitiatingMessage.ProcedureCode)
	require.Equal(t, s1ap.CriticalityIgnore, decoded.InitiatingMessage.Criticality)
	require.Equal(t, s1ap.InitiatingMessageValuePresentErrorIndication, decoded.InitiatingMessage.Value.Present)
	require.NotNil(t, decoded.InitiatingMessage.Value.ErrorIndication)
	require.NotEmpty(t, decoded.InitiatingMessage.Value.ErrorIndication.ProtocolIEs)

	expectedJson := `{
  "Present": 1,
  "InitiatingMessage": {
    "ProcedureCode": 15,
    "Criticality": 1,
    "Value": {
      "Present": 18,
      "ErrorIndication": {
        "ProtocolIEs": [
          {
            "Id": 8,
            "Criticality": 1,
            "Value": {
              "Present": 1,
              "ENB_UE_S1AP_ID": 1
            }
          },
          {
            "Id": 2,
            "Criticality": 1,
            "Value": {
              "Present": 2,
              "Cause": {
                "Present": 1,
                "RadioNetwork": 14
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
