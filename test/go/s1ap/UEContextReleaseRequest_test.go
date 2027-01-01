package ngap

import (
	"encoding/json"
	"testing"

	s1ap "codeup.aliyun.com/radionxt/Asn1Codec/gen/go/s1ap"
	"codeup.aliyun.com/radionxt/Asn1Codec/runtime/goruntime"

	"github.com/stretchr/testify/require"
)

// Captured from s1ap.pcap frame 1 (26 octets, APER).
//     UEContextReleaseRequest [RadioNetwork-cause=user-inactivity]
//
// S1 Application Protocol
//     S1AP-PDU: initiatingMessage (0)
//         initiatingMessage
//             procedureCode: id-UEContextReleaseRequest (18)
//             criticality: ignore (1)
//             value
//                 UEContextReleaseRequest
//                     protocolIEs: 3 items
//                         Item 0: id-MME-UE-S1AP-ID
//                             ProtocolIE-Field
//                                 id: id-MME-UE-S1AP-ID (0)
//                                 criticality: reject (0)
//                                 value
//                                     MME-UE-S1AP-ID: 11278
//                         Item 1: id-eNB-UE-S1AP-ID
//                             ProtocolIE-Field
//                                 id: id-eNB-UE-S1AP-ID (8)
//                                 criticality: reject (0)
//                                 value
//                                     ENB-UE-S1AP-ID: 6
//                         Item 2: id-Cause
//                             ProtocolIE-Field
//                                 id: id-Cause (2)
//                                 criticality: ignore (1)
//                                 value
//                                     Cause: radioNetwork (0)
//                                         radioNetwork: user-inactivity (20)

func TestS1apUEContextReleaseRequestDecodeEncode(t *testing.T) {
	input := []byte{
		0x0, 0x12, 0x40, 0x16, 0x0, 0x0, 0x3, 0x0, 0x0, 0x0, 0x3, 0x40,
		0x2c, 0xe, 0x0, 0x8, 0x0, 0x2, 0x0, 0x6, 0x0, 0x2, 0x40, 0x2,
		0x2, 0x80}

	// decode
	buf1 := goruntime.NewBitBufferFromBytes(input, goruntime.APER)
	var decoded s1ap.S1AP_PDU
	require.NoError(t, decoded.Decode(buf1))
	require.Equal(t, s1ap.ProcedureCode(s1ap.ProcedureCode_id_UEContextReleaseRequest), decoded.InitiatingMessage.ProcedureCode)
	require.Equal(t, s1ap.CriticalityIgnore, decoded.InitiatingMessage.Criticality)
	require.Equal(t, s1ap.InitiatingMessageValuePresentUEContextReleaseRequest, decoded.InitiatingMessage.Value.Present)
	require.NotNil(t, decoded.InitiatingMessage.Value.UEContextReleaseRequest)
	require.NotEmpty(t, decoded.InitiatingMessage.Value.UEContextReleaseRequest.ProtocolIEs)

	expectedJson := `{
  "Present": 1,
  "InitiatingMessage": {
    "ProcedureCode": 18,
    "Criticality": 1,
    "Value": {
      "Present": 10,
      "UEContextReleaseRequest": {
        "ProtocolIEs": [
          {
            "Value": {
              "MME_UE_S1AP_ID": 11278
            }
          },
          {
            "Id": 8,
            "Value": {
              "Present": 1,
              "ENB_UE_S1AP_ID": 6
            }
          },
          {
            "Id": 2,
            "Criticality": 1,
            "Value": {
              "Present": 2,
              "Cause": {
                "Present": 1,
                "RadioNetwork": 20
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
