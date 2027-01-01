package ngap

import (
	"encoding/json"
	"testing"

	s1ap "codeup.aliyun.com/radionxt/Asn1Codec/gen/go/s1ap"
	"codeup.aliyun.com/radionxt/Asn1Codec/runtime/goruntime"

	"github.com/stretchr/testify/require"
)

// Captured from s1ap.pcap frame 1046 (50 octets, APER).
//     S1SetupRequest
//
// S1 Application Protocol
//     S1AP-PDU: initiatingMessage (0)
//         initiatingMessage
//             procedureCode: id-S1Setup (17)
//             criticality: reject (0)
//             value
//                 S1SetupRequest
//                     protocolIEs: 4 items
//                         Item 0: id-Global-ENB-ID
//                             ProtocolIE-Field
//                                 id: id-Global-ENB-ID (59)
//                                 criticality: reject (0)
//                                 value
//                                     Global-ENB-ID
//                                         pLMNidentity: 64f011
//                                         Mobile Country Code (MCC): China (460)
//                                         Mobile Network Code (MNC): Unknown (11)
//                                         eNB-ID: macroENB-ID (0)
//                                             macroENB-ID: 000010 [bit length 20, 4 LSB pad bits, 0000 0000  0000 0000  0001 .... decimal value 1]
//                         Item 1: id-eNBname
//                             ProtocolIE-Field
//                                 id: id-eNBname (60)
//                                 criticality: ignore (1)
//                                 value
//                                     ENBname: SmallCell
//                         Item 2: id-SupportedTAs
//                             ProtocolIE-Field
//                                 id: id-SupportedTAs (64)
//                                 criticality: reject (0)
//                                 value
//                                     SupportedTAs: 1 item
//                                         Item 0
//                                             SupportedTAs-Item
//                                                 tAC: 82 (0x0052)
//                                                 broadcastPLMNs: 1 item
//                                                     Item 0
//                                                         PLMNidentity: 64f011
//                                                         Mobile Country Code (MCC): China (460)
//                                                         Mobile Network Code (MNC): Unknown (11)
//                         Item 3: id-DefaultPagingDRX
//                             ProtocolIE-Field
//                                 id: id-DefaultPagingDRX (137)
//                                 criticality: ignore (1)
//                                 value
//                                     PagingDRX: v128 (2)

func TestS1apS1SetupRequestDecodeEncode(t *testing.T) {
	input := []byte{
		0x0, 0x11, 0x0, 0x2e, 0x0, 0x0, 0x4, 0x0, 0x3b, 0x0, 0x8, 0x0,
		0x64, 0xf0, 0x11, 0x0, 0x0, 0x0, 0x10, 0x0, 0x3c, 0x40, 0xb, 0x4,
		0x0, 0x53, 0x6d, 0x61, 0x6c, 0x6c, 0x43, 0x65, 0x6c, 0x6c, 0x0, 0x40,
		0x0, 0x7, 0x0, 0x0, 0x14, 0x80, 0x64, 0xf0, 0x11, 0x0, 0x89, 0x40,
		0x1, 0x40}

	// decode
	buf1 := goruntime.NewBitBufferFromBytes(input, goruntime.APER)
	var decoded s1ap.S1AP_PDU
	require.NoError(t, decoded.Decode(buf1))
	require.Equal(t, s1ap.ProcedureCode(s1ap.ProcedureCode_id_S1Setup), decoded.InitiatingMessage.ProcedureCode)
	require.Equal(t, s1ap.CriticalityReject, decoded.InitiatingMessage.Criticality)
	require.Equal(t, s1ap.InitiatingMessageValuePresentS1SetupRequest, decoded.InitiatingMessage.Value.Present)
	require.NotNil(t, decoded.InitiatingMessage.Value.S1SetupRequest)
	require.NotEmpty(t, decoded.InitiatingMessage.Value.S1SetupRequest.ProtocolIEs)

	expectedJson := `{
  "Present": 1,
  "InitiatingMessage": {
    "ProcedureCode": 17,
    "Value": {
      "Present": 19,
      "S1SetupRequest": {
        "ProtocolIEs": [
          {
            "Id": 59,
            "Value": {
              "Global_ENB_ID": {
                "PLMNidentity": "ZPAR",
                "ENB_ID": {
                  "Present": 1,
                  "MacroENB_ID": {
                    "Data": "AAAQ",
                    "BitLen": 20
                  }
                }
              }
            }
          },
          {
            "Id": 60,
            "Criticality": 1,
            "Value": {
              "Present": 1,
              "ENBname": "U21hbGxDZWxs"
            }
          },
          {
            "Id": 64,
            "Value": {
              "Present": 2,
              "SupportedTAs": [
                {
                  "TAC": "AFI=",
                  "BroadcastPLMNs": [
                    "ZPAR"
                  ]
                }
              ]
            }
          },
          {
            "Id": 137,
            "Criticality": 1,
            "Value": {
              "Present": 3,
              "PagingDRX": 2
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
