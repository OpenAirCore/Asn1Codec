package ngap

import (
	"encoding/json"
	"testing"

	s1ap "codeup.aliyun.com/radionxt/Asn1Codec/gen/go/s1ap"
	"codeup.aliyun.com/radionxt/Asn1Codec/runtime/goruntime"

	"github.com/stretchr/testify/require"
)

// Captured from s1ap.pcap frame 3 (20 octets, APER).
//     SACK (Ack=0, Arwnd=81920) , UEContextReleaseComplete
//
// S1 Application Protocol
//     S1AP-PDU: successfulOutcome (1)
//         successfulOutcome
//             procedureCode: id-UEContextRelease (23)
//             criticality: reject (0)
//             value
//                 UEContextReleaseComplete
//                     protocolIEs: 2 items
//                         Item 0: id-MME-UE-S1AP-ID
//                             ProtocolIE-Field
//                                 id: id-MME-UE-S1AP-ID (0)
//                                 criticality: ignore (1)
//                                 value
//                                     MME-UE-S1AP-ID: 11278
//                         Item 1: id-eNB-UE-S1AP-ID
//                             ProtocolIE-Field
//                                 id: id-eNB-UE-S1AP-ID (8)
//                                 criticality: ignore (1)
//                                 value
//                                     ENB-UE-S1AP-ID: 6

func TestS1apUEContextReleaseCompleteDecodeEncode(t *testing.T) {
	input := []byte{
		0x20, 0x17, 0x0, 0x10, 0x0, 0x0, 0x2, 0x0, 0x0, 0x40, 0x3, 0x40,
		0x2c, 0xe, 0x0, 0x8, 0x40, 0x2, 0x0, 0x6}

	// decode
	buf1 := goruntime.NewBitBufferFromBytes(input, goruntime.APER)
	var decoded s1ap.S1AP_PDU
	require.NoError(t, decoded.Decode(buf1))
	require.Equal(t, s1ap.ProcedureCode(s1ap.ProcedureCode_id_UEContextRelease), decoded.SuccessfulOutcome.ProcedureCode)
	require.Equal(t, s1ap.CriticalityReject, decoded.SuccessfulOutcome.Criticality)
	require.Equal(t, s1ap.SuccessfulOutcomeValuePresentUEContextReleaseComplete, decoded.SuccessfulOutcome.Value.Present)
	require.NotNil(t, decoded.SuccessfulOutcome.Value.UEContextReleaseComplete)
	require.NotEmpty(t, decoded.SuccessfulOutcome.Value.UEContextReleaseComplete.ProtocolIEs)

	expectedJson := `{
  "Present": 2,
  "SuccessfulOutcome": {
    "ProcedureCode": 23,
    "Value": {
      "Present": 14,
      "UEContextReleaseComplete": {
        "ProtocolIEs": [
          {
            "Criticality": 1,
            "Value": {
              "MME_UE_S1AP_ID": 11278
            }
          },
          {
            "Id": 8,
            "Criticality": 1,
            "Value": {
              "Present": 1,
              "ENB_UE_S1AP_ID": 6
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
