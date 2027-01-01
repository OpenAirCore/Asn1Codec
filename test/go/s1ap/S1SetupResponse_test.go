package ngap

import (
	"encoding/json"
	"testing"

	s1ap "codeup.aliyun.com/radionxt/Asn1Codec/gen/go/s1ap"
	"codeup.aliyun.com/radionxt/Asn1Codec/runtime/goruntime"

	"github.com/stretchr/testify/require"
)

// Captured from s1ap.pcap frame 1047 (36 octets, APER).
//     S1SetupResponse
//
// S1 Application Protocol
//     S1AP-PDU: successfulOutcome (1)
//         successfulOutcome
//             procedureCode: id-S1Setup (17)
//             criticality: reject (0)
//             value
//                 S1SetupResponse
//                     protocolIEs: 3 items
//                         Item 0: id-MMEname
//                             ProtocolIE-Field
//                                 id: id-MMEname (61)
//                                 criticality: ignore (1)
//                                 value
//                                     MMEname: mme
//                         Item 1: id-ServedGUMMEIs
//                             ProtocolIE-Field
//                                 id: id-ServedGUMMEIs (105)
//                                 criticality: reject (0)
//                                 value
//                                     ServedGUMMEIs: 1 item
//                                         Item 0
//                                             ServedGUMMEIsItem
//                                                 servedPLMNs: 1 item
//                                                     Item 0
//                                                         PLMNidentity: 64f011
//                                                         Mobile Country Code (MCC): China (460)
//                                                         Mobile Network Code (MNC): Unknown (11)
//                                                 servedGroupIDs: 1 item
//                                                     Item 0
//                                                         MME-Group-ID: 1 (0x0001)
//                                                 servedMMECs: 1 item
//                                                     Item 0
//                                                         MME-Code: 1 (0x01)
//                         Item 2: id-RelativeMMECapacity
//                             ProtocolIE-Field
//                                 id: id-RelativeMMECapacity (87)
//                                 criticality: ignore (1)
//                                 value
//                                     RelativeMMECapacity: 255

func TestS1apS1SetupResponseDecodeEncode(t *testing.T) {
	input := []byte{
		0x20, 0x11, 0x0, 0x20, 0x0, 0x0, 0x3, 0x0, 0x3d, 0x40, 0x5, 0x1,
		0x0, 0x6d, 0x6d, 0x65, 0x0, 0x69, 0x0, 0xb, 0x0, 0x0, 0x64, 0xf0,
		0x11, 0x0, 0x0, 0x0, 0x1, 0x0, 0x1, 0x0, 0x57, 0x40, 0x1, 0xff}

	// decode
	buf1 := goruntime.NewBitBufferFromBytes(input, goruntime.APER)
	var decoded s1ap.S1AP_PDU
	require.NoError(t, decoded.Decode(buf1))
	require.Equal(t, s1ap.ProcedureCode(s1ap.ProcedureCode_id_S1Setup), decoded.SuccessfulOutcome.ProcedureCode)
	require.Equal(t, s1ap.CriticalityReject, decoded.SuccessfulOutcome.Criticality)
	require.Equal(t, s1ap.SuccessfulOutcomeValuePresentS1SetupResponse, decoded.SuccessfulOutcome.Value.Present)
	require.NotNil(t, decoded.SuccessfulOutcome.Value.S1SetupResponse)
	require.NotEmpty(t, decoded.SuccessfulOutcome.Value.S1SetupResponse.ProtocolIEs)

	expectedJson := `{
  "Present": 2,
  "SuccessfulOutcome": {
    "ProcedureCode": 17,
    "Value": {
      "Present": 10,
      "S1SetupResponse": {
        "ProtocolIEs": [
          {
            "Id": 61,
            "Criticality": 1,
            "Value": {
              "MMEname": "bW1l"
            }
          },
          {
            "Id": 105,
            "Value": {
              "Present": 1,
              "ServedGUMMEIs": [
                {
                  "ServedPLMNs": [
                    "ZPAR"
                  ],
                  "ServedGroupIDs": [
                    "AAE="
                  ],
                  "ServedMMECs": [
                    "AQ=="
                  ]
                }
              ]
            }
          },
          {
            "Id": 87,
            "Criticality": 1,
            "Value": {
              "Present": 2,
              "RelativeMMECapacity": 255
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
