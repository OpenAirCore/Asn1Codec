package ngap

import (
	ngap "codeup.aliyun.com/radionxt/Asn1Codec/gen/go/ngap"
	"codeup.aliyun.com/radionxt/Asn1Codec/runtime/goruntime"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
)

// NG Application Protocol (InitialContextSetupResponse)
//     NGAP-PDU: successfulOutcome (1)
//         successfulOutcome
//             procedureCode: id-InitialContextSetup (14)
//             criticality: reject (0)
//             value
//                 InitialContextSetupResponse
//                     protocolIEs: 3 items
//                         Item 0: id-AMF-UE-NGAP-ID
//                             ProtocolIE-Field
//                                 id: id-AMF-UE-NGAP-ID (10)
//                                 criticality: ignore (1)
//                                 value
//                                     AMF-UE-NGAP-ID: 29074
//                         Item 1: id-RAN-UE-NGAP-ID
//                             ProtocolIE-Field
//                                 id: id-RAN-UE-NGAP-ID (85)
//                                 criticality: ignore (1)
//                                 value
//                                     RAN-UE-NGAP-ID: 453
//                         Item 2: id-PDUSessionResourceSetupListCxtRes
//                             ProtocolIE-Field
//                                 id: id-PDUSessionResourceSetupListCxtRes (72)
//                                 criticality: ignore (1)
//                                 value
//                                     PDUSessionResourceSetupListCxtRes: 1 item
//                                         Item 0
//                                             PDUSessionResourceSetupItemCxtRes
//                                                 pDUSessionID: 1
//                                                 pDUSessionResourceSetupResponseTransfer: 0003e0c0a85868000001cf0001
//                                                     PDUSessionResourceSetupResponseTransfer
//                                                         dLQosFlowPerTNLInformation
//                                                             uPTransportLayerInformation: gTPTunnel (0)
//                                                                 gTPTunnel
//                                                                     transportLayerAddress: c0a85868 [bit length 32, 1100 0000  1010 1000  0101 1000  0110 1000 decimal value 3232258152]
//                                                                         TransportLayerAddress (IPv4): 192.168.88.104
//                                                                     gTP-TEID: 000001cf
//                                                             associatedQosFlowList: 1 item
//                                                                 Item 0
//                                                                     AssociatedQosFlowItem
//                                                                         qosFlowIdentifier: 1

func TestNgapInitialContextSetupResponseDecodeEncode(t *testing.T) {
	input := []byte{0x20, 0xe, 0x0, 0x26, 0x0, 0x0, 0x3, 0x0, 0xa, 0x40, 0x3, 0x20, 0x71, 0x92, 0x0, 0x55, 0x40, 0x3, 0x40, 0x1, 0xc5, 0x0, 0x48, 0x40, 0x11, 0x0, 0x0, 0x1,
		0xd, 0x0, 0x3, 0xe0, 0xc0, 0xa8, 0x58, 0x68, 0x0, 0x0, 0x1, 0xcf, 0x0, 0x1}
	// decode
	buf1 := goruntime.NewBitBufferFromBytes(input, goruntime.APER)
	var decoded ngap.NGAP_PDU
	require.NoError(t, decoded.Decode(buf1))
	require.Equal(t, ngap.ProcedureCode(ngap.ProcedureCode_id_InitialContextSetup), decoded.SuccessfulOutcome.ProcedureCode)
	require.Equal(t, ngap.CriticalityReject, decoded.SuccessfulOutcome.Criticality)
	require.Equal(t, ngap.SuccessfulOutcomeValuePresentInitialContextSetupResponse, decoded.SuccessfulOutcome.Value.Present)
	require.NotNil(t, decoded.SuccessfulOutcome.Value.InitialContextSetupResponse)
	require.NotEmpty(t, decoded.SuccessfulOutcome.Value.InitialContextSetupResponse.ProtocolIEs)

	expectedJson := `{
  "Present": 2,
  "SuccessfulOutcome": {
    "ProcedureCode": 14,
    "Value": {
      "Present": 10,
      "InitialContextSetupResponse": {
        "ProtocolIEs": [
          {
            "Id": 10,
            "Criticality": 1,
            "Value": {
              "AMF_UE_NGAP_ID": 29074
            }
          },
          {
            "Id": 85,
            "Criticality": 1,
            "Value": {
              "Present": 1,
              "RAN_UE_NGAP_ID": 453
            }
          },
          {
            "Id": 72,
            "Criticality": 1,
            "Value": {
              "Present": 2,
              "PDUSessionResourceSetupListCxtRes": [
                {
                  "PDUSessionID": 1,
                  "PDUSessionResourceSetupResponseTransfer": {
                    "DLQosFlowPerTNLInformation": {
                      "UPTransportLayerInformation": {
                        "Present": 1,
                        "GTPTunnel": {
                          "TransportLayerAddress": {
                            "Data": "wKhYaA==",
                            "BitLen": 32
                          },
                          "GTP_TEID": "AAABzw=="
                        }
                      },
                      "AssociatedQosFlowList": [
                        {
                          "QosFlowIdentifier": 1
                        }
                      ]
                    },
                    "SecurityResult": {}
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
