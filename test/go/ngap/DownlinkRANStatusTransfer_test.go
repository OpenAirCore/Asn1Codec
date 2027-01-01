package ngap

import (
	ngap "codeup.aliyun.com/radionxt/Asn1Codec/gen/go/ngap"
	"codeup.aliyun.com/radionxt/Asn1Codec/runtime/goruntime"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
)

// NG Application Protocol (DownlinkRANStatusTransfer)
//     NGAP-PDU: initiatingMessage (0)
//         initiatingMessage
//             procedureCode: id-DownlinkRANStatusTransfer (7)
//             criticality: ignore (1)
//             value
//                 DownlinkRANStatusTransfer
//                     protocolIEs: 3 items
//                         Item 0: id-AMF-UE-NGAP-ID
//                             ProtocolIE-Field
//                                 id: id-AMF-UE-NGAP-ID (10)
//                                 criticality: reject (0)
//                                 value
//                                     AMF-UE-NGAP-ID: 309368
//                         Item 1: id-RAN-UE-NGAP-ID
//                             ProtocolIE-Field
//                                 id: id-RAN-UE-NGAP-ID (85)
//                                 criticality: reject (0)
//                                 value
//                                     RAN-UE-NGAP-ID: 124
//                         Item 2: id-RANStatusTransfer-TransparentContainer
//                             ProtocolIE-Field
//                                 id: id-RANStatusTransfer-TransparentContainer (84)
//                                 criticality: reject (0)
//                                 value
//                                     RANStatusTransfer-TransparentContainer
//                                         dRBsSubjectToStatusTransferList: 1 item
//                                             Item 0
//                                                 DRBsSubjectToStatusTransferItem
//                                                     dRB-ID: 1
//                                                     dRBStatusUL: dRBStatusUL18 (1)
//                                                         dRBStatusUL18
//                                                             uL-COUNTValue
//                                                                 pDCP-SN18: 45
//                                                                 hFN-PDCP-SN18: 0
//                                                     dRBStatusDL: dRBStatusDL18 (1)
//                                                         dRBStatusDL18
//                                                             dL-COUNTValue
//                                                                 pDCP-SN18: 0
//                                                                 hFN-PDCP-SN18: 0

func TestNgapDownlinkRANStatusTransferDecodeEncode(t *testing.T) {
	input := []byte{0x0, 0x7, 0x40, 0x1f, 0x0, 0x0, 0x3, 0x0, 0xa, 0x0, 0x4, 0x40, 0x4, 0xb8, 0x78, 0x0, 0x55, 0x0, 0x2, 0x0, 0x7c, 0x0, 0x54, 0x0, 0xa, 0x0, 0x0, 0x80, 0x2d,
		0x0, 0x0, 0x40, 0x0, 0x0, 0x0}

	// decode
	buf1 := goruntime.NewBitBufferFromBytes(input, goruntime.APER)
	var decoded ngap.NGAP_PDU
	require.NoError(t, decoded.Decode(buf1))
	require.Equal(t, ngap.ProcedureCode(ngap.ProcedureCode_id_DownlinkRANStatusTransfer), decoded.InitiatingMessage.ProcedureCode)
	require.Equal(t, ngap.CriticalityIgnore, decoded.InitiatingMessage.Criticality)
	require.Equal(t, ngap.InitiatingMessageValuePresentDownlinkRANStatusTransfer, decoded.InitiatingMessage.Value.Present)
	require.NotNil(t, decoded.InitiatingMessage.Value.DownlinkRANStatusTransfer)
	require.NotEmpty(t, decoded.InitiatingMessage.Value.DownlinkRANStatusTransfer.ProtocolIEs)

	expectedJson := `{
  "Present": 1,
  "InitiatingMessage": {
    "ProcedureCode": 7,
    "Criticality": 1,
    "Value": {
      "Present": 17,
      "DownlinkRANStatusTransfer": {
        "ProtocolIEs": [
          {
            "Id": 10,
            "Value": {
              "AMF_UE_NGAP_ID": 309368
            }
          },
          {
            "Id": 85,
            "Value": {
              "Present": 1,
              "RAN_UE_NGAP_ID": 124
            }
          },
          {
            "Id": 84,
            "Value": {
              "Present": 2,
              "RANStatusTransfer_TransparentContainer": {
                "DRBsSubjectToStatusTransferList": [
                  {
                    "DRB_ID": 1,
                    "DRBStatusUL": {
                      "Present": 2,
                      "DRBStatusUL18": {
                        "UL_COUNTValue": {
                          "PDCP_SN18": 45
                        }
                      }
                    },
                    "DRBStatusDL": {
                      "Present": 2,
                      "DRBStatusDL18": {
                        "DL_COUNTValue": {}
                      }
                    }
                  }
                ]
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
