package ngap

import (
	"encoding/json"
	"testing"

	s1ap "codeup.aliyun.com/radionxt/Asn1Codec/gen/go/s1ap"
	"codeup.aliyun.com/radionxt/Asn1Codec/runtime/goruntime"

	"github.com/stretchr/testify/require"
)

// Captured from s1ap.pcap frame 2 (22 octets, APER).
//     SACK (Ack=0, Arwnd=106496) , UEContextReleaseCommand [RadioNetwork-cause=user-inactivity]
//
// S1 Application Protocol
//     S1AP-PDU: initiatingMessage (0)
//         initiatingMessage
//             procedureCode: id-UEContextRelease (23)
//             criticality: reject (0)
//             value
//                 UEContextReleaseCommand
//                     protocolIEs: 2 items
//                         Item 0: id-UE-S1AP-IDs
//                             ProtocolIE-Field
//                                 id: id-UE-S1AP-IDs (99)
//                                 criticality: reject (0)
//                                 value
//                                     UE-S1AP-IDs: uE-S1AP-ID-pair (0)
//                                         uE-S1AP-ID-pair
//                                             mME-UE-S1AP-ID: 11278
//                                             eNB-UE-S1AP-ID: 6
//                         Item 1: id-Cause
//                             ProtocolIE-Field
//                                 id: id-Cause (2)
//                                 criticality: ignore (1)
//                                 value
//                                     Cause: radioNetwork (0)
//                                         radioNetwork: user-inactivity (20)

func TestS1apUEContextReleaseCommandDecodeEncode(t *testing.T) {
	input := []byte{
		0x0, 0x17, 0x0, 0x12, 0x0, 0x0, 0x2, 0x0, 0x63, 0x0, 0x5, 0x4,
		0x2c, 0xe, 0x0, 0x6, 0x0, 0x2, 0x40, 0x2, 0x2, 0x80}

	// decode
	buf1 := goruntime.NewBitBufferFromBytes(input, goruntime.APER)
	var decoded s1ap.S1AP_PDU
	require.NoError(t, decoded.Decode(buf1))
	require.Equal(t, s1ap.ProcedureCode(s1ap.ProcedureCode_id_UEContextRelease), decoded.InitiatingMessage.ProcedureCode)
	require.Equal(t, s1ap.CriticalityReject, decoded.InitiatingMessage.Criticality)
	require.Equal(t, s1ap.InitiatingMessageValuePresentUEContextReleaseCommand, decoded.InitiatingMessage.Value.Present)
	require.NotNil(t, decoded.InitiatingMessage.Value.UEContextReleaseCommand)
	require.NotEmpty(t, decoded.InitiatingMessage.Value.UEContextReleaseCommand.ProtocolIEs)

	expectedJson := `{
  "Present": 1,
  "InitiatingMessage": {
    "ProcedureCode": 23,
    "Value": {
      "Present": 26,
      "UEContextReleaseCommand": {
        "ProtocolIEs": [
          {
            "Id": 99,
            "Value": {
              "UE_S1AP_IDs": {
                "Present": 1,
                "UE_S1AP_ID_pair": {
                  "MME_UE_S1AP_ID": 11278,
                  "ENB_UE_S1AP_ID": 6
                }
              }
            }
          },
          {
            "Id": 2,
            "Criticality": 1,
            "Value": {
              "Present": 1,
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
