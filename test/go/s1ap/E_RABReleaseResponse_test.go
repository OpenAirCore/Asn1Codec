package ngap

import (
	"encoding/json"
	"testing"

	s1ap "codeup.aliyun.com/radionxt/Asn1Codec/gen/go/s1ap"
	"codeup.aliyun.com/radionxt/Asn1Codec/runtime/goruntime"

	"github.com/stretchr/testify/require"
)

// Captured from s1ap.pcap frame 1075 (30 octets, APER).
//     UplinkNASTransport, Deactivate EPS bearer context accept, E-RABReleaseResponse
//
// S1 Application Protocol
//     S1AP-PDU: successfulOutcome (1)
//         successfulOutcome
//             procedureCode: id-E-RABRelease (7)
//             criticality: reject (0)
//             value
//                 E-RABReleaseResponse
//                     protocolIEs: 3 items
//                         Item 0: id-MME-UE-S1AP-ID
//                             ProtocolIE-Field
//                                 id: id-MME-UE-S1AP-ID (0)
//                                 criticality: ignore (1)
//                                 value
//                                     MME-UE-S1AP-ID: 12001
//                         Item 1: id-eNB-UE-S1AP-ID
//                             ProtocolIE-Field
//                                 id: id-eNB-UE-S1AP-ID (8)
//                                 criticality: ignore (1)
//                                 value
//                                     ENB-UE-S1AP-ID: 0
//                         Item 2: id-E-RABReleaseListBearerRelComp
//                             ProtocolIE-Field
//                                 id: id-E-RABReleaseListBearerRelComp (69)
//                                 criticality: ignore (1)
//                                 value
//                                     E-RABReleaseListBearerRelComp: 1 item
//                                         Item 0: id-E-RABReleaseItemBearerRelComp
//                                             ProtocolIE-SingleContainer
//                                                 id: id-E-RABReleaseItemBearerRelComp (15)
//                                                 criticality: ignore (1)
//                                                 value
//                                                     E-RABReleaseItemBearerRelComp
//                                                         e-RAB-ID: 7

func TestS1apE_RABReleaseResponseDecodeEncode(t *testing.T) {
	input := []byte{
		0x20, 0x7, 0x0, 0x1a, 0x0, 0x0, 0x3, 0x0, 0x0, 0x40, 0x3, 0x40,
		0x2e, 0xe1, 0x0, 0x8, 0x40, 0x2, 0x0, 0x0, 0x0, 0x45, 0x40, 0x6,
		0x0, 0x0, 0xf, 0x40, 0x1, 0xe}

	// decode
	buf1 := goruntime.NewBitBufferFromBytes(input, goruntime.APER)
	var decoded s1ap.S1AP_PDU
	require.NoError(t, decoded.Decode(buf1))
	require.Equal(t, s1ap.ProcedureCode(s1ap.ProcedureCode_id_E_RABRelease), decoded.SuccessfulOutcome.ProcedureCode)
	require.Equal(t, s1ap.CriticalityReject, decoded.SuccessfulOutcome.Criticality)
	require.Equal(t, s1ap.SuccessfulOutcomeValuePresentE_RABReleaseResponse, decoded.SuccessfulOutcome.Value.Present)
	require.NotNil(t, decoded.SuccessfulOutcome.Value.E_RABReleaseResponse)
	require.NotEmpty(t, decoded.SuccessfulOutcome.Value.E_RABReleaseResponse.ProtocolIEs)

	expectedJson := `{
  "Present": 2,
  "SuccessfulOutcome": {
    "ProcedureCode": 7,
    "Value": {
      "Present": 6,
      "E_RABReleaseResponse": {
        "ProtocolIEs": [
          {
            "Criticality": 1,
            "Value": {
              "MME_UE_S1AP_ID": 12001
            }
          },
          {
            "Id": 8,
            "Criticality": 1,
            "Value": {
              "Present": 1,
              "ENB_UE_S1AP_ID": 0
            }
          },
          {
            "Id": 69,
            "Criticality": 1,
            "Value": {
              "Present": 2,
              "E_RABReleaseListBearerRelComp": [
                {
                  "Id": 15,
                  "Criticality": 1,
                  "Value": {
                    "E_RABReleaseItemBearerRelComp": {
                      "E_RAB_ID": 7
                    }
                  }
                }
              ]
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
