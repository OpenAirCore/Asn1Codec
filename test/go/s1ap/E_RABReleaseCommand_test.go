package ngap

import (
	"encoding/json"
	"testing"

	s1ap "codeup.aliyun.com/radionxt/Asn1Codec/gen/go/s1ap"
	"codeup.aliyun.com/radionxt/Asn1Codec/runtime/goruntime"

	"github.com/stretchr/testify/require"
)

// Captured from s1ap.pcap frame 1073 (46 octets, APER).
//     SACK (Ack=19, Arwnd=106496) , E-RABReleaseCommand [Misc-cause=control-processing-overload], Deactivate EPS bearer context request (Regular deactivation)
//
// S1 Application Protocol
//     S1AP-PDU: initiatingMessage (0)
//         initiatingMessage
//             procedureCode: id-E-RABRelease (7)
//             criticality: reject (0)
//             value
//                 E-RABReleaseCommand
//                     protocolIEs: 4 items
//                         Item 0: id-MME-UE-S1AP-ID
//                             ProtocolIE-Field
//                                 id: id-MME-UE-S1AP-ID (0)
//                                 criticality: reject (0)
//                                 value
//                                     MME-UE-S1AP-ID: 12001
//                         Item 1: id-eNB-UE-S1AP-ID
//                             ProtocolIE-Field
//                                 id: id-eNB-UE-S1AP-ID (8)
//                                 criticality: reject (0)
//                                 value
//                                     ENB-UE-S1AP-ID: 0
//                         Item 2: id-E-RABToBeReleasedList
//                             ProtocolIE-Field
//                                 id: id-E-RABToBeReleasedList (33)
//                                 criticality: ignore (1)
//                                 value
//                                     E-RABList: 1 item
//                                         Item 0: id-E-RABItem
//                                             ProtocolIE-SingleContainer
//                                                 id: id-E-RABItem (35)
//                                                 criticality: ignore (1)
//                                                 value
//                                                     E-RABItem
//                                                         e-RAB-ID: 7
//                                                         cause: misc (4)
//                                                             misc: control-processing-overload (0)
//                         Item 3: id-NAS-PDU
//                             ProtocolIE-Field
//                                 id: id-NAS-PDU (26)
//                                 criticality: ignore (1)
//                                 value
//                                     NAS-PDU: 2780e64679047200cd24
//                                     Non-Access-Stratum (NAS)PDU
//                                         0010 .... = Security header type: Integrity protected and ciphered (2)
//                                         .... 0111 = Protocol discriminator: EPS mobility management messages (0x7)
//                                         Message authentication code: 0x80e64679
//                                         Sequence number: 4
//                                         0111 .... = EPS bearer identity: EPS bearer identity value 7 (7)
//                                         .... 0010 = Protocol discriminator: EPS session management messages (0x2)
//                                         Procedure transaction identity: 0
//                                         NAS EPS session management messages: Deactivate EPS bearer context request (0xcd)
//                                         ESM cause
//                                             Cause: Regular deactivation (36)

func TestS1apE_RABReleaseCommandDecodeEncode(t *testing.T) {
	input := []byte{
		0x0, 0x7, 0x0, 0x2a, 0x0, 0x0, 0x4, 0x0, 0x0, 0x0, 0x3, 0x40,
		0x2e, 0xe1, 0x0, 0x8, 0x0, 0x2, 0x0, 0x0, 0x0, 0x21, 0x40, 0x7,
		0x0, 0x0, 0x23, 0x40, 0x2, 0xe, 0x80, 0x0, 0x1a, 0x40, 0xb, 0xa,
		0x27, 0x80, 0xe6, 0x46, 0x79, 0x4, 0x72, 0x0, 0xcd, 0x24}

	// decode
	buf1 := goruntime.NewBitBufferFromBytes(input, goruntime.APER)
	var decoded s1ap.S1AP_PDU
	require.NoError(t, decoded.Decode(buf1))
	require.Equal(t, s1ap.ProcedureCode(s1ap.ProcedureCode_id_E_RABRelease), decoded.InitiatingMessage.ProcedureCode)
	require.Equal(t, s1ap.CriticalityReject, decoded.InitiatingMessage.Criticality)
	require.Equal(t, s1ap.InitiatingMessageValuePresentE_RABReleaseCommand, decoded.InitiatingMessage.Value.Present)
	require.NotNil(t, decoded.InitiatingMessage.Value.E_RABReleaseCommand)
	require.NotEmpty(t, decoded.InitiatingMessage.Value.E_RABReleaseCommand.ProtocolIEs)

	expectedJson := `{
  "Present": 1,
  "InitiatingMessage": {
    "ProcedureCode": 7,
    "Value": {
      "Present": 7,
      "E_RABReleaseCommand": {
        "ProtocolIEs": [
          {
            "Value": {
              "MME_UE_S1AP_ID": 12001
            }
          },
          {
            "Id": 8,
            "Value": {
              "Present": 1,
              "ENB_UE_S1AP_ID": 0
            }
          },
          {
            "Id": 33,
            "Criticality": 1,
            "Value": {
              "Present": 3,
              "E_RABList": [
                {
                  "Id": 35,
                  "Criticality": 1,
                  "Value": {
                    "E_RABItem": {
                      "E_RAB_ID": 7,
                      "Cause": {
                        "Present": 5,
                        "Misc": 0
                      }
                    }
                  }
                }
              ]
            }
          },
          {
            "Id": 26,
            "Criticality": 1,
            "Value": {
              "Present": 4,
              "NAS_PDU": "J4DmRnkEcgDNJA=="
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
