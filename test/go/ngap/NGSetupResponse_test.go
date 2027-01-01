package ngap

import (
	ngap "codeup.aliyun.com/radionxt/Asn1Codec/gen/go/ngap"
	"codeup.aliyun.com/radionxt/Asn1Codec/runtime/goruntime"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
)

// NG Application Protocol (NGSetupResponse)
//     NGAP-PDU: successfulOutcome (1)
//         successfulOutcome
//             procedureCode: id-NGSetup (21)
//             criticality: reject (0)
//             value
//                 NGSetupResponse
//                     protocolIEs: 4 items
//                         Item 0: id-AMFName
//                             ProtocolIE-Field
//                                 id: id-AMFName (1)
//                                 criticality: reject (0)
//                                 value
//                                     AMFName: AMF
//                         Item 1: id-ServedGUAMIList
//                             ProtocolIE-Field
//                                 id: id-ServedGUAMIList (96)
//                                 criticality: reject (0)
//                                 value
//                                     ServedGUAMIList: 1 item
//                                         Item 0
//                                             ServedGUAMIItem
//                                                 gUAMI
//                                                     pLMNIdentity: 64f000
//                                                         Mobile Country Code (MCC): China (460)
//                                                         Mobile Network Code (MNC): China Mobile (00)
//                                                     aMFRegionID: ca [bit length 8, 1100 1010 decimal value 202]
//                                                     aMFSetID: fe00 [bit length 10, 6 LSB pad bits, 1111 1110  00.. .... decimal value 1016]
//                                                     aMFPointer: 00 [bit length 6, 2 LSB pad bits, 0000 00.. decimal value 0]
//                         Item 2: id-RelativeAMFCapacity
//                             ProtocolIE-Field
//                                 id: id-RelativeAMFCapacity (86)
//                                 criticality: ignore (1)
//                                 value
//                                     RelativeAMFCapacity: 255
//                         Item 3: id-PLMNSupportList
//                             ProtocolIE-Field
//                                 id: id-PLMNSupportList (80)
//                                 criticality: reject (0)
//                                 value
//                                     PLMNSupportList: 1 item
//                                         Item 0
//                                             PLMNSupportItem
//                                                 pLMNIdentity: 64f000
//                                                     Mobile Country Code (MCC): China (460)
//                                                     Mobile Network Code (MNC): China Mobile (00)
//                                                 sliceSupportList: 1 item
//                                                     Item 0
//                                                         SliceSupportItem
//                                                             s-NSSAI
//                                                                 sST: 01
//                                                                 sD: 000001

func TestNgapNGSetupResponseDecodeEncode(t *testing.T) {
	input := []byte{0x20, 0x15, 0x0, 0x2c, 0x0, 0x0, 0x4, 0x0, 0x1, 0x0, 0x5, 0x1, 0x0, 0x41, 0x4d, 0x46, 0x0, 0x60, 0x0, 0x8, 0x0, 0x0, 0x64, 0xf0, 0x0,
		0xca, 0xfe, 0x0, 0x0, 0x56, 0x40, 0x1, 0xff, 0x0, 0x50, 0x0, 0xb, 0x0, 0x64, 0xf0, 0x0, 0x0, 0x0, 0x10, 0x8, 0x0, 0x0, 0x1}

	// decode
	buf1 := goruntime.NewBitBufferFromBytes(input, goruntime.APER)
	var decoded ngap.NGAP_PDU
	require.NoError(t, decoded.Decode(buf1))
	require.Equal(t, ngap.ProcedureCode(ngap.ProcedureCode_id_NGSetup), decoded.SuccessfulOutcome.ProcedureCode)
	require.Equal(t, ngap.CriticalityReject, decoded.SuccessfulOutcome.Criticality)
	require.Equal(t, ngap.SuccessfulOutcomeValuePresentNGSetupResponse, decoded.SuccessfulOutcome.Value.Present)
	require.NotNil(t, decoded.SuccessfulOutcome.Value.NGSetupResponse)
	require.NotEmpty(t, decoded.SuccessfulOutcome.Value.NGSetupResponse.ProtocolIEs)

	expectedJson := `{
  "Present": 2,
  "SuccessfulOutcome": {
    "ProcedureCode": 21,
    "Value": {
      "Present": 15,
      "NGSetupResponse": {
        "ProtocolIEs": [
          {
            "Id": 1,
            "Value": {
              "AMFName": "QU1G"
            }
          },
          {
            "Id": 96,
            "Value": {
              "Present": 1,
              "ServedGUAMIList": [
                {
                  "GUAMI": {
                    "PLMNIdentity": "ZPAA",
                    "AMFRegionID": {
                      "Data": "yg==",
                      "BitLen": 8
                    },
                    "AMFSetID": {
                      "Data": "/gA=",
                      "BitLen": 10
                    },
                    "AMFPointer": {
                      "Data": "AA==",
                      "BitLen": 6
                    }
                  }
                }
              ]
            }
          },
          {
            "Id": 86,
            "Criticality": 1,
            "Value": {
              "Present": 2,
              "RelativeAMFCapacity": 255
            }
          },
          {
            "Id": 80,
            "Value": {
              "Present": 3,
              "PLMNSupportList": [
                {
                  "PLMNIdentity": "ZPAA",
                  "SliceSupportList": [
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
