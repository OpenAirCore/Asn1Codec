package ngap

import (
	ngap "codeup.aliyun.com/radionxt/Asn1Codec/gen/go/ngap"
	"codeup.aliyun.com/radionxt/Asn1Codec/runtime/goruntime"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
)

// NG Application Protocol (HandoverRequestAcknowledge)
//     NGAP-PDU: successfulOutcome (1)
//         successfulOutcome
//             procedureCode: id-HandoverResourceAllocation (13)
//             criticality: reject (0)
//             value
//                 HandoverRequestAcknowledge
//                     protocolIEs: 4 items
//                         Item 0: id-AMF-UE-NGAP-ID
//                             ProtocolIE-Field
//                                 id: id-AMF-UE-NGAP-ID (10)
//                                 criticality: ignore (1)
//                                 value
//                                     AMF-UE-NGAP-ID: 29072
//                         Item 1: id-RAN-UE-NGAP-ID
//                             ProtocolIE-Field
//                                 id: id-RAN-UE-NGAP-ID (85)
//                                 criticality: ignore (1)
//                                 value
//                                     RAN-UE-NGAP-ID: 362
//                         Item 2: id-PDUSessionResourceAdmittedList
//                             ProtocolIE-Field
//                                 id: id-PDUSessionResourceAdmittedList (53)
//                                 criticality: ignore (1)
//                                 value
//                                     PDUSessionResourceAdmittedList: 1 item
//                                         Item 0
//                                             PDUSessionResourceAdmittedItem
//                                                 pDUSessionID: 1
//                                                 handoverRequestAcknowledgeTransfer: 0007c0c0a8586c0000012a0001
//                                                     HandoverRequestAcknowledgeTransfer
//                                                         dL-NGU-UP-TNLInformation: gTPTunnel (0)
//                                                             gTPTunnel
//                                                                 transportLayerAddress: c0a8586c [bit length 32, 1100 0000  1010 1000  0101 1000  0110 1100 decimal value 3232258156]
//                                                                     TransportLayerAddress (IPv4): 192.168.88.108
//                                                                 gTP-TEID: 0000012a
//                                                         qosFlowSetupResponseList: 1 item
//                                                             Item 0
//                                                                 QosFlowItemWithDataForwarding
//                                                                     qosFlowIdentifier: 1
//                         Item 3: id-TargetToSource-TransparentContainer
//                             ProtocolIE-Field
//                                 id: id-TargetToSource-TransparentContainer (106)
//                                 criticality: reject (0)
//                                 value
//                                     TargetToSource-TransparentContainer […]: 00819f0819c155682206d00d00106f5d83c0c0300d02220000000d081835c04f001117aeca01061e800f091117aeca01061e800f1c031c15fd0020cd5200f80304d07a40020da4b77196ad26ce8009a4d8b40000142346e61afe80dc1008000088a0
//                                         TargetNGRANNode-ToSourceNGRANNode-TransparentContainer
//                                             rRCContainer […]: 0819c155682206d00d00106f5d83c0c0300d02220000000d081835c04f001117aeca01061e800f091117aeca01061e800f1c031c15fd0020cd5200f80304d07a40020da4b77196ad26ce8009a4d8b40000142346e61afe80dc1008000088a0001041aa353214436531be1000014

func TestNgapHandoverRequestAcknowledgeDecodeEncode(t *testing.T) {
	input := []byte{0x20, 0xd, 0x0, 0x81, 0xcf, 0x0, 0x0, 0x4, 0x0, 0xa, 0x40, 0x3, 0x20, 0x71, 0x90, 0x0, 0x55, 0x40, 0x3, 0x40, 0x1, 0x6a, 0x0, 0x35, 0x40, 0x11,
		0x0, 0x0, 0x1, 0xd, 0x0, 0x7, 0xc0, 0xc0, 0xa8, 0x58, 0x6c, 0x0, 0x0, 0x1, 0x2a, 0x0, 0x1, 0x0, 0x6a, 0x0, 0x81, 0xa4, 0x81, 0xa2, 0x0, 0x81, 0x9f, 0x8, 0x19,
		0xc1, 0x55, 0x68, 0x22, 0x6, 0xd0, 0xd, 0x0, 0x10, 0x6f, 0x5d, 0x83, 0xc0, 0xc0, 0x30, 0xd, 0x2, 0x22, 0x0, 0x0, 0x0, 0xd, 0x8, 0x18, 0x35, 0xc0, 0x4f, 0x0, 0x11,
		0x17, 0xae, 0xca, 0x1, 0x6, 0x1e, 0x80, 0xf, 0x9, 0x11, 0x17, 0xae, 0xca, 0x1, 0x6, 0x1e, 0x80, 0xf, 0x1c, 0x3, 0x1c, 0x15, 0xfd, 0x0, 0x20, 0xcd, 0x52, 0x0,
		0xf8, 0x3, 0x4, 0xd0, 0x7a, 0x40, 0x2, 0xd, 0xa4, 0xb7, 0x71, 0x96, 0xad, 0x26, 0xce, 0x80, 0x9, 0xa4, 0xd8, 0xb4, 0x0, 0x0, 0x14, 0x23, 0x46, 0xe6, 0x1a, 0xfe,
		0x80, 0xdc, 0x10, 0x8, 0x0, 0x0, 0x88, 0xa0, 0x0, 0x10, 0x41, 0xaa, 0x35, 0x32, 0x14, 0x43, 0x65, 0x31, 0xbe, 0x10, 0x0, 0x1, 0x42, 0x70, 0xe8, 0xdc, 0xc3, 0x3a,
		0x5f, 0x80, 0xe0, 0x7a, 0x6a, 0xb7, 0x12, 0x1f, 0x1, 0x66, 0x24, 0xe9, 0x4, 0x6e, 0x10, 0xdc, 0x31, 0xb8, 0x83, 0x71, 0x46, 0xe3, 0xf5, 0x70, 0x7a, 0xb, 0x0,
		0x84, 0x2a, 0x1, 0xa0, 0x19, 0x37, 0x14, 0xfd, 0xc4, 0x0, 0x1, 0x0, 0x12, 0x4c, 0xc, 0xa8, 0x0, 0x8f, 0xff, 0xff, 0xe0, 0x0, 0x0, 0x18, 0x2, 0xd4, 0x37, 0x8,
		0x42, 0x0, 0x1, 0xf8, 0x16, 0x62, 0x4, 0x4, 0xb2, 0x1, 0x6a, 0x1, 0x6b, 0x2c, 0x80, 0x5a, 0x80, 0x5a, 0xb5, 0x1a, 0x99, 0xa, 0x21, 0xb2, 0x98, 0xdc, 0x41,
		0x23, 0x55, 0x34, 0x88, 0x1c, 0x0, 0x10, 0x40, 0xc2, 0x5, 0xc, 0x1e, 0x9c, 0x40, 0x91, 0x42, 0xc6, 0xd, 0x1c, 0x3c, 0x11, 0x0, 0x89, 0x10, 0x0, 0x8, 0xc5,
		0x2, 0x0, 0x80, 0x88, 0x50, 0x30, 0x10, 0x8, 0xa5, 0x3, 0x1, 0x80, 0x8c, 0x50, 0x30, 0x20, 0x8, 0x85, 0x4, 0x2, 0x80, 0x8a, 0x50, 0x40, 0x30, 0x8, 0xc5,
		0x4, 0x3, 0x80, 0x88, 0x50, 0x50, 0x40, 0x19, 0x4, 0x81, 0x20, 0x64, 0x14, 0x5, 0x1, 0x90, 0x58, 0x16, 0x6, 0x41, 0x80, 0x60, 0x19, 0x6, 0x81, 0xa0, 0x64,
		0x1c, 0x7, 0x1, 0xd0, 0x40, 0x1e, 0x7, 0x41, 0x20, 0x80, 0x20, 0x85, 0x0, 0x8, 0x82, 0x58, 0x0, 0x49, 0xb2, 0x68, 0xc0, 0xb2, 0x64, 0x38, 0x91, 0xa2, 0xb3,
		0xc4, 0xd2, 0x1a, 0x48, 0x22, 0x0, 0x10, 0x76, 0x90, 0x46, 0xe1, 0xd, 0xc3, 0x1b, 0x88, 0x37, 0x14, 0x6e, 0x7f, 0xf5, 0x18, 0xc6, 0x31, 0x8c, 0x4a, 0x17,
		0x0, 0x0, 0x87, 0xbd, 0x38, 0x22, 0x0, 0x31, 0xf7, 0xa0, 0x40, 0xc, 0x22, 0x0, 0x0, 0x6, 0x81, 0x16, 0xcc, 0x1, 0x0, 0xb0, 0x88, 0x0, 0x0, 0x1a, 0x4, 0x5b,
		0x80, 0x4, 0x65, 0x40, 0xc0, 0x31, 0x15, 0x51, 0x50, 0x1, 0x80, 0xc, 0x23, 0xaa, 0x0, 0x7e, 0x21, 0x2d, 0x64, 0x0, 0x4, 0x0, 0x0, 0x0, 0xe, 0xd, 0x80,
		0x7, 0xe4, 0x80, 0x0, 0x0, 0x0, 0x10, 0x4, 0x0, 0x8, 0x6, 0x0, 0x8, 0x2, 0xf0, 0x0, 0x0, 0x8f, 0x10, 0x4, 0x4f, 0xd, 0xff, 0xc7, 0xe0, 0x6c, 0x40, 0x1, 0xc0}
	// decode
	buf1 := goruntime.NewBitBufferFromBytes(input, goruntime.APER)
	var decoded ngap.NGAP_PDU
	require.NoError(t, decoded.Decode(buf1))
	require.Equal(t, ngap.ProcedureCode(ngap.ProcedureCode_id_HandoverResourceAllocation), decoded.SuccessfulOutcome.ProcedureCode)
	require.Equal(t, ngap.CriticalityReject, decoded.SuccessfulOutcome.Criticality)
	require.Equal(t, ngap.SuccessfulOutcomeValuePresentHandoverRequestAcknowledge, decoded.SuccessfulOutcome.Value.Present)
	require.NotNil(t, decoded.SuccessfulOutcome.Value.HandoverRequestAcknowledge)
	require.NotEmpty(t, decoded.SuccessfulOutcome.Value.HandoverRequestAcknowledge.ProtocolIEs)

	expectedJson := `{
  "Present": 2,
  "SuccessfulOutcome": {
    "ProcedureCode": 13,
    "Value": {
      "Present": 9,
      "HandoverRequestAcknowledge": {
        "ProtocolIEs": [
          {
            "Id": 10,
            "Criticality": 1,
            "Value": {
              "AMF_UE_NGAP_ID": 29072
            }
          },
          {
            "Id": 85,
            "Criticality": 1,
            "Value": {
              "Present": 1,
              "RAN_UE_NGAP_ID": 362
            }
          },
          {
            "Id": 53,
            "Criticality": 1,
            "Value": {
              "Present": 2,
              "PDUSessionResourceAdmittedList": [
                {
                  "PDUSessionID": 1,
                  "HandoverRequestAcknowledgeTransfer": {
                    "DL_NGU_UP_TNLInformation": {
                      "Present": 1,
                      "GTPTunnel": {
                        "TransportLayerAddress": {
                          "Data": "wKhYbA==",
                          "BitLen": 32
                        },
                        "GTP_TEID": "AAABKg=="
                      }
                    },
                    "DLForwardingUP_TNLInformation": {},
                    "SecurityResult": {},
                    "QosFlowSetupResponseList": [
                      {
                        "QosFlowIdentifier": 1
                      }
                    ]
                  }
                }
              ]
            }
          },
          {
            "Id": 106,
            "Value": {
              "Present": 4,
              "TargetToSource_TransparentContainer": "AIGfCBnBVWgiBtANABBvXYPAwDANAiIAAAANCBg1wE8AEReuygEGHoAPCREXrsoBBh6ADxwDHBX9ACDNUgD4AwTQekACDaS3cZatJs6ACaTYtAAAFCNG5hr+gNwQCAAAiKAAEEGqNTIUQ2UxvhAAAUJw6NzDOl+A4HpqtxIfAWYk6QRuENwxuINxRuP1cHoLAIQqAaAZNxT9xAABABJMDKgAj///4AAAGALUNwhCAAH4FmIEBLIBagFrLIBagFq1GpkKIbKY3EEjVTSIHAAQQMIFDB6cQJFCxg0cPBEAiRAACMUCAICIUDAQCKUDAYCMUDAgCIUEAoCKUEAwCMUEA4CIUFBAGQSBIGQUBQGQWBYGQYBgGQaBoGQcBwHQQB4HQSCAIIUACIJYAEmyaMCyZDiRorPE0hpIIgAQdpBG4Q3DG4g3FG5/9RjGMYxKFwAAh704IgAx96BADCIAAAaBFswBALCIAAAaBFuABGVAwDEVUVABgAwjqgB+IS1kAAQAAAAODYAH5IAAAAAQBAAIBgAIAvAAAI8QBE8N/8fgbEABwA=="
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
