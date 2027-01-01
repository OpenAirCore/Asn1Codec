package ngap

import (
	"encoding/json"
	"testing"

	s1ap "codeup.aliyun.com/radionxt/Asn1Codec/gen/go/s1ap"
	"codeup.aliyun.com/radionxt/Asn1Codec/runtime/goruntime"

	"github.com/stretchr/testify/require"
)

// Captured from s1ap.pcap frame 157 (39 octets, APER).
//     E-RABSetupResponse
//
// S1 Application Protocol
//     S1AP-PDU: successfulOutcome (1)
//         successfulOutcome
//             procedureCode: id-E-RABSetup (5)
//             criticality: reject (0)
//             value
//                 E-RABSetupResponse
//                     protocolIEs: 3 items
//                         Item 0: id-MME-UE-S1AP-ID
//                             ProtocolIE-Field
//                                 id: id-MME-UE-S1AP-ID (0)
//                                 criticality: ignore (1)
//                                 value
//                                     MME-UE-S1AP-ID: 11282
//                         Item 1: id-eNB-UE-S1AP-ID
//                             ProtocolIE-Field
//                                 id: id-eNB-UE-S1AP-ID (8)
//                                 criticality: ignore (1)
//                                 value
//                                     ENB-UE-S1AP-ID: 15
//                         Item 2: id-E-RABSetupListBearerSURes
//                             ProtocolIE-Field
//                                 id: id-E-RABSetupListBearerSURes (28)
//                                 criticality: ignore (1)
//                                 value
//                                     E-RABSetupListBearerSURes: 1 item
//                                         Item 0: id-E-RABSetupItemBearerSURes
//                                             ProtocolIE-SingleContainer
//                                                 id: id-E-RABSetupItemBearerSURes (39)
//                                                 criticality: ignore (1)
//                                                 value
//                                                     E-RABSetupItemBearerSURes
//                                                         e-RAB-ID: 6
//                                                         transportLayerAddress: 0a587852 [bit length 32, 0000 1010  0101 1000  0111 1000  0101 0010 decimal value 173570130]
//                                                             transportLayerAddress(IPv4): 10.88.120.82
//                                                         gTP-TEID: 00000f06

func TestS1apE_RABSetupResponseDecodeEncode(t *testing.T) {
	input := []byte{
		0x20, 0x5, 0x0, 0x23, 0x0, 0x0, 0x3, 0x0, 0x0, 0x40, 0x3, 0x40,
		0x2c, 0x12, 0x0, 0x8, 0x40, 0x2, 0x0, 0xf, 0x0, 0x1c, 0x40, 0xf,
		0x0, 0x0, 0x27, 0x40, 0xa, 0xc, 0x1f, 0xa, 0x58, 0x78, 0x52, 0x0,
		0x0, 0xf, 0x6}

	// decode
	buf1 := goruntime.NewBitBufferFromBytes(input, goruntime.APER)
	var decoded s1ap.S1AP_PDU
	require.NoError(t, decoded.Decode(buf1))
	require.Equal(t, s1ap.ProcedureCode(s1ap.ProcedureCode_id_E_RABSetup), decoded.SuccessfulOutcome.ProcedureCode)
	require.Equal(t, s1ap.CriticalityReject, decoded.SuccessfulOutcome.Criticality)
	require.Equal(t, s1ap.SuccessfulOutcomeValuePresentE_RABSetupResponse, decoded.SuccessfulOutcome.Value.Present)
	require.NotNil(t, decoded.SuccessfulOutcome.Value.E_RABSetupResponse)
	require.NotEmpty(t, decoded.SuccessfulOutcome.Value.E_RABSetupResponse.ProtocolIEs)

	expectedJson := `{
  "Present": 2,
  "SuccessfulOutcome": {
    "ProcedureCode": 5,
    "Value": {
      "Present": 4,
      "E_RABSetupResponse": {
        "ProtocolIEs": [
          {
            "Criticality": 1,
            "Value": {
              "MME_UE_S1AP_ID": 11282
            }
          },
          {
            "Id": 8,
            "Criticality": 1,
            "Value": {
              "Present": 1,
              "ENB_UE_S1AP_ID": 15
            }
          },
          {
            "Id": 28,
            "Criticality": 1,
            "Value": {
              "Present": 2,
              "E_RABSetupListBearerSURes": [
                {
                  "Id": 39,
                  "Criticality": 1,
                  "Value": {
                    "E_RABSetupItemBearerSURes": {
                      "E_RAB_ID": 6,
                      "TransportLayerAddress": {
                        "Data": "Clh4Ug==",
                        "BitLen": 32
                      },
                      "GTP_TEID": "AAAPBg=="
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
