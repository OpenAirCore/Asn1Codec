package ngap

import (
	ngap "codeup.aliyun.com/radionxt/Asn1Codec/gen/go/ngap"
	"codeup.aliyun.com/radionxt/Asn1Codec/runtime/goruntime"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
)

// NG Application Protocol (HandoverRequired)
//     NGAP-PDU: initiatingMessage (0)
//         initiatingMessage
//             procedureCode: id-HandoverPreparation (12)
//             criticality: reject (0)
//             value
//                 HandoverRequired
//                     protocolIEs: 7 items
//                         Item 0: id-AMF-UE-NGAP-ID
//                             ProtocolIE-Field
//                                 id: id-AMF-UE-NGAP-ID (10)
//                                 criticality: reject (0)
//                                 value
//                                     AMF-UE-NGAP-ID: 29072
//                         Item 1: id-RAN-UE-NGAP-ID
//                             ProtocolIE-Field
//                                 id: id-RAN-UE-NGAP-ID (85)
//                                 criticality: reject (0)
//                                 value
//                                     RAN-UE-NGAP-ID: 362
//                         Item 2: id-HandoverType
//                             ProtocolIE-Field
//                                 id: id-HandoverType (29)
//                                 criticality: reject (0)
//                                 value
//                                     HandoverType: intra5gs (0)
//                         Item 3: id-Cause
//                             ProtocolIE-Field
//                                 id: id-Cause (15)
//                                 criticality: ignore (1)
//                                 value
//                                     Cause: radioNetwork (0)
//                                         radioNetwork: handover-desirable-for-radio-reason (16)
//                         Item 4: id-TargetID
//                             ProtocolIE-Field
//                                 id: id-TargetID (105)
//                                 criticality: reject (0)
//                                 value
//                                     TargetID: targetRANNodeID (0)
//                                         targetRANNodeID
//                                             globalRANNodeID: globalGNB-ID (0)
//                                                 globalGNB-ID
//                                                     pLMNIdentity: 64f002
//                                                         Mobile Country Code (MCC): China (460)
//                                                         Mobile Network Code (MNC): Unknown (20)
//                                                     gNB-ID: gNB-ID (0)
//                                                         gNB-ID: 0001ac [bit length 22, 2 LSB pad bits, 0000 0000  0000 0001  1010 11.. decimal value 107]
//                                             selectedTAI
//                                                 pLMNIdentity: 64f002
//                                                     Mobile Country Code (MCC): China (460)
//                                                     Mobile Network Code (MNC): Unknown (20)
//                                                 tAC: 82 (0x000052)
//                         Item 5: id-PDUSessionResourceListHORqd
//                             ProtocolIE-Field
//                                 id: id-PDUSessionResourceListHORqd (61)
//                                 criticality: reject (0)
//                                 value
//                                     PDUSessionResourceListHORqd: 1 item
//                                         Item 0
//                                             PDUSessionResourceItemHORqd
//                                                 pDUSessionID: 1
//                                                 handoverRequiredTransfer: 00
//                                                     HandoverRequiredTransfer
//                         Item 6: id-SourceToTarget-TransparentContainer
//                             ProtocolIE-Field
//                                 id: id-SourceToTarget-TransparentContainer (101)
//                                 criticality: reject (0)
//                                 value
//                                     SourceToTarget-TransparentContainer […]: 4082ec1c22046b86814e015d3de80c08000b028090400406024c5800260d40c13641873e618f28581c130080c47002a0d89bac1184341020e9008b2d930543439f11c7a067d813e31cf9863ca1607038782e002be003800af8000e407001b2800028
//                                         SourceNGRANNode-ToTargetNGRANNode-TransparentContainer
//                                             rRCContainer […]: 1c22046b86814e015d3de80c08000b028090400406024c5800260d40c13641873e618f28581c130080c47002a0d89bac1184341020e9008b2d930543439f11c7a067d813e31cf9863ca1607038782e002be003800af8000e407001b2800028000000420e2680000000101341406
//                                             pDUSessionResourceInformationList: 1 item
//                                                 Item 0
//                                                     PDUSessionResourceInformationItem
//                                                         pDUSessionID: 1
//                                                         qosFlowInformationList: 1 item
//                                                             Item 0
//                                                                 QosFlowInformationItem
//                                                                     qosFlowIdentifier: 1
//                                                         dRBsToQosFlowsMappingList: 1 item
//                                                             Item 0
//                                                                 DRBsToQosFlowsMappingItem
//                                                                     dRB-ID: 1
//                                                                     associatedQosFlowList: 1 item
//                                                                         Item 0
//                                                                             AssociatedQosFlowItem
//                                                                                 qosFlowIdentifier: 1
//                                             targetCell-ID: nR-CGI (0)
//                                                 nR-CGI
//                                                     pLMNIdentity: 64f002
//                                                         Mobile Country Code (MCC): China (460)
//                                                         Mobile Network Code (MNC): Unknown (20)
//                                                     0000 0000 0000 0001 1010 1100 0000 0000 0001 .... = nRCellIdentity: 0x0001ac001
//                                             uEHistoryInformation: 15 items
//                                                 Item 0
//                                                     LastVisitedCellItem
//                                                         lastVisitedCellInformation: nGRANCell (0)
//                                                             nGRANCell
//                                                                 globalCellID: nR-CGI (0)
//                                                                     nR-CGI
//                                                                         pLMNIdentity: 64f002
//                                                                             Mobile Country Code (MCC): China (460)
//                                                                             Mobile Network Code (MNC): Unknown (20)
//                                                                         0000 0000 0000 0001 1011 0000 0000 0000 0001 .... = nRCellIdentity: 0x0001b0001
//                                                                 cellType
//                                                                     cellSize: medium (2)
//                                                                 timeUEStayedInCell: 6s
//                                                 Item 1
//                                                     LastVisitedCellItem
//                                                         lastVisitedCellInformation: nGRANCell (0)
//                                                             nGRANCell
//                                                                 globalCellID: nR-CGI (0)
//                                                                     nR-CGI
//                                                                         pLMNIdentity: 64f002
//                                                                             Mobile Country Code (MCC): China (460)
//                                                                             Mobile Network Code (MNC): Unknown (20)
//                                                                         0000 0000 0000 0001 1010 1100 0000 0000 0001 .... = nRCellIdentity: 0x0001ac001
//                                                                 cellType
//                                                                     cellSize: medium (2)
//                                                                 timeUEStayedInCell: 7s
//                                                 Item 2
//                                                     LastVisitedCellItem
//                                                         lastVisitedCellInformation: nGRANCell (0)
//                                                             nGRANCell
//                                                                 globalCellID: nR-CGI (0)
//                                                                     nR-CGI
//                                                                         pLMNIdentity: 64f002
//                                                                             Mobile Country Code (MCC): China (460)
//                                                                             Mobile Network Code (MNC): Unknown (20)
//                                                                         0000 0000 0000 0001 1010 0000 0000 0000 0001 .... = nRCellIdentity: 0x0001a0001
//                                                                 cellType
//                                                                     cellSize: medium (2)
//                                                                 timeUEStayedInCell: 5s
//                                                 Item 3
//                                                     LastVisitedCellItem
//                                                         lastVisitedCellInformation: nGRANCell (0)
//                                                             nGRANCell
//                                                                 globalCellID: nR-CGI (0)
//                                                                     nR-CGI
//                                                                         pLMNIdentity: 64f002
//                                                                             Mobile Country Code (MCC): China (460)
//                                                                             Mobile Network Code (MNC): Unknown (20)
//                                                                         0000 0000 0000 0001 1010 1100 0000 0000 0001 .... = nRCellIdentity: 0x0001ac001
//                                                                 cellType
//                                                                     cellSize: medium (2)
//                                                                 timeUEStayedInCell: 29s
//                                                 Item 4
//                                                     LastVisitedCellItem
//                                                         lastVisitedCellInformation: nGRANCell (0)
//                                                             nGRANCell
//                                                                 globalCellID: nR-CGI (0)
//                                                                     nR-CGI
//                                                                         pLMNIdentity: 64f002
//                                                                             Mobile Country Code (MCC): China (460)
//                                                                             Mobile Network Code (MNC): Unknown (20)
//                                                                         0000 0000 0000 0001 1011 0000 0000 0000 0001 .... = nRCellIdentity: 0x0001b0001
//                                                                 cellType
//                                                                     cellSize: medium (2)
//                                                                 timeUEStayedInCell: 23s
//                                                 Item 5
//                                                     LastVisitedCellItem
//                                                         lastVisitedCellInformation: nGRANCell (0)
//                                                             nGRANCell
//                                                                 globalCellID: nR-CGI (0)
//                                                                     nR-CGI
//                                                                         pLMNIdentity: 64f002
//                                                                             Mobile Country Code (MCC): China (460)
//                                                                             Mobile Network Code (MNC): Unknown (20)
//                                                                         0000 0000 0000 0001 1001 0100 0000 0000 0001 .... = nRCellIdentity: 0x000194001
//                                                                 cellType
//                                                                     cellSize: medium (2)
//                                                                 timeUEStayedInCell: 3s
//                                                 Item 6
//                                                     LastVisitedCellItem
//                                                         lastVisitedCellInformation: nGRANCell (0)
//                                                             nGRANCell
//                                                                 globalCellID: nR-CGI (0)
//                                                                     nR-CGI
//                                                                         pLMNIdentity: 64f002
//                                                                             Mobile Country Code (MCC): China (460)
//                                                                             Mobile Network Code (MNC): Unknown (20)
//                                                                         0000 0000 0000 0001 1011 0000 0000 0000 0001 .... = nRCellIdentity: 0x0001b0001
//                                                                 cellType
//                                                                     cellSize: medium (2)
//                                                                 timeUEStayedInCell: 8s
//                                                 Item 7
//                                                     LastVisitedCellItem
//                                                         lastVisitedCellInformation: nGRANCell (0)
//                                                             nGRANCell
//                                                                 globalCellID: nR-CGI (0)
//                                                                     nR-CGI
//                                                                         pLMNIdentity: 64f002
//                                                                             Mobile Country Code (MCC): China (460)
//                                                                             Mobile Network Code (MNC): Unknown (20)
//                                                                         0000 0000 0000 0001 1001 0100 0000 0000 0001 .... = nRCellIdentity: 0x000194001
//                                                                 cellType
//                                                                     cellSize: medium (2)
//                                                                 timeUEStayedInCell: 11s
//                                                 Item 8
//                                                     LastVisitedCellItem
//                                                         lastVisitedCellInformation: nGRANCell (0)
//                                                             nGRANCell
//                                                                 globalCellID: nR-CGI (0)
//                                                                     nR-CGI
//                                                                         pLMNIdentity: 64f002
//                                                                             Mobile Country Code (MCC): China (460)
//                                                                             Mobile Network Code (MNC): Unknown (20)
//                                                                         0000 0000 0000 0001 1011 0000 0000 0000 0001 .... = nRCellIdentity: 0x0001b0001
//                                                                 cellType
//                                                                     cellSize: medium (2)
//                                                                 timeUEStayedInCell: 3s
//                                                 Item 9
//                                                     LastVisitedCellItem
//                                                         lastVisitedCellInformation: nGRANCell (0)
//                                                             nGRANCell
//                                                                 globalCellID: nR-CGI (0)
//                                                                     nR-CGI
//                                                                         pLMNIdentity: 64f002
//                                                                             Mobile Country Code (MCC): China (460)
//                                                                             Mobile Network Code (MNC): Unknown (20)
//                                                                         0000 0000 0000 0001 1001 0100 0000 0000 0001 .... = nRCellIdentity: 0x000194001
//                                                                 cellType
//                                                                     cellSize: medium (2)
//                                                                 timeUEStayedInCell: 151s
//                                                 Item 10
//                                                     LastVisitedCellItem
//                                                         lastVisitedCellInformation: nGRANCell (0)
//                                                             nGRANCell
//                                                                 globalCellID: nR-CGI (0)
//                                                                     nR-CGI
//                                                                         pLMNIdentity: 64f002
//                                                                             Mobile Country Code (MCC): China (460)
//                                                                             Mobile Network Code (MNC): Unknown (20)
//                                                                         0000 0000 0000 0001 1011 0000 0000 0000 0001 .... = nRCellIdentity: 0x0001b0001
//                                                                 cellType
//                                                                     cellSize: medium (2)
//                                                                 timeUEStayedInCell: 3s
//                                                 Item 11
//                                                     LastVisitedCellItem
//                                                         lastVisitedCellInformation: nGRANCell (0)
//                                                             nGRANCell
//                                                                 globalCellID: nR-CGI (0)
//                                                                     nR-CGI
//                                                                         pLMNIdentity: 64f002
//                                                                             Mobile Country Code (MCC): China (460)
//                                                                             Mobile Network Code (MNC): Unknown (20)
//                                                                         0000 0000 0000 0001 1001 0100 0000 0000 0001 .... = nRCellIdentity: 0x000194001
//                                                                 cellType
//                                                                     cellSize: medium (2)
//                                                                 timeUEStayedInCell: 19s
//                                                 Item 12
//                                                     LastVisitedCellItem
//                                                         lastVisitedCellInformation: nGRANCell (0)
//                                                             nGRANCell
//                                                                 globalCellID: nR-CGI (0)
//                                                                     nR-CGI
//                                                                         pLMNIdentity: 64f002
//                                                                             Mobile Country Code (MCC): China (460)
//                                                                             Mobile Network Code (MNC): Unknown (20)
//                                                                         0000 0000 0000 0001 1011 0000 0000 0000 0001 .... = nRCellIdentity: 0x0001b0001
//                                                                 cellType
//                                                                     cellSize: medium (2)
//                                                                 timeUEStayedInCell: 1s
//                                                 Item 13
//                                                     LastVisitedCellItem
//                                                         lastVisitedCellInformation: nGRANCell (0)
//                                                             nGRANCell
//                                                                 globalCellID: nR-CGI (0)
//                                                                     nR-CGI
//                                                                         pLMNIdentity: 64f002
//                                                                             Mobile Country Code (MCC): China (460)
//                                                                             Mobile Network Code (MNC): Unknown (20)
//                                                                         0000 0000 0000 0001 1010 1100 0000 0000 0001 .... = nRCellIdentity: 0x0001ac001
//                                                                 cellType
//                                                                     cellSize: medium (2)
//                                                                 timeUEStayedInCell: 1s
//                                                 Item 14
//                                                     LastVisitedCellItem
//                                                         lastVisitedCellInformation: nGRANCell (0)
//                                                             nGRANCell
//                                                                 globalCellID: nR-CGI (0)
//                                                                     nR-CGI
//                                                                         pLMNIdentity: 64f002
//                                                                             Mobile Country Code (MCC): China (460)
//                                                                             Mobile Network Code (MNC): Unknown (20)
//                                                                         0000 0000 0000 0001 1011 0000 0000 0000 0001 .... = nRCellIdentity: 0x0001b0001
//                                                                 cellType
//                                                                     cellSize: medium (2)
//                                                                 timeUEStayedInCell: 26s

func TestNgapHandoverRequiredDecodeEncode(t *testing.T) {
	input := []byte{0x0, 0xc, 0x0, 0x84, 0x2, 0x0, 0x0, 0x7, 0x0, 0xa, 0x0, 0x3, 0x20, 0x71, 0x90, 0x0, 0x55, 0x0, 0x3, 0x40, 0x1, 0x6a, 0x0, 0x1d, 0x0, 0x1, 0x0, 0x0,
		0xf, 0x40, 0x2, 0x4, 0x0, 0x0, 0x69, 0x0, 0xe, 0x0, 0x64, 0xf0, 0x2, 0x0, 0x0, 0x1, 0xac, 0x64, 0xf0, 0x2, 0x0, 0x0, 0x52, 0x0, 0x3d, 0x0, 0x5, 0x0, 0x0, 0x1,
		0x1, 0x0, 0x0, 0x65, 0x0, 0x83, 0xc6, 0x83, 0xc4, 0x40, 0x82, 0xec, 0x1c, 0x22, 0x4, 0x6b, 0x86, 0x81, 0x4e, 0x1, 0x5d, 0x3d, 0xe8, 0xc, 0x8, 0x0, 0xb, 0x2,
		0x80, 0x90, 0x40, 0x4, 0x6, 0x2, 0x4c, 0x58, 0x0, 0x26, 0xd, 0x40, 0xc1, 0x36, 0x41, 0x87, 0x3e, 0x61, 0x8f, 0x28, 0x58, 0x1c, 0x13, 0x0, 0x80, 0xc4, 0x70,
		0x2, 0xa0, 0xd8, 0x9b, 0xac, 0x11, 0x84, 0x34, 0x10, 0x20, 0xe9, 0x0, 0x8b, 0x2d, 0x93, 0x5, 0x43, 0x43, 0x9f, 0x11, 0xc7, 0xa0, 0x67, 0xd8, 0x13, 0xe3, 0x1c,
		0xf9, 0x86, 0x3c, 0xa1, 0x60, 0x70, 0x38, 0x78, 0x2e, 0x0, 0x2b, 0xe0, 0x3, 0x80, 0xa, 0xf8, 0x0, 0xe, 0x40, 0x70, 0x1, 0xb2, 0x80, 0x0, 0x28, 0x0, 0x0, 0x0,
		0x42, 0xe, 0x26, 0x80, 0x0, 0x0, 0x0, 0x10, 0x13, 0x41, 0x40, 0x68, 0x6, 0x4, 0x4d, 0x8e, 0x7c, 0x3f, 0x40, 0xa0, 0xe, 0x4, 0x3, 0x0, 0xc0, 0x60, 0xa, 0x80, 0xc0,
		0x0, 0xc0, 0x7c, 0x8, 0x0, 0x40, 0x0, 0x0, 0x0, 0x20, 0x0, 0x0, 0x40, 0x10, 0x0, 0x0, 0x40, 0x8, 0x0, 0x0, 0x30, 0x4, 0x0, 0x0, 0x20, 0x2, 0x0, 0x0, 0x14, 0x1,
		0x0, 0x0, 0xc, 0x0, 0x80, 0x0, 0x7, 0x0, 0x40, 0x0, 0x4, 0x1, 0xc, 0xa9, 0xbc, 0xa9, 0xac, 0x99, 0xac, 0x8d, 0xac, 0x14, 0xac, 0xc, 0xac, 0xd, 0xac, 0x15, 0xac,
		0x19, 0xa0, 0x40, 0x20, 0x0, 0x1, 0x2c, 0xa4, 0xa0, 0x80, 0x0, 0xc, 0xb2, 0x92, 0x82, 0x0, 0x0, 0x52, 0xca, 0x48, 0x8, 0x0, 0x1, 0xcb, 0x29, 0x20, 0x20, 0x0, 0x9,
		0x2c, 0xa4, 0x80, 0x80, 0x0, 0x2c, 0xb2, 0x92, 0x2, 0x0, 0x0, 0xd2, 0xca, 0x48, 0x8, 0x0, 0x3, 0xcb, 0x29, 0x20, 0x20, 0x0, 0x11, 0x2c, 0xa4, 0x80, 0x42, 0x95,
		0x55, 0xd2, 0xaa, 0xaa, 0x4d, 0x15, 0x48, 0xe2, 0xa8, 0x2c, 0x55, 0x3, 0x8a, 0xa0, 0xd1, 0x54, 0xaa, 0x2e, 0x95, 0x45, 0x1, 0xc, 0x80, 0x41, 0x0, 0x80, 0x40,
		0x20, 0x30, 0x18, 0xc, 0x6, 0x3, 0x0, 0x0, 0x0, 0x2, 0x0, 0x80, 0x10, 0x52, 0x5, 0x1, 0x3, 0x7a, 0x2a, 0xad, 0x4, 0x40, 0xda, 0x1, 0xa0, 0x2, 0xd, 0xeb, 0xb0,
		0x78, 0x18, 0x6, 0x1, 0xa0, 0x42, 0xb8, 0x0, 0x7, 0x88, 0x2, 0x6c, 0xe8, 0xa, 0x1, 0x8a, 0x5, 0x81, 0xa3, 0x70, 0xf8, 0x47, 0x95, 0xc6, 0x10, 0x0, 0x0, 0x5,
		0xc8, 0x88, 0x29, 0x4, 0x47, 0x1, 0x0, 0x0, 0x0, 0x0, 0xd0, 0x0, 0x3, 0x0, 0xc0, 0x40, 0x40, 0xc1, 0xae, 0x2, 0x78, 0x0, 0x88, 0xbd, 0x76, 0x50, 0x8, 0x30,
		0xf4, 0x0, 0x78, 0x48, 0x88, 0xbd, 0x76, 0x50, 0x8, 0x30, 0xf4, 0x0, 0x78, 0xe0, 0x18, 0xe0, 0xaf, 0xe8, 0x1, 0x6, 0x6a, 0x90, 0x7, 0xc0, 0x18, 0x26, 0x83,
		0xd2, 0x0, 0x10, 0x6d, 0x25, 0xbb, 0x8c, 0xb5, 0x69, 0x36, 0x74, 0x0, 0x4d, 0x26, 0xc5, 0xa0, 0x0, 0x0, 0xa1, 0x1a, 0x37, 0x30, 0xd7, 0xf4, 0x6, 0xe0, 0x80,
		0x40, 0x0, 0x4, 0x45, 0x0, 0x0, 0x82, 0xd, 0x51, 0xa9, 0x90, 0xa2, 0x1b, 0x29, 0x8d, 0xf0, 0x80, 0x0, 0xa, 0x13, 0x87, 0x46, 0xe6, 0x19, 0xd2, 0xfc, 0x7, 0x3,
		0xd3, 0x55, 0xb8, 0x90, 0xf8, 0xb, 0x31, 0x27, 0x48, 0x23, 0x70, 0x86, 0xe1, 0x8d, 0xc4, 0x1b, 0x8a, 0x37, 0x1f, 0xab, 0x83, 0xd0, 0x58, 0x4, 0x21, 0x50, 0xd,
		0x0, 0xc9, 0xb8, 0xa7, 0xee, 0x20, 0x0, 0x8, 0x0, 0x92, 0x60, 0x65, 0x40, 0x4, 0x7f, 0xff, 0xff, 0x0, 0x0, 0x0, 0xc0, 0x16, 0xa1, 0xb8, 0x42, 0x10, 0x0, 0xf,
		0xc0, 0xb3, 0x10, 0x20, 0x25, 0x90, 0xb, 0x50, 0xb, 0x59, 0x64, 0x2, 0xd4, 0x2, 0xd5, 0xa8, 0xd4, 0xc8, 0x51, 0xd, 0x94, 0xc6, 0xe2, 0x9, 0x1a, 0xa9, 0xa4,
		0x40, 0xe0, 0x0, 0x82, 0x6, 0x10, 0x28, 0x60, 0xf4, 0xe2, 0x4, 0x8a, 0x16, 0x30, 0x68, 0xe1, 0xe0, 0x88, 0x4, 0x48, 0x80, 0x0, 0x46, 0x28, 0x10, 0x4, 0x4,
		0x42, 0x81, 0x80, 0x80, 0x45, 0x28, 0x18, 0xc, 0x4, 0x62, 0x81, 0x81, 0x0, 0x44, 0x28, 0x20, 0x14, 0x4, 0x52, 0x82, 0x1, 0x80, 0x46, 0x28, 0x20, 0x1c, 0x4,
		0x42, 0x82, 0x82, 0x0, 0xc8, 0x24, 0x9, 0x3, 0x20, 0xa0, 0x28, 0xc, 0x82, 0xc0, 0xb0, 0x32, 0xc, 0x3, 0x0, 0xc8, 0x34, 0xd, 0x3, 0x20, 0xe0, 0x38, 0xe, 0x82,
		0x0, 0xf0, 0x3a, 0x9, 0x4, 0x1, 0x4, 0x28, 0x0, 0x44, 0x12, 0xc0, 0x2, 0x4d, 0x93, 0x46, 0x5, 0x93, 0x21, 0xc4, 0x8d, 0x15, 0x9e, 0x26, 0x90, 0xd2, 0x41,
		0x10, 0x0, 0x83, 0xb4, 0x82, 0x37, 0x8, 0x6e, 0x18, 0xdc, 0x41, 0xb8, 0xa3, 0x73, 0xff, 0xa8, 0xc6, 0x31, 0x8c, 0x62, 0x50, 0xb8, 0x0, 0x4, 0x3d, 0xe9, 0xc1,
		0x10, 0x1, 0x8f, 0xbd, 0x2, 0x0, 0x61, 0x10, 0x0, 0x0, 0x34, 0x8, 0xb6, 0x60, 0x8, 0x5, 0x84, 0x40, 0x0, 0x0, 0xd0, 0x22, 0xdc, 0x0, 0x23, 0x2a, 0x6, 0x1, 0x88,
		0xaa, 0x8a, 0x80, 0xc, 0x0, 0x61, 0x1d, 0x50, 0x3, 0xf1, 0x9, 0x6b, 0x20, 0x0, 0x20, 0x0, 0x0, 0x0, 0x70, 0x6c, 0x0, 0x3f, 0x24, 0x0, 0x0, 0x0, 0x0, 0x80, 0x20,
		0x0, 0x40, 0x30, 0x0, 0x40, 0x17, 0x80, 0x0, 0x4, 0x78, 0x80, 0x22, 0x78, 0x6f, 0xfe, 0x3f, 0x3, 0x62, 0x0, 0x0, 0x42, 0x49, 0xb3, 0xa0, 0x9, 0x5d, 0xa4, 0xb8,
		0x8, 0x12, 0x5a, 0x16, 0xa8, 0xb2, 0x20, 0x0, 0x40, 0x1, 0x0, 0x1, 0x0, 0x0, 0x0, 0x8, 0x0, 0x64, 0xf0, 0x2, 0x0, 0x1, 0xac, 0x0, 0x1e, 0x0, 0x0, 0x64, 0xf0,
		0x2, 0x0, 0x1, 0xb0, 0x0, 0x11, 0x0, 0x0, 0x6, 0x0, 0x0, 0x64, 0xf0, 0x2, 0x0, 0x1, 0xac, 0x0, 0x11, 0x0, 0x0, 0x7, 0x0, 0x0, 0x64, 0xf0, 0x2, 0x0, 0x1, 0xa0,
		0x0, 0x11, 0x0, 0x0, 0x5, 0x0, 0x0, 0x64, 0xf0, 0x2, 0x0, 0x1, 0xac, 0x0, 0x11, 0x0, 0x0, 0x1d, 0x0, 0x0, 0x64, 0xf0, 0x2, 0x0, 0x1, 0xb0, 0x0, 0x11, 0x0, 0x0,
		0x17, 0x0, 0x0, 0x64, 0xf0, 0x2, 0x0, 0x1, 0x94, 0x0, 0x11, 0x0, 0x0, 0x3, 0x0, 0x0, 0x64, 0xf0, 0x2, 0x0, 0x1, 0xb0, 0x0, 0x11, 0x0, 0x0, 0x8, 0x0, 0x0, 0x64,
		0xf0, 0x2, 0x0, 0x1, 0x94, 0x0, 0x11, 0x0, 0x0, 0xb, 0x0, 0x0, 0x64, 0xf0, 0x2, 0x0, 0x1, 0xb0, 0x0, 0x11, 0x0, 0x0, 0x3, 0x0, 0x0, 0x64, 0xf0, 0x2, 0x0, 0x1,
		0x94, 0x0, 0x11, 0x0, 0x0, 0x97, 0x0, 0x0, 0x64, 0xf0, 0x2, 0x0, 0x1, 0xb0, 0x0, 0x11, 0x0, 0x0, 0x3, 0x0, 0x0, 0x64, 0xf0, 0x2, 0x0, 0x1, 0x94, 0x0, 0x11, 0x0,
		0x0, 0x13, 0x0, 0x0, 0x64, 0xf0, 0x2, 0x0, 0x1, 0xb0, 0x0, 0x11, 0x0, 0x0, 0x1, 0x0, 0x0, 0x64, 0xf0, 0x2, 0x0, 0x1, 0xac,
		0x0, 0x11, 0x0, 0x0, 0x1, 0x0, 0x0, 0x64, 0xf0, 0x2, 0x0, 0x1, 0xb0, 0x0, 0x11, 0x0, 0x0, 0x1a}
	// decode
	buf1 := goruntime.NewBitBufferFromBytes(input, goruntime.APER)
	var decoded ngap.NGAP_PDU
	require.NoError(t, decoded.Decode(buf1))
	require.Equal(t, ngap.ProcedureCode(ngap.ProcedureCode_id_HandoverPreparation), decoded.InitiatingMessage.ProcedureCode)
	require.Equal(t, ngap.CriticalityReject, decoded.InitiatingMessage.Criticality)
	require.Equal(t, ngap.InitiatingMessageValuePresentHandoverRequired, decoded.InitiatingMessage.Value.Present)
	require.NotNil(t, decoded.InitiatingMessage.Value.HandoverRequired)
	require.NotEmpty(t, decoded.InitiatingMessage.Value.HandoverRequired.ProtocolIEs)

	expectedJson := `{
  "Present": 1,
  "InitiatingMessage": {
    "ProcedureCode": 12,
    "Value": {
      "Present": 22,
      "HandoverRequired": {
        "ProtocolIEs": [
          {
            "Id": 10,
            "Value": {
              "AMF_UE_NGAP_ID": 29072
            }
          },
          {
            "Id": 85,
            "Value": {
              "Present": 1,
              "RAN_UE_NGAP_ID": 362
            }
          },
          {
            "Id": 29,
            "Value": {
              "Present": 2,
              "HandoverType": 0
            }
          },
          {
            "Id": 15,
            "Criticality": 1,
            "Value": {
              "Present": 3,
              "Cause": {
                "Present": 1,
                "RadioNetwork": 16
              }
            }
          },
          {
            "Id": 105,
            "Value": {
              "Present": 4,
              "TargetID": {
                "Present": 1,
                "TargetRANNodeID": {
                  "GlobalRANNodeID": {
                    "Present": 1,
                    "GlobalGNB_ID": {
                      "PLMNIdentity": "ZPAC",
                      "GNB_ID": {
                        "Present": 1,
                        "GNB_ID": {
                          "Data": "AAGs",
                          "BitLen": 22
                        }
                      }
                    }
                  },
                  "SelectedTAI": {
                    "PLMNIdentity": "ZPAC",
                    "TAC": "AABS"
                  }
                }
              }
            }
          },
          {
            "Id": 61,
            "Value": {
              "Present": 6,
              "PDUSessionResourceListHORqd": [
                {
                  "PDUSessionID": 1,
                  "HandoverRequiredTransfer": {}
                }
              ]
            }
          },
          {
            "Id": 101,
            "Value": {
              "Present": 7,
              "SourceToTarget_TransparentContainer": "QILsHCIEa4aBTgFdPegMCAALAoCQQAQGAkxYACYNQME2QYc+YY8oWBwTAIDEcAKg2JusEYQ0ECDpAIstkwVDQ58Rx6Bn2BPjHPmGPKFgcDh4LgAr4AOACvgADkBwAbKAACgAAABCDiaAAAAAEBNBQGgGBE2OfD9AoA4EAwDAYAqAwADAfAgAQAAAACAAAEAQAABACAAAMAQAACACAAAUAQAADACAAAcAQAAEAQypvKmsmayNrBSsDKwNrBWsGaBAIAABLKSggAAMspKCAABSykgIAAHLKSAgAAkspICAACyykgIAANLKSAgAA8spICAAESykgEKVVdKqqk0VSOKoLFUDiqDRVKoulUUBDIBBAIBAIDAYDAYDAAAAAgCAEFIFAQN6Kq0EQNoBoAIN67B4GAYBoEK4AAeIAmzoCgGKBYGjcPhHlcYQAAAFyIgpBEcBAAAAANAAAwDAQEDBrgJ4AIi9dlAIMPQAeEiIvXZQCDD0AHjgGOCv6AEGapAHwBgmg9IAEG0lu4y1aTZ0AE0mxaAAAKEaNzDX9AbggEAABEUAAIINUamQohspjfCAAAoTh0bmGdL8BwPTVbiQ+AsxJ0gjcIbhjcQbijcfq4PQWAQhUA0Aybin7iAACACSYGVABH///wAAAMAWobhCEAAPwLMQICWQC1ALWWQC1ALVqNTIUQ2UxuIJGqmkQOAAggYQKGD04gSKFjBo4eCIBEiAAEYoEAQEQoGAgEUoGAwEYoGBAEQoIBQEUoIBgEYoIBwEQoKCAMgkCQMgoCgMgsCwMgwDAMg0DQMg4DgOggDwOgkEAQQoAEQSwAJNk0YFkyHEjRWeJpDSQRAAg7SCNwhuGNxBuKNz/6jGMYxiULgABD3pwRABj70CAGEQAAA0CLZgCAWEQAAA0CLcACMqBgGIqoqADABhHVAD8QlrIAAgAAAAcGwAPyQAAAAAgCAAQDAAQBeAAAR4gCJ4b/4/A2IAAEJJs6AJXaS4CBJaFqiyIABAAQABAAAACABk8AIAAawAHgAAZPACAAGwABEAAAYAAGTwAgABrAARAAAHAABk8AIAAaAAEQAABQAAZPACAAGsABEAAB0AAGTwAgABsAARAAAXAABk8AIAAZQAEQAAAwAAZPACAAGwABEAAAgAAGTwAgABlAARAAALAABk8AIAAbAAEQAAAwAAZPACAAGUABEAAJcAAGTwAgABsAARAAADAABk8AIAAZQAEQAAEwAAZPACAAGwABEAAAEAAGTwAgABrAARAAABAABk8AIAAbAAEQAAGg=="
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
