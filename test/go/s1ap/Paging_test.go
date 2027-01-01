package ngap

import (
	"encoding/json"
	"testing"

	s1ap "codeup.aliyun.com/radionxt/Asn1Codec/gen/go/s1ap"
	"codeup.aliyun.com/radionxt/Asn1Codec/runtime/goruntime"

	"github.com/stretchr/testify/require"
)

// Captured from s1ap.pcap frame 1970 (43 octets, APER).
//     Paging
//
// S1 Application Protocol
//     S1AP-PDU: initiatingMessage (0)
//         initiatingMessage
//             procedureCode: id-Paging (10)
//             criticality: ignore (1)
//             value
//                 Paging
//                     protocolIEs: 4 items
//                         Item 0: id-UEIdentityIndexValue
//                             ProtocolIE-Field
//                                 id: id-UEIdentityIndexValue (80)
//                                 criticality: ignore (1)
//                                 value
//                                     UEIdentityIndexValue: 80c0 [bit length 10, 6 LSB pad bits, 1000 0000  11.. .... decimal value 515]
//                         Item 1: id-UEPagingID
//                             ProtocolIE-Field
//                                 id: id-UEPagingID (43)
//                                 criticality: ignore (1)
//                                 value
//                                     UEPagingID: s-TMSI (0)
//                                         s-TMSI
//                                             mMEC: 1 (0x01)
//                                             m-TMSI: 12019 (0x00002ef3)
//                         Item 2: id-CNDomain
//                             ProtocolIE-Field
//                                 id: id-CNDomain (109)
//                                 criticality: ignore (1)
//                                 value
//                                     CNDomain: ps (0)
//                         Item 3: id-TAIList
//                             ProtocolIE-Field
//                                 id: id-TAIList (46)
//                                 criticality: ignore (1)
//                                 value
//                                     TAIList: 1 item
//                                         Item 0: id-TAIItem
//                                             ProtocolIE-SingleContainer
//                                                 id: id-TAIItem (47)
//                                                 criticality: ignore (1)
//                                                 value
//                                                     TAIItem
//                                                         tAI
//                                                             pLMNidentity: 64f011
//                                                             Mobile Country Code (MCC): China (460)
//                                                             Mobile Network Code (MNC): Unknown (11)
//                                                             tAC: 82 (0x0052)

func TestS1apPagingDecodeEncode(t *testing.T) {
	input := []byte{
		0x0, 0xa, 0x40, 0x27, 0x0, 0x0, 0x4, 0x0, 0x50, 0x40, 0x2, 0x80,
		0xc0, 0x0, 0x2b, 0x40, 0x6, 0x0, 0x10, 0x0, 0x0, 0x2e, 0xf3, 0x0,
		0x6d, 0x40, 0x1, 0x0, 0x0, 0x2e, 0x40, 0xb, 0x0, 0x0, 0x2f, 0x40,
		0x6, 0x0, 0x64, 0xf0, 0x11, 0x0, 0x52}

	// decode
	buf1 := goruntime.NewBitBufferFromBytes(input, goruntime.APER)
	var decoded s1ap.S1AP_PDU
	require.NoError(t, decoded.Decode(buf1))
	require.Equal(t, s1ap.ProcedureCode(s1ap.ProcedureCode_id_Paging), decoded.InitiatingMessage.ProcedureCode)
	require.Equal(t, s1ap.CriticalityIgnore, decoded.InitiatingMessage.Criticality)
	require.Equal(t, s1ap.InitiatingMessageValuePresentPaging, decoded.InitiatingMessage.Value.Present)
	require.NotNil(t, decoded.InitiatingMessage.Value.Paging)
	require.NotEmpty(t, decoded.InitiatingMessage.Value.Paging.ProtocolIEs)

	expectedJson := `{
  "Present": 1,
  "InitiatingMessage": {
    "ProcedureCode": 10,
    "Criticality": 1,
    "Value": {
      "Present": 11,
      "Paging": {
        "ProtocolIEs": [
          {
            "Id": 80,
            "Criticality": 1,
            "Value": {
              "UEIdentityIndexValue": {
                "Data": "gMA=",
                "BitLen": 10
              }
            }
          },
          {
            "Id": 43,
            "Criticality": 1,
            "Value": {
              "Present": 1,
              "UEPagingID": {
                "Present": 1,
                "S_TMSI": {
                  "MMEC": "AQ==",
                  "M_TMSI": "AAAu8w=="
                }
              }
            }
          },
          {
            "Id": 109,
            "Criticality": 1,
            "Value": {
              "Present": 3,
              "CNDomain": 0
            }
          },
          {
            "Id": 46,
            "Criticality": 1,
            "Value": {
              "Present": 4,
              "TAIList": [
                {
                  "Id": 47,
                  "Criticality": 1,
                  "Value": {
                    "TAIItem": {
                      "TAI": {
                        "PLMNidentity": "ZPAR",
                        "TAC": "AFI="
                      }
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
