package ngap

import (
	"encoding/json"
	"testing"

	s1ap "codeup.aliyun.com/radionxt/Asn1Codec/gen/go/s1ap"
	"codeup.aliyun.com/radionxt/Asn1Codec/runtime/goruntime"

	"github.com/stretchr/testify/require"
)

// Captured from s1ap.pcap frame 7 (53 octets, APER).
//     InitialContextSetupResponse
//
// S1 Application Protocol
//     S1AP-PDU: successfulOutcome (1)
//         successfulOutcome
//             procedureCode: id-InitialContextSetup (9)
//             criticality: reject (0)
//             value
//                 InitialContextSetupResponse
//                     protocolIEs: 3 items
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
//                                     ENB-UE-S1AP-ID: 7
//                         Item 2: id-E-RABSetupListCtxtSURes
//                             ProtocolIE-Field
//                                 id: id-E-RABSetupListCtxtSURes (51)
//                                 criticality: ignore (1)
//                                 value
//                                     E-RABSetupListCtxtSURes: 2 items
//                                         Item 0: id-E-RABSetupItemCtxtSURes
//                                             ProtocolIE-SingleContainer
//                                                 id: id-E-RABSetupItemCtxtSURes (50)
//                                                 criticality: ignore (1)
//                                                 value
//                                                     E-RABSetupItemCtxtSURes
//                                                         e-RAB-ID: 5
//                                                         transportLayerAddress: 0a587852 [bit length 32, 0000 1010  0101 1000  0111 1000  0101 0010 decimal value 173570130]
//                                                             transportLayerAddress(IPv4): 10.88.120.82
//                                                         gTP-TEID: 00000705
//                                         Item 1: id-E-RABSetupItemCtxtSURes
//                                             ProtocolIE-SingleContainer
//                                                 id: id-E-RABSetupItemCtxtSURes (50)
//                                                 criticality: ignore (1)
//                                                 value
//                                                     E-RABSetupItemCtxtSURes
//                                                         e-RAB-ID: 6
//                                                         transportLayerAddress: 0a587852 [bit length 32, 0000 1010  0101 1000  0111 1000  0101 0010 decimal value 173570130]
//                                                             transportLayerAddress(IPv4): 10.88.120.82
//                                                         gTP-TEID: 00000706

func TestS1apInitialContextSetupResponseDecodeEncode(t *testing.T) {
	input := []byte{
		0x20, 0x9, 0x0, 0x31, 0x0, 0x0, 0x3, 0x0, 0x0, 0x40, 0x3, 0x40,
		0x2c, 0xe, 0x0, 0x8, 0x40, 0x2, 0x0, 0x7, 0x0, 0x33, 0x40, 0x1d,
		0x1, 0x0, 0x32, 0x40, 0xa, 0xa, 0x1f, 0xa, 0x58, 0x78, 0x52, 0x0,
		0x0, 0x7, 0x5, 0x0, 0x32, 0x40, 0xa, 0xc, 0x1f, 0xa, 0x58, 0x78,
		0x52, 0x0, 0x0, 0x7, 0x6}

	// decode
	buf1 := goruntime.NewBitBufferFromBytes(input, goruntime.APER)
	var decoded s1ap.S1AP_PDU
	require.NoError(t, decoded.Decode(buf1))
	require.Equal(t, s1ap.ProcedureCode(s1ap.ProcedureCode_id_InitialContextSetup), decoded.SuccessfulOutcome.ProcedureCode)
	require.Equal(t, s1ap.CriticalityReject, decoded.SuccessfulOutcome.Criticality)
	require.Equal(t, s1ap.SuccessfulOutcomeValuePresentInitialContextSetupResponse, decoded.SuccessfulOutcome.Value.Present)
	require.NotNil(t, decoded.SuccessfulOutcome.Value.InitialContextSetupResponse)
	require.NotEmpty(t, decoded.SuccessfulOutcome.Value.InitialContextSetupResponse.ProtocolIEs)

	expectedJson := `{
  "Present": 2,
  "SuccessfulOutcome": {
    "ProcedureCode": 9,
    "Value": {
      "Present": 7,
      "InitialContextSetupResponse": {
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
              "ENB_UE_S1AP_ID": 7
            }
          },
          {
            "Id": 51,
            "Criticality": 1,
            "Value": {
              "Present": 2,
              "E_RABSetupListCtxtSURes": [
                {
                  "Id": 50,
                  "Criticality": 1,
                  "Value": {
                    "E_RABSetupItemCtxtSURes": {
                      "E_RAB_ID": 5,
                      "TransportLayerAddress": {
                        "Data": "Clh4Ug==",
                        "BitLen": 32
                      },
                      "GTP_TEID": "AAAHBQ=="
                    }
                  }
                },
                {
                  "Id": 50,
                  "Criticality": 1,
                  "Value": {
                    "E_RABSetupItemCtxtSURes": {
                      "E_RAB_ID": 6,
                      "TransportLayerAddress": {
                        "Data": "Clh4Ug==",
                        "BitLen": 32
                      },
                      "GTP_TEID": "AAAHBg=="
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
