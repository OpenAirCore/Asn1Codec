package ngap

import (
	"encoding/json"
	"testing"

	ngap "codeup.aliyun.com/radionxt/Asn1Codec/gen/go/ngap"
	"codeup.aliyun.com/radionxt/Asn1Codec/runtime/goruntime"

	"github.com/stretchr/testify/require"
)

// NG Application Protocol (NGSetupRequest)
//     NGAP-PDU: initiatingMessage (0)
//         initiatingMessage
//             procedureCode: id-NGSetup (21)
//             criticality: reject (0)
//             value
//                 NGSetupRequest
//                     protocolIEs: 4 items
//                         Item 0: id-GlobalRANNodeID
//                             ProtocolIE-Field
//                                 id: id-GlobalRANNodeID (27)
//                                 criticality: reject (0)
//                                 value
//                                     GlobalRANNodeID: globalGNB-ID (0)
//                                         globalGNB-ID
//                                             pLMNIdentity: 00f110
//                                                 Mobile Country Code (MCC): Test network (001)
//                                                 Mobile Network Code (MNC): Test network (01)
//                                             gNB-ID: gNB-ID (0)
//                                                 gNB-ID: 0000007c [bit length 32, 0000 0000  0000 0000  0000 0000  0111 1100 decimal value 124]
//                         Item 1: id-RANNodeName
//                             ProtocolIE-Field
//                                 id: id-RANNodeName (82)
//                                 criticality: ignore (1)
//                                 value
//                                     RANNodeName: ZRAN
//                         Item 2: id-SupportedTAList
//                             ProtocolIE-Field
//                                 id: id-SupportedTAList (102)
//                                 criticality: reject (0)
//                                 value
//                                     SupportedTAList: 1 item
//                                         Item 0
//                                             SupportedTAItem
//                                                 tAC: 12594 (0x003132)
//                                                 broadcastPLMNList: 1 item
//                                                     Item 0
//                                                         BroadcastPLMNItem
//                                                             pLMNIdentity: 00f110
//                                                                 Mobile Country Code (MCC): Test network (001)
//                                                                 Mobile Network Code (MNC): Test network (01)
//                                                             tAISliceSupportList: 1 item
//                                                                 Item 0
//                                                                     SliceSupportItem
//                                                                         s-NSSAI
//                                                                             sST: 01
//                                                                             sD: 000001
//                         Item 3: id-DefaultPagingDRX
//                             ProtocolIE-Field
//                                 id: id-DefaultPagingDRX (21)
//                                 criticality: ignore (1)
//                                 value
//                                     PagingDRX: v64 (1)

func TestNgapNGSetupRequestDecodeEncode(t *testing.T) {
	input := []byte{0x0, 0x15, 0x0, 0x33, 0x0, 0x0, 0x4, 0x0, 0x1b, 0x0, 0x9, 0x0, 0x0, 0xf1, 0x10, 0x50, 0x0, 0x0,
		0x0, 0x7c, 0x0, 0x52, 0x40, 0x6, 0x1, 0x80, 0x5a, 0x52, 0x41, 0x4e, 0x0, 0x66, 0x0, 0x10, 0x0, 0x0, 0x0, 0x31,
		0x32, 0x0, 0x0, 0xf1, 0x10, 0x0, 0x0, 0x10, 0x8, 0x0, 0x0, 0x1, 0x0, 0x15, 0x40, 0x1, 0x20}

	// decode
	buf1 := goruntime.NewBitBufferFromBytes(input, goruntime.APER)
	var decoded ngap.NGAP_PDU
	require.NoError(t, decoded.Decode(buf1))
	require.Equal(t, ngap.ProcedureCode(ngap.ProcedureCode_id_NGSetup), decoded.InitiatingMessage.ProcedureCode)
	require.Equal(t, ngap.CriticalityReject, decoded.InitiatingMessage.Criticality)
	require.Equal(t, ngap.InitiatingMessageValuePresentNGSetupRequest, decoded.InitiatingMessage.Value.Present)
	require.NotNil(t, decoded.InitiatingMessage.Value.NGSetupRequest)
	require.NotEmpty(t, decoded.InitiatingMessage.Value.NGSetupRequest.ProtocolIEs)

	expectedJson := `{
  "Present": 1,
  "InitiatingMessage": {
    "ProcedureCode": 21,
    "Value": {
      "Present": 36,
      "NGSetupRequest": {
        "ProtocolIEs": [
          {
            "Id": 27,
            "Value": {
              "GlobalRANNodeID": {
                "Present": 1,
                "GlobalGNB_ID": {
                  "PLMNIdentity": "APEQ",
                  "GNB_ID": {
                    "Present": 1,
                    "GNB_ID": {
                      "Data": "AAAAfA==",
                      "BitLen": 32
                    }
                  }
                }
              }
            }
          },
          {
            "Id": 82,
            "Criticality": 1,
            "Value": {
              "Present": 1,
              "RANNodeName": "WlJBTg=="
            }
          },
          {
            "Id": 102,
            "Value": {
              "Present": 2,
              "SupportedTAList": [
                {
                  "TAC": "ADEy",
                  "BroadcastPLMNList": [
                    {
                      "PLMNIdentity": "APEQ",
                      "TAISliceSupportList": [
                        {
                          "S_NSSAI": {
                            "SST": "AQ==",
                            "SDPresent": true,
                            "SD": "AAAB"
                          }
                        }
                      ]
                    }
                  ]
                }
              ]
            }
          },
          {
            "Id": 21,
            "Criticality": 1,
            "Value": {
              "Present": 3,
              "PagingDRX": 1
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
