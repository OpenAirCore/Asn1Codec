package ngap

import (
	ngap "codeup.aliyun.com/radionxt/Asn1Codec/gen/go/ngap"
	"codeup.aliyun.com/radionxt/Asn1Codec/runtime/goruntime"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
)

// NG Application Protocol (HandoverRequest)
//     NGAP-PDU: initiatingMessage (0)
//         initiatingMessage
//             procedureCode: id-HandoverResourceAllocation (13)
//             criticality: reject (0)
//             value
//                 HandoverRequest
//                     protocolIEs: 10 items
//                         Item 0: id-AMF-UE-NGAP-ID
//                             ProtocolIE-Field
//                                 id: id-AMF-UE-NGAP-ID (10)
//                                 criticality: reject (0)
//                                 value
//                                     AMF-UE-NGAP-ID: 29072
//                         Item 1: id-HandoverType
//                             ProtocolIE-Field
//                                 id: id-HandoverType (29)
//                                 criticality: reject (0)
//                                 value
//                                     HandoverType: intra5gs (0)
//                         Item 2: id-Cause
//                             ProtocolIE-Field
//                                 id: id-Cause (15)
//                                 criticality: ignore (1)
//                                 value
//                                     Cause: radioNetwork (0)
//                                         radioNetwork: handover-desirable-for-radio-reason (16)
//                         Item 3: id-UEAggregateMaximumBitRate
//                             ProtocolIE-Field
//                                 id: id-UEAggregateMaximumBitRate (110)
//                                 criticality: reject (0)
//                                 value
//                                     UEAggregateMaximumBitRate
//                                         uEAggregateMaximumBitRateDL: 2000000000bits/s
//                                         uEAggregateMaximumBitRateUL: 2000000000bits/s
//                         Item 4: id-UESecurityCapabilities
//                             ProtocolIE-Field
//                                 id: id-UESecurityCapabilities (119)
//                                 criticality: reject (0)
//                                 value
//                                     UESecurityCapabilities
//                                         nRencryptionAlgorithms: e000 [bit length 16, 1110 0000  0000 0000 decimal value 57344]
//                                             1... .... .... .... = 128-NEA1: Supported
//                                             .1.. .... .... .... = 128-NEA2: Supported
//                                             ..1. .... .... .... = 128-NEA3: Supported
//                                             ...0 0000 0000 0000 = Reserved: 0x0000
//                                         nRintegrityProtectionAlgorithms: e000 [bit length 16, 1110 0000  0000 0000 decimal value 57344]
//                                             1... .... .... .... = 128-NIA1: Supported
//                                             .1.. .... .... .... = 128-NIA2: Supported
//                                             ..1. .... .... .... = 128-NIA3: Supported
//                                             ...0 0000 0000 0000 = Reserved: 0x0000
//                                         eUTRAencryptionAlgorithms: 0000 [bit length 16, 0000 0000  0000 0000 decimal value 0]
//                                             0... .... .... .... = 128-EEA1: Not supported
//                                             .0.. .... .... .... = 128-EEA2: Not supported
//                                             ..0. .... .... .... = 128-EEA3: Not supported
//                                             ...0 0000 0000 0000 = Reserved: 0x0000
//                                         eUTRAintegrityProtectionAlgorithms: 0000 [bit length 16, 0000 0000  0000 0000 decimal value 0]
//                                             0... .... .... .... = 128-EIA1: Not supported
//                                             .0.. .... .... .... = 128-EIA2: Not supported
//                                             ..0. .... .... .... = 128-EIA3: Not supported
//                                             .... ..0. .... .... = EIA7: Not supported
//                                             ...0 00.0 0000 0000 = Reserved: 0x0000
//                         Item 5: id-SecurityContext
//                             ProtocolIE-Field
//                                 id: id-SecurityContext (93)
//                                 criticality: reject (0)
//                                 value
//                                     SecurityContext
//                                         nextHopChainingCount: 7
//                                         nextHopNH: 5afa2b347ab7f848a351fde01b75a1c990a53a0f5d87855208e0dc0c46852409 [bit length 256]
//                         Item 6: id-PDUSessionResourceSetupListHOReq
//                             ProtocolIE-Field
//                                 id: id-PDUSessionResourceSetupListHOReq (73)
//                                 criticality: reject (0)
//                                 value
//                                     PDUSessionResourceSetupListHOReq: 1 item
//                                         Item 0
//                                             PDUSessionResourceSetupItemHOReq
//                                                 pDUSessionID: 1
//                                                 s-NSSAI
//                                                     sST: 01
//                                                     sD: 000001
//                                                 handoverRequestTransfer: 0000040082000a0c773594003077359400008b000a01f0c0a858c80000000d0086000100008800080001008009593900
//                                                     PDUSessionResourceSetupRequestTransfer
//                                                         protocolIEs: 4 items
//                                                             Item 0: id-PDUSessionAggregateMaximumBitRate
//                                                                 ProtocolIE-Field
//                                                                     id: id-PDUSessionAggregateMaximumBitRate (130)
//                                                                     criticality: reject (0)
//                                                                     value
//                                                                         PDUSessionAggregateMaximumBitRate
//                                                                             pDUSessionAggregateMaximumBitRateDL: 2000000000bits/s
//                                                                             pDUSessionAggregateMaximumBitRateUL: 2000000000bits/s
//                                                             Item 1: id-UL-NGU-UP-TNLInformation
//                                                                 ProtocolIE-Field
//                                                                     id: id-UL-NGU-UP-TNLInformation (139)
//                                                                     criticality: reject (0)
//                                                                     value
//                                                                         UPTransportLayerInformation: gTPTunnel (0)
//                                                                             gTPTunnel
//                                                                                 transportLayerAddress: c0a858c8 [bit length 32, 1100 0000  1010 1000  0101 1000  1100 1000 decimal value 3232258248]
//                                                                                     TransportLayerAddress (IPv4): 192.168.88.200
//                                                                                 gTP-TEID: 0000000d
//                                                             Item 2: id-PDUSessionType
//                                                                 ProtocolIE-Field
//                                                                     id: id-PDUSessionType (134)
//                                                                     criticality: reject (0)
//                                                                     value
//                                                                         PDUSessionType: ipv4 (0)
//                                                             Item 3: id-QosFlowSetupRequestList
//                                                                 ProtocolIE-Field
//                                                                     id: id-QosFlowSetupRequestList (136)
//                                                                     criticality: reject (0)
//                                                                     value
//                                                                         QosFlowSetupRequestList: 1 item
//                                                                             Item 0
//                                                                                 QosFlowSetupRequestItem
//                                                                                     qosFlowIdentifier: 1
//                                                                                     qosFlowLevelQosParameters
//                                                                                         qosCharacteristics: nonDynamic5QI (0)
//                                                                                             nonDynamic5QI
//                                                                                                 fiveQI: 9
//                                                                                                 priorityLevelQos: 90
//                                                                                         allocationAndRetentionPriority
//                                                                                             priorityLevelARP: 15
//                                                                                             pre-emptionCapability: may-trigger-pre-emption (1)
//                                                                                             pre-emptionVulnerability: not-pre-emptable (0)
//                         Item 7: id-AllowedNSSAI
//                             ProtocolIE-Field
//                                 id: id-AllowedNSSAI (0)
//                                 criticality: reject (0)
//                                 value
//                                     AllowedNSSAI: 1 item
//                                         Item 0
//                                             AllowedNSSAI-Item
//                                                 s-NSSAI
//                                                     sST: 01
//                                                     sD: 000001
//                         Item 8: id-SourceToTarget-TransparentContainer
//                             ProtocolIE-Field
//                                 id: id-SourceToTarget-TransparentContainer (101)
//                                 criticality: reject (0)
//                                 value
//                                     SourceToTarget-TransparentContainer […]: 4082e71c22046b86814e015d3de80c08000b028090400406024c5800260d40c13641873e618f28581c130080c47002a0d89bac1184341020e9008b2d930543439f11c7a067d813e31cf9863ca1607038782e002be003800af8000e407001b2800028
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
//                                                     0000 0000 0000 0001 1011 0000 0000 0000 0001 .... = nRCellIdentity: 0x0001b0001
//                                             uEHistoryInformation: 14 items
//                                                 Item 0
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
//                                                 Item 1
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
//                                                 Item 2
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
//                                                 Item 3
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
//                                                 Item 4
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
//                                                 Item 5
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
//                                                 Item 6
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
//                                                 Item 7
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
//                                                 Item 8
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
//                                                 Item 9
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
//                                                 Item 10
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
//                                                 Item 11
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
//                                                 Item 12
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
//                                                 Item 13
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
//                         Item 9: id-GUAMI
//                             ProtocolIE-Field
//                                 id: id-GUAMI (28)
//                                 criticality: reject (0)
//                                 value
//                                     GUAMI
//                                         pLMNIdentity: 64f002
//                                             Mobile Country Code (MCC): China (460)
//                                             Mobile Network Code (MNC): Unknown (20)
//                                         aMFRegionID: ca [bit length 8, 1100 1010 decimal value 202]
//                                         aMFSetID: fe00 [bit length 10, 6 LSB pad bits, 1111 1110  00.. .... decimal value 1016]
//                                         aMFPointer: 04 [bit length 6, 2 LSB pad bits, 0000 01.. decimal value 1]

func TestNgapHandoverRequestDecodeEncode(t *testing.T) {
	input := []byte{0x0, 0xd, 0x0, 0x84, 0x5f, 0x0, 0x0, 0xa, 0x0, 0xa, 0x0, 0x3, 0x20, 0x71, 0x90, 0x0, 0x1d, 0x0, 0x1, 0x0, 0x0, 0xf, 0x40, 0x2, 0x4, 0x0, 0x0, 0x6e, 0x0, 0xa, 0xc, 0x77,
		0x35, 0x94, 0x0, 0x30, 0x77, 0x35, 0x94, 0x0, 0x0, 0x77, 0x0, 0x9, 0x1c, 0x0, 0xe, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x5d, 0x0, 0x21, 0x38, 0x5a, 0xfa, 0x2b, 0x34, 0x7a,
		0xb7, 0xf8, 0x48, 0xa3, 0x51, 0xfd, 0xe0, 0x1b, 0x75, 0xa1, 0xc9, 0x90, 0xa5, 0x3a, 0xf, 0x5d, 0x87, 0x85, 0x52, 0x8, 0xe0, 0xdc, 0xc, 0x46, 0x85, 0x24, 0x9, 0x0, 0x49, 0x0,
		0x39, 0x0, 0x0, 0x1, 0x40, 0x20, 0x0, 0x0, 0x1, 0x30, 0x0, 0x0, 0x4, 0x0, 0x82, 0x0, 0xa, 0xc, 0x77, 0x35, 0x94, 0x0, 0x30, 0x77, 0x35, 0x94, 0x0, 0x0, 0x8b, 0x0, 0xa, 0x1,
		0xf0, 0xc0, 0xa8, 0x58, 0xc8, 0x0, 0x0, 0x0, 0xd, 0x0, 0x86, 0x0, 0x1, 0x0, 0x0, 0x88, 0x0, 0x8, 0x0, 0x1, 0x0, 0x80, 0x9, 0x59, 0x39, 0x0, 0x0, 0x0, 0x0, 0x5, 0x2, 0x1,
		0x0, 0x0, 0x1, 0x0, 0x65, 0x0, 0x83, 0xb4, 0x83, 0xb2, 0x40, 0x82, 0xe7, 0x1c, 0x22, 0x4, 0x6b, 0x86, 0x81, 0x4e, 0x1, 0x5d, 0x3d, 0xe8, 0xc, 0x8, 0x0, 0xb, 0x2, 0x80,
		0x90, 0x40, 0x4, 0x6, 0x2, 0x4c, 0x58, 0x0, 0x26, 0xd, 0x40, 0xc1, 0x36, 0x41, 0x87, 0x3e, 0x61, 0x8f, 0x28, 0x58, 0x1c, 0x13, 0x0, 0x80, 0xc4, 0x70, 0x2, 0xa0, 0xd8, 0x9b,
		0xac, 0x11, 0x84, 0x34, 0x10, 0x20, 0xe9, 0x0, 0x8b, 0x2d, 0x93, 0x5, 0x43, 0x43, 0x9f, 0x11, 0xc7, 0xa0, 0x67, 0xd8, 0x13, 0xe3, 0x1c, 0xf9, 0x86, 0x3c, 0xa1, 0x60,
		0x70, 0x38, 0x78, 0x2e, 0x0, 0x2b, 0xe0, 0x3, 0x80, 0xa, 0xf8, 0x0, 0xe, 0x40, 0x70, 0x1, 0xb2, 0x80, 0x0, 0x28, 0x0, 0x0, 0x0, 0x42, 0xe, 0x26, 0x80, 0x0, 0x0, 0x0,
		0x10, 0x13, 0x41, 0x40, 0x68, 0x6, 0x4, 0x4d, 0x8e, 0x7c, 0x3f, 0x40, 0xa0, 0xe, 0x4, 0x3, 0x0, 0xc0, 0x60, 0xa, 0x80, 0xc0, 0x0, 0xc0, 0x7c, 0x8, 0x0, 0x40, 0x0, 0x0,
		0x0, 0x20, 0x0, 0x0, 0x40, 0x10, 0x0, 0x0, 0x40, 0x8, 0x0, 0x0, 0x30, 0x4, 0x0, 0x0, 0x20, 0x2, 0x0, 0x0, 0x14, 0x1, 0x0, 0x0, 0xc, 0x0, 0x80, 0x0, 0x7, 0x0, 0x40, 0x0,
		0x4, 0x1, 0xc, 0xa9, 0xbc, 0xa9, 0xac, 0x99, 0xac, 0x8d, 0xac, 0x14, 0xac, 0xc, 0xac, 0xd, 0xac, 0x15, 0xac, 0x19, 0xa0, 0x40, 0x20, 0x0, 0x1, 0x2c, 0xa4, 0xa0, 0x80,
		0x0, 0xc, 0xb2, 0x92, 0x82, 0x0, 0x0, 0x52, 0xca, 0x48, 0x8, 0x0, 0x1, 0xcb, 0x29, 0x20, 0x20, 0x0, 0x9, 0x2c, 0xa4, 0x80, 0x80, 0x0, 0x2c, 0xb2, 0x92, 0x2, 0x0, 0x0,
		0xd2, 0xca, 0x48, 0x8, 0x0, 0x3, 0xcb, 0x29, 0x20, 0x20, 0x0, 0x11, 0x2c, 0xa4, 0x80, 0x42, 0x95, 0x55, 0xd2, 0xaa, 0xaa, 0x4d, 0x15, 0x48, 0xe2, 0xa8, 0x2c, 0x55,
		0x3, 0x8a, 0xa0, 0xd1, 0x54, 0xaa, 0x2e, 0x95, 0x45, 0x1, 0xc, 0x80, 0x41, 0x0, 0x80, 0x40, 0x20, 0x30, 0x18, 0xc, 0x6, 0x3, 0x0, 0x0, 0x0, 0x2, 0x0, 0x80, 0x10,
		0x52, 0x5, 0x1, 0x3, 0x76, 0x2a, 0xad, 0x4, 0x40, 0xda, 0x1, 0xa0, 0x2, 0xd, 0xeb, 0xb0, 0x78, 0x18, 0x6, 0x1, 0xa0, 0x42, 0xb8, 0x0, 0x7, 0x88, 0x2, 0x6c, 0xe8,
		0xa, 0x1, 0x8a, 0x5, 0x81, 0xa3, 0x70, 0xf8, 0x47, 0x96, 0xa6, 0x10, 0x0, 0x0, 0x4, 0x48, 0x88, 0x29, 0x4, 0x47, 0x0, 0x0, 0x0, 0x0, 0xd0, 0x0, 0x3, 0x0, 0xc0, 0x40,
		0x40, 0xc1, 0x2e, 0x2, 0x78, 0x0, 0x88, 0xbd, 0x76, 0x50, 0x8, 0x30, 0xf4, 0x0, 0x78, 0x48, 0x88, 0xbd, 0x76, 0x50, 0x8, 0x30, 0xf4, 0x0, 0x78, 0xe0, 0x18, 0xe0,
		0xaf, 0xe8, 0x1, 0x6, 0x6a, 0x90, 0x7, 0xc0, 0x18, 0x26, 0x83, 0xd2, 0x0, 0x10, 0x6d, 0x25, 0xbb, 0x8c, 0xae, 0x69, 0x36, 0x74, 0x0, 0x4d, 0x26, 0xc5, 0xa0, 0x0,
		0x0, 0xa1, 0x1a, 0x37, 0x30, 0xd7, 0xf4, 0x6, 0xe0, 0x80, 0x40, 0x0, 0x4, 0x45, 0x0, 0x0, 0x82, 0xd, 0x51, 0xa9, 0x90, 0xa2, 0x1b, 0x29, 0x8d, 0xf0, 0x80, 0x0, 0xa,
		0x13, 0x87, 0x46, 0xe6, 0x19, 0xd2, 0xfc, 0x7, 0x3, 0xd3, 0x55, 0xb8, 0x90, 0xf8, 0x8, 0x1, 0x27, 0x48, 0x23, 0x70, 0x86, 0xe1, 0x8d, 0xc4, 0x1b, 0x8a, 0x36, 0x5f,
		0xab, 0x83, 0xd0, 0x58, 0x4, 0x21, 0x50, 0xd, 0x0, 0xc9, 0xb9, 0x6a, 0xee, 0x20, 0x0, 0x8, 0x0, 0x92, 0x60, 0x65, 0x40, 0x4, 0x7f, 0xff, 0xff, 0x0, 0x0, 0x0, 0xc0,
		0x15, 0xc1, 0xb8, 0x42, 0x10, 0x0, 0xf, 0xc0, 0xb3, 0x10, 0x20, 0x21, 0x80, 0x2b, 0x80, 0x2b, 0xa5, 0x90, 0xa, 0xe0, 0xa, 0xe6, 0xa3, 0x53, 0x21, 0x44, 0x36, 0x53,
		0x1b, 0x88, 0x24, 0x6a, 0xa6, 0x91, 0x3, 0x80, 0x2, 0x8, 0x18, 0x40, 0xa1, 0x83, 0xd3, 0x88, 0x12, 0x28, 0x58, 0xc1, 0xa3, 0x87, 0x82, 0x20, 0x11, 0x22, 0x0, 0x1,
		0x18, 0xa0, 0x40, 0x10, 0x11, 0xa, 0x6, 0x2, 0x1, 0x14, 0xa0, 0x60, 0x30, 0x11, 0x8a, 0x6, 0x4, 0x1, 0x10, 0xa0, 0x80, 0x50, 0x11, 0x4a, 0x8, 0x6, 0x1, 0x18,
		0xa0, 0x80, 0x70, 0x11, 0xa, 0xa, 0x8, 0x3, 0x20, 0x90, 0x24, 0xc, 0x82, 0x80, 0xa0, 0x32, 0xb, 0x2, 0xc0, 0xc8, 0x30, 0xc, 0x3, 0x20, 0xd0, 0x34, 0xc, 0x83,
		0x80, 0xe0, 0x3a, 0x8, 0x3, 0xc0, 0xe8, 0x24, 0x10, 0x4, 0x10, 0xa0, 0x1, 0x10, 0x4b, 0x0, 0x9, 0x36, 0x4d, 0x18, 0x16, 0x34, 0x87, 0x12, 0x34, 0x56, 0x78,
		0x9a, 0x43, 0x48, 0x1, 0x0, 0x8, 0x3b, 0x48, 0x23, 0x70, 0x86, 0xe1, 0x8d, 0xc4, 0x1b, 0x8a, 0x37, 0x3f, 0xfa, 0x8c, 0x63, 0x18, 0xc6, 0x25, 0xb, 0x80, 0x0,
		0x43, 0xde, 0x9c, 0x11, 0x0, 0x18, 0xfb, 0xd0, 0x20, 0x6, 0x11, 0x0, 0x0, 0x3, 0x40, 0x8b, 0x16, 0x0, 0x80, 0x58, 0x44, 0x0, 0x0, 0xd, 0x2, 0x2c, 0x80, 0x2,
		0x32, 0xa0, 0x60, 0x18, 0x8a, 0xa8, 0xa8, 0x0, 0xc0, 0x6, 0x11, 0xd5, 0x0, 0x3f, 0x10, 0x95, 0xd2, 0x0, 0x2, 0x0, 0x0, 0x0, 0x7, 0x6, 0xc0, 0x3, 0xf2, 0x40,
		0x0, 0x0, 0x0, 0x8, 0x2, 0x0, 0x4, 0x3, 0x0, 0x4, 0x1, 0x78, 0x0, 0x0, 0x47, 0x94, 0x2, 0x27, 0x86, 0xff, 0xe3, 0xf0, 0x36, 0x20, 0x0, 0x42, 0x49, 0xb3, 0xa0,
		0x9, 0x6a, 0xa5, 0x14, 0x2b, 0x87, 0x9b, 0x40, 0x0, 0x40, 0x1, 0x0, 0x1, 0x0, 0x0, 0x0, 0x8, 0x0, 0x64, 0xf0, 0x2, 0x0, 0x1, 0xb0, 0x0, 0x1d, 0x0, 0x0, 0x64,
		0xf0, 0x2, 0x0, 0x1, 0xac, 0x0, 0x11, 0x0, 0x0, 0x7, 0x0, 0x0, 0x64, 0xf0, 0x2, 0x0, 0x1, 0xa0, 0x0, 0x11, 0x0, 0x0, 0x5, 0x0, 0x0, 0x64, 0xf0, 0x2, 0x0,
		0x1, 0xac, 0x0, 0x11, 0x0, 0x0, 0x1d, 0x0, 0x0, 0x64, 0xf0, 0x2, 0x0, 0x1, 0xb0, 0x0, 0x11, 0x0, 0x0, 0x17, 0x0, 0x0, 0x64, 0xf0, 0x2, 0x0, 0x1, 0x94, 0x0,
		0x11, 0x0, 0x0, 0x3, 0x0, 0x0, 0x64, 0xf0, 0x2, 0x0, 0x1, 0xb0, 0x0, 0x11, 0x0, 0x0, 0x8, 0x0, 0x0, 0x64, 0xf0, 0x2, 0x0, 0x1, 0x94, 0x0, 0x11, 0x0, 0x0,
		0xb, 0x0, 0x0, 0x64, 0xf0, 0x2, 0x0, 0x1, 0xb0, 0x0, 0x11, 0x0, 0x0, 0x3, 0x0, 0x0, 0x64, 0xf0, 0x2, 0x0, 0x1, 0x94, 0x0, 0x11, 0x0, 0x0, 0x97, 0x0, 0x0,
		0x64, 0xf0, 0x2, 0x0, 0x1, 0xb0, 0x0, 0x11, 0x0, 0x0, 0x3, 0x0, 0x0, 0x64, 0xf0, 0x2, 0x0, 0x1, 0x94, 0x0, 0x11, 0x0, 0x0, 0x13, 0x0, 0x0, 0x64, 0xf0,
		0x2, 0x0, 0x1, 0xb0, 0x0, 0x11, 0x0, 0x0, 0x1, 0x0, 0x0, 0x64, 0xf0, 0x2, 0x0, 0x1, 0xac, 0x0, 0x11, 0x0, 0x0, 0x1, 0x0, 0x0, 0x64, 0xf0, 0x2, 0x0, 0x1,
		0xb0, 0x0, 0x11, 0x0, 0x0, 0x1a, 0x0, 0x1c, 0x0, 0x7, 0x0, 0x64, 0xf0, 0x2, 0xca, 0xfe, 0x1}
	// decode
	buf1 := goruntime.NewBitBufferFromBytes(input, goruntime.APER)
	var decoded ngap.NGAP_PDU
	require.NoError(t, decoded.Decode(buf1))
	require.Equal(t, ngap.ProcedureCode(ngap.ProcedureCode_id_HandoverResourceAllocation), decoded.InitiatingMessage.ProcedureCode)
	require.Equal(t, ngap.CriticalityReject, decoded.InitiatingMessage.Criticality)
	require.Equal(t, ngap.InitiatingMessageValuePresentHandoverRequest, decoded.InitiatingMessage.Value.Present)
	require.NotNil(t, decoded.InitiatingMessage.Value.HandoverRequest)
	require.NotEmpty(t, decoded.InitiatingMessage.Value.HandoverRequest.ProtocolIEs)

	expectedJson := `{
  "Present": 1,
  "InitiatingMessage": {
    "ProcedureCode": 13,
    "Value": {
      "Present": 23,
      "HandoverRequest": {
        "ProtocolIEs": [
          {
            "Id": 10,
            "Value": {
              "AMF_UE_NGAP_ID": 29072
            }
          },
          {
            "Id": 29,
            "Value": {
              "Present": 1,
              "HandoverType": 0
            }
          },
          {
            "Id": 15,
            "Criticality": 1,
            "Value": {
              "Present": 2,
              "Cause": {
                "Present": 1,
                "RadioNetwork": 16
              }
            }
          },
          {
            "Id": 110,
            "Value": {
              "Present": 3,
              "UEAggregateMaximumBitRate": {
                "UEAggregateMaximumBitRateDL": 2000000000,
                "UEAggregateMaximumBitRateUL": 2000000000
              }
            }
          },
          {
            "Id": 119,
            "Value": {
              "Present": 5,
              "UESecurityCapabilities": {
                "NRencryptionAlgorithms": {
                  "Data": "4AA=",
                  "BitLen": 16
                },
                "NRintegrityProtectionAlgorithms": {
                  "Data": "4AA=",
                  "BitLen": 16
                },
                "EUTRAencryptionAlgorithms": {
                  "Data": "AAA=",
                  "BitLen": 16
                },
                "EUTRAintegrityProtectionAlgorithms": {
                  "Data": "AAA=",
                  "BitLen": 16
                }
              }
            }
          },
          {
            "Id": 93,
            "Value": {
              "Present": 6,
              "SecurityContext": {
                "NextHopChainingCount": 7,
                "NextHopNH": {
                  "Data": "WvorNHq3+EijUf3gG3WhyZClOg9dh4VSCODcDEaFJAk=",
                  "BitLen": 256
                }
              }
            }
          },
          {
            "Id": 73,
            "Value": {
              "Present": 9,
              "PDUSessionResourceSetupListHOReq": [
                {
                  "PDUSessionID": 1,
                  "S_NSSAI": {
                    "SST": "AQ==",
                    "SDPresent": true,
                    "SD": "AAAB"
                  },
                  "HandoverRequestTransfer": {
                    "ProtocolIEs": [
                      {
                        "Id": 130,
                        "Value": {
                          "PDUSessionAggregateMaximumBitRate": {
                            "PDUSessionAggregateMaximumBitRateDL": 2000000000,
                            "PDUSessionAggregateMaximumBitRateUL": 2000000000
                          }
                        }
                      },
                      {
                        "Id": 139,
                        "Value": {
                          "Present": 1,
                          "UPTransportLayerInformation": {
                            "Present": 1,
                            "GTPTunnel": {
                              "TransportLayerAddress": {
                                "Data": "wKhYyA==",
                                "BitLen": 32
                              },
                              "GTP_TEID": "AAAADQ=="
                            }
                          }
                        }
                      },
                      {
                        "Id": 134,
                        "Value": {
                          "Present": 4,
                          "PDUSessionType": 0
                        }
                      },
                      {
                        "Id": 136,
                        "Value": {
                          "Present": 7,
                          "QosFlowSetupRequestList": [
                            {
                              "QosFlowIdentifier": 1,
                              "QosFlowLevelQosParameters": {
                                "QosCharacteristics": {
                                  "Present": 1,
                                  "NonDynamic5QI": {
                                    "FiveQI": 9,
                                    "PriorityLevelQosPresent": true,
                                    "PriorityLevelQos": 90
                                  }
                                },
                                "AllocationAndRetentionPriority": {
                                  "PriorityLevelARP": 15,
                                  "Pre_emptionCapability": 1
                                },
                                "GBR_QosInformation": {}
                              }
                            }
                          ]
                        }
                      }
                    ]
                  }
                }
              ]
            }
          },
          {
            "Value": {
              "Present": 10,
              "AllowedNSSAI": [
                {
                  "S_NSSAI": {
                    "SST": "AQ==",
                    "SDPresent": true,
                    "SD": "AAAB"
                  }
                }
              ]
            }
          },
          {
            "Id": 101,
            "Value": {
              "Present": 13,
              "SourceToTarget_TransparentContainer": "QILnHCIEa4aBTgFdPegMCAALAoCQQAQGAkxYACYNQME2QYc+YY8oWBwTAIDEcAKg2JusEYQ0ECDpAIstkwVDQ58Rx6Bn2BPjHPmGPKFgcDh4LgAr4AOACvgADkBwAbKAACgAAABCDiaAAAAAEBNBQGgGBE2OfD9AoA4EAwDAYAqAwADAfAgAQAAAACAAAEAQAABACAAAMAQAACACAAAUAQAADACAAAcAQAAEAQypvKmsmayNrBSsDKwNrBWsGaBAIAABLKSggAAMspKCAABSykgIAAHLKSAgAAkspICAACyykgIAANLKSAgAA8spICAAESykgEKVVdKqqk0VSOKoLFUDiqDRVKoulUUBDIBBAIBAIDAYDAYDAAAAAgCAEFIFAQN2Kq0EQNoBoAIN67B4GAYBoEK4AAeIAmzoCgGKBYGjcPhHlqYQAAAESIgpBEcAAAAA0AADAMBAQMEuAngAiL12UAgw9AB4SIi9dlAIMPQAeOAY4K/oAQZqkAfAGCaD0gAQbSW7jK5pNnQATSbFoAAAoRo3MNf0BuCAQAAERQAAgg1RqZCiGymN8IAAChOHRuYZ0vwHA9NVuJD4CAEnSCNwhuGNxBuKNl+rg9BYBCFQDQDJuWruIAAIAJJgZUAEf///AAAAwBXBuEIQAA/AsxAgIYArgCulkArgCuajUyFENlMbiCRqppEDgAIIGEChg9OIEihYwaOHgiARIgABGKBAEBEKBgIBFKBgMBGKBgQBEKCAUBFKCAYBGKCAcBEKCggDIJAkDIKAoDILAsDIMAwDINA0DIOA4DoIA8DoJBAEEKABEEsACTZNGBY0hxI0VniaQ0gBAAg7SCNwhuGNxBuKNz/6jGMYxiULgABD3pwRABj70CAGEQAAA0CLFgCAWEQAAA0CLIACMqBgGIqoqADABhHVAD8QldIAAgAAAAcGwAPyQAAAAAgCAAQDAAQBeAAAR5QCJ4b/4/A2IABCSbOgCWqlFCuHm0AAQAEAAQAAAAgAZPACAAGwAB0AAGTwAgABrAARAAAHAABk8AIAAaAAEQAABQAAZPACAAGsABEAAB0AAGTwAgABsAARAAAXAABk8AIAAZQAEQAAAwAAZPACAAGwABEAAAgAAGTwAgABlAARAAALAABk8AIAAbAAEQAAAwAAZPACAAGUABEAAJcAAGTwAgABsAARAAADAABk8AIAAZQAEQAAEwAAZPACAAGwABEAAAEAAGTwAgABrAARAAABAABk8AIAAbAAEQAAGg=="
            }
          },
          {
            "Id": 28,
            "Value": {
              "Present": 17,
              "GUAMI": {
                "PLMNIdentity": "ZPAC",
                "AMFRegionID": {
                  "Data": "yg==",
                  "BitLen": 8
                },
                "AMFSetID": {
                  "Data": "/gA=",
                  "BitLen": 10
                },
                "AMFPointer": {
                  "Data": "BA==",
                  "BitLen": 6
                }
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
