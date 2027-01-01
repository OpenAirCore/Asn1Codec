package ngap

import (
	ngap "codeup.aliyun.com/radionxt/Asn1Codec/gen/go/ngap"
	"codeup.aliyun.com/radionxt/Asn1Codec/runtime/goruntime"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
)

// NG Application Protocol (InitialContextSetupRequest)
//     NGAP-PDU: initiatingMessage (0)
//         initiatingMessage
//             procedureCode: id-InitialContextSetup (14)
//             criticality: reject (0)
//             value
//                 InitialContextSetupRequest
//                     protocolIEs: 11 items
//                         Item 0: id-AMF-UE-NGAP-ID
//                             ProtocolIE-Field
//                                 id: id-AMF-UE-NGAP-ID (10)
//                                 criticality: reject (0)
//                                 value
//                                     AMF-UE-NGAP-ID: 29074
//                         Item 1: id-RAN-UE-NGAP-ID
//                             ProtocolIE-Field
//                                 id: id-RAN-UE-NGAP-ID (85)
//                                 criticality: reject (0)
//                                 value
//                                     RAN-UE-NGAP-ID: 453
//                         Item 2: id-UEAggregateMaximumBitRate
//                             ProtocolIE-Field
//                                 id: id-UEAggregateMaximumBitRate (110)
//                                 criticality: reject (0)
//                                 value
//                                     UEAggregateMaximumBitRate
//                                         uEAggregateMaximumBitRateDL: 2000000000bits/s
//                                         uEAggregateMaximumBitRateUL: 2000000000bits/s
//                         Item 3: id-GUAMI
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
//                         Item 4: id-PDUSessionResourceSetupListCxtReq
//                             ProtocolIE-Field
//                                 id: id-PDUSessionResourceSetupListCxtReq (71)
//                                 criticality: reject (0)
//                                 value
//                                     PDUSessionResourceSetupListCxtReq: 1 item
//                                         Item 0
//                                             PDUSessionResourceSetupItemCxtReq
//                                                 pDUSessionID: 1
//                                                 s-NSSAI
//                                                     sST: 01
//                                                     sD: 000001
//                                                 pDUSessionResourceSetupRequestTransfer: 0000040082000a0c773594003077359400008b000a01f0c0a858c80000000d0086000100008800080001008009593900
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
//                         Item 5: id-AllowedNSSAI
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
//                         Item 6: id-UESecurityCapabilities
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
//                         Item 7: id-SecurityKey
//                             ProtocolIE-Field
//                                 id: id-SecurityKey (94)
//                                 criticality: reject (0)
//                                 value
//                                     SecurityKey: fac78aecfaa17b2e6d49471eb310ea1e05ad5ebd6ddcc341b0dd679a19d54055 [bit length 256]
//                         Item 8: id-MobilityRestrictionList
//                             ProtocolIE-Field
//                                 id: id-MobilityRestrictionList (36)
//                                 criticality: ignore (1)
//                                 value
//                                     MobilityRestrictionList
//                                         servingPLMN: 64f002
//                                             Mobile Country Code (MCC): China (460)
//                                             Mobile Network Code (MNC): Unknown (20)
//                         Item 9: id-UERadioCapability
//                             ProtocolIE-Field
//                                 id: id-UERadioCapability (117)
//                                 criticality: ignore (1)
//                                 value
//                                     UERadioCapability […]: 0408e88811ae1a05380574f7a03020002c0a02410010180931600098350304d9061cf9863ca160704c020311c00a83626eb04610d04083a4022cb64c150d0e7c471e819f604f8c73e618f28581c0e1e0b800af800e002be0003901c006ca0000a000000108389a00000000
//                                         UERadioAccessCapabilityInformation
//                                             criticalExtensions: c1 (0)
//                                                 c1: ueRadioAccessCapabilityInformation (0)
//                                                     ueRadioAccessCapabilityInformation
//                                                         ue-RadioAccessCapabilityInfo […]: 110235c340a700ae9ef40604000581404820020301262c001306a0609b20c39f30c7942c0e098040623801506c4dd608c21a081074804596c982a1a1cf88e3d033ec09f18e7cc31e50b0381c3c170015f001c0057c0007203800d9400014000000210713400
//                                                             UE-CapabilityRAT-ContainerList: 1 item
//                                                                 Item 0
//                                                                     UE-CapabilityRAT-Container
//                                                                         rat-Type: nr (0)
//                                                                         ue-CapabilityRAT-Container […]: e1a05380574f7a03020002c0a02410010180931600098350304d9061cf9863ca160704c020311c00a83626eb04610d04083a4022cb64c150d0e7c471e819f604f8c73e618f28581c0e1e0b800af800e002be0003901c006ca0000a000000108389a0000000040
//                                                                             UE-NR-Capability
//                                                                                 accessStratumRelease: rel15 (0)
//                                                                                 pdcp-Parameters
//                                                                                     supportedROHC-Profiles
//                                                                                         .... ..1. profile0x0000: True
//                                                                                         .... ...1 profile0x0001: True
//                                                                                         1... .... profile0x0002: True
//                                                                                         .0.. .... profile0x0003: False
//                                                                                         ..0. .... profile0x0004: False
//                                                                                         ...0 .... profile0x0006: False
//                                                                                         .... 0... profile0x0101: False
//                                                                                         .... .0.. profile0x0102: False
//                                                                                         .... ..0. profile0x0103: False
//                                                                                         .... ...0 profile0x0104: False
//                                                                                     maxNumberROHC-ContextSessions: cs24 (5)
//                                                                                     continueROHC-Context: supported (0)
//                                                                                     shortSN: supported (0)
//                                                                                 rlc-Parameters
//                                                                                     am-WithShortSN: supported (0)
//                                                                                     um-WithShortSN: supported (0)
//                                                                                     um-WithLongSN: supported (0)
//                                                                                 mac-Parameters
//                                                                                     mac-ParametersXDD-Diff
//                                                                                         logicalChannelSR-DelayTimer: supported (0)
//                                                                                         longDRX-Cycle: supported (0)
//                                                                                         shortDRX-Cycle: supported (0)
//                                                                                         multipleSR-Configurations: supported (0)
//                                                                                 phy-Parameters
//                                                                                     phy-ParametersCommon
//                                                                                         dynamicHARQ-ACK-Codebook: supported (0)
//                                                                                         semiStaticHARQ-ACK-Codebook: supported (0)
//                                                                                         pdsch-MappingTypeA: supported (0)
//                                                                                         rateMatchingResrcSetSemi-Static: supported (0)
//                                                                                         bwp-SwitchingDelay: type2 (1)
//                                                                                         maxLayersMIMO-Indication: supported (0)
//                                                                                     phy-ParametersXDD-Diff
//                                                                                         dl-SchedulingOffset-PDSCH-TypeA: supported (0)
//                                                                                     phy-ParametersFRX-Diff
//                                                                                         twoFL-DMRS: c0 [bit length 2, 6 LSB pad bits, 11.. .... decimal value 3]
//                                                                                         supportedDMRS-TypeDL: type1 (0)
//                                                                                         supportedDMRS-TypeUL: type1And2 (1)
//                                                                                         onePortsPTRS: 40 [bit length 2, 6 LSB pad bits, 01.. .... decimal value 1]
//                                                                                         pucch-F2-WithFH: supported (0)
//                                                                                         pucch-F3-WithFH: supported (0)
//                                                                                         absoluteTPC-Command: supported (0)
//                                                                                         pusch-HalfPi-BPSK: supported (0)
//                                                                                         pucch-F3-4-HalfPi-BPSK: supported (0)
//                                                                                         csi-RS-IM-ReceptionForFeedback
//                                                                                             maxConfigNumberNZP-CSI-RS-PerCC: 8
//                                                                                             maxConfigNumberPortsAcrossNZP-CSI-RS-PerCC: 64
//                                                                                             maxConfigNumberCSI-IM-PerCC: n8 (3)
//                                                                                             maxNumberSimultaneousNZP-CSI-RS-PerCC: 4
//                                                                                             totalNumberPortsSimultaneousNZP-CSI-RS-PerCC: 32
//                                                                                         csi-ReportFramework
//                                                                                             maxNumberPeriodicCSI-PerBWP-ForCSI-Report: 2
//                                                                                             maxNumberAperiodicCSI-PerBWP-ForCSI-Report: 2
//                                                                                             maxNumberSemiPersistentCSI-PerBWP-ForCSI-Report: 0
//                                                                                             maxNumberPeriodicCSI-PerBWP-ForBeamReport: 2
//                                                                                             maxNumberAperiodicCSI-PerBWP-ForBeamReport: 2
//                                                                                             maxNumberAperiodicCSI-triggeringStatePerCC: n63 (4)
//                                                                                             maxNumberSemiPersistentCSI-PerBWP-ForBeamReport: 0
//                                                                                             simultaneousCSI-ReportsPerCC: 4
//                                                                                         mux-SR-HARQ-ACK-CSI-PUCCH-OncePerSlot
//                                                                                             sameSymbol: supported (0)
//                                                                                         dl-SchedulingOffset-PDSCH-TypeA: supported (0)
//                                                                                         oneFL-DMRS-TwoAdditionalDMRS-UL: supported (0)
//                                                                                         twoFL-DMRS-TwoAdditionalDMRS-UL: supported (0)
//                                                                                     phy-ParametersFR1
//                                                                                         pdsch-256QAM-FR1: supported (0)
//                                                                                         pdsch-RE-MappingFR1-PerSymbol: n10 (0)
//                                                                                         pdsch-RE-MappingFR1-PerSlot: n32 (1)
//                                                                                 rf-Parameters
//                                                                                     supportedBandListNR: 1 item
//                                                                                         Item 0
//                                                                                             BandNR
//                                                                                                 bandNR: 78
//                                                                                                 mimo-ParametersPerBand
//                                                                                                     tci-StatePDSCH
//                                                                                                         maxNumberConfiguredTCI-StatesPerCC: n16 (2)
//                                                                                                         maxNumberActiveTCI-PerBWP: n1 (0)
//                                                                                                     pusch-TransCoherence: nonCoherent (0)
//                                                                                                     periodicBeamReport: supported (0)
//                                                                                                     aperiodicBeamReport: supported (0)
//                                                                                                     maxNumberNonGroupBeamReporting: n4 (2)
//                                                                                                     maxNumberSSB-BFD: 2
//                                                                                                     maxNumberCSI-RS-SSB-CBD: 8
//                                                                                                     beamReportTiming
//                                                                                                         scs-30kHz: sym14 (2)
//                                                                                                     beamManagementSSB-CSI-RS
//                                                                                                         maxNumberSSB-CSI-RS-ResourceOneTx: n8 (1)
//                                                                                                         maxNumberCSI-RS-Resource: n32 (4)
//                                                                                                         maxNumberCSI-RS-ResourceTwoTx: n0 (0)
//                                                                                                         supportedCSI-RS-Density: oneAndThree (2)
//                                                                                                         maxNumberAperiodicCSI-RS-Resource: n32 (5)
//                                                                                                     codebookParameters
//                                                                                                         type1
//                                                                                                             singlePanel
//                                                                                                                 supportedCSI-RS-ResourceList: 4 items
//                                                                                                                     Item 0
//                                                                                                                         SupportedCSI-RS-Resource
//                                                                                                                             maxNumberTxPortsPerResource: p8 (2)
//                                                                                                                             maxNumberResourcesPerBand: 8
//                                                                                                                             totalNumberTxPortsPerBand: 64
//                                                                                                                     Item 1
//                                                                                                                         SupportedCSI-RS-Resource
//                                                                                                                             maxNumberTxPortsPerResource: p4 (1)
//                                                                                                                             maxNumberResourcesPerBand: 8
//                                                                                                                             totalNumberTxPortsPerBand: 32
//                                                                                                                     Item 2
//                                                                                                                         SupportedCSI-RS-Resource
//                                                                                                                             maxNumberTxPortsPerResource: p16 (4)
//                                                                                                                             maxNumberResourcesPerBand: 4
//                                                                                                                             totalNumberTxPortsPerBand: 64
//                                                                                                                     Item 3
//                                                                                                                         SupportedCSI-RS-Resource
//                                                                                                                             maxNumberTxPortsPerResource: p32 (6)
//                                                                                                                             maxNumberResourcesPerBand: 2
//                                                                                                                             totalNumberTxPortsPerBand: 64
//                                                                                                                 modes: mode1 (0)
//                                                                                                                 maxNumberCSI-RS-PerResourceSet: 4
//                                                                                                     csi-RS-IM-ReceptionForFeedback
//                                                                                                         maxConfigNumberNZP-CSI-RS-PerCC: 8
//                                                                                                         maxConfigNumberPortsAcrossNZP-CSI-RS-PerCC: 64
//                                                                                                         maxConfigNumberCSI-IM-PerCC: n8 (3)
//                                                                                                         maxNumberSimultaneousNZP-CSI-RS-PerCC: 4
//                                                                                                         totalNumberPortsSimultaneousNZP-CSI-RS-PerCC: 32
//                                                                                                     csi-ReportFramework
//                                                                                                         maxNumberPeriodicCSI-PerBWP-ForCSI-Report: 2
//                                                                                                         maxNumberAperiodicCSI-PerBWP-ForCSI-Report: 2
//                                                                                                         maxNumberSemiPersistentCSI-PerBWP-ForCSI-Report: 0
//                                                                                                         maxNumberPeriodicCSI-PerBWP-ForBeamReport: 2
//                                                                                                         maxNumberAperiodicCSI-PerBWP-ForBeamReport: 2
//                                                                                                         maxNumberAperiodicCSI-triggeringStatePerCC: n63 (4)
//                                                                                                         maxNumberSemiPersistentCSI-PerBWP-ForBeamReport: 0
//                                                                                                         simultaneousCSI-ReportsPerCC: 4
//                                                                                                     csi-RS-ForTracking
//                                                                                                         maxBurstLength: 2
//                                                                                                         maxSimultaneousResourceSetsPerCC: 1
//                                                                                                         maxConfiguredResourceSetsPerCC: 8
//                                                                                                         maxConfiguredResourceSetsAllCC: 16
//                                                                                                 multipleTCI: supported (0)
//                                                                                                 pusch-256QAM: supported (0)
//                                                                                                 ue-PowerClass: pc2 (1)
//                                                                                                 channelBWs-DL: fr1 (0)
//                                                                                                     fr1
//                                                                                                         scs-15kHz: 0000 [bit length 10, 6 LSB pad bits, 0000 0000  00.. .... decimal value 0]
//                                                                                                         scs-30kHz: 57c0 [bit length 10, 6 LSB pad bits, 0101 0111  11.. .... decimal value 351]
//                                                                                                         scs-60kHz: 0000 [bit length 10, 6 LSB pad bits, 0000 0000  00.. .... decimal value 0]
//                                                                                                 channelBWs-UL: fr1 (0)
//                                                                                                     fr1
//                                                                                                         scs-15kHz: 0000 [bit length 10, 6 LSB pad bits, 0000 0000  00.. .... decimal value 0]
//                                                                                                         scs-30kHz: 57c0 [bit length 10, 6 LSB pad bits, 0101 0111  11.. .... decimal value 351]
//                                                                                                         scs-60kHz: 0000 [bit length 10, 6 LSB pad bits, 0000 0000  00.. .... decimal value 0]
//                                                                                                 maxUplinkDutyCycle-PC2-FR1: n100 (4)
//                                                                                                 channelBWs-DL-v1590: fr1 (0)
//                                                                                                     fr1
//                                                                                                         scs-30kHz: 8000 [bit length 16, 1000 0000  0000 0000 decimal value 32768]
//                                                                                                 channelBWs-UL-v1590: fr1 (0)
//                                                                                                     fr1
//                                                                                                         scs-30kHz: 8000 [bit length 16, 1000 0000  0000 0000 decimal value 32768]
//                                                                                     supportedBandCombinationList: 1 item
//                                                                                         Item 0
//                                                                                             BandCombination
//                                                                                                 bandList: 1 item
//                                                                                                     Item 0
//                                                                                                         BandParameters: nr (1)
//                                                                                                             nr
//                                                                                                                 bandNR: 78
//                                                                                                                 ca-BandwidthClassDL-NR: a (0)
//                                                                                                                 ca-BandwidthClassUL-NR: a (0)
//                                                                                                 featureSetCombination: 0
//                                                                                                 powerClass-v1530: pc2 (0)
//                                                                                     appliedFreqBandListFilter: 1 item
//                                                                                         Item 0
//                                                                                             FreqBandInformation: bandInformationNR (1)
//                                                                                                 bandInformationNR
//                                                                                                     bandNR: 78
//                                                                                     supportedBandCombinationList-v1540: 1 item
//                                                                                         Item 0
//                                                                                             BandCombination-v1540
//                                                                                                 bandList-v1540: 1 item
//                                                                                                     Item 0
//                                                                                                         BandParameters-v1540
//                                                                                                             srs-TxSwitch
//                                                                                                                 supportedSRS-TxPortSwitch: t2r4 (2)
//                                                                                                 ca-ParametersNR-v1540
//                                                                                                     csi-RS-IM-ReceptionForFeedbackPerBandComb
//                                                                                                         maxNumberSimultaneousNZP-CSI-RS-ActBWP-AllCC: 8
//                                                                                                         totalNumberPortsSimultaneousNZP-CSI-RS-ActBWP-AllCC: 64
//                                                                                                     simultaneousCSI-ReportsAllCC: 8
//                                                                                 measAndMobParameters
//                                                                                     measAndMobParametersCommon
//                                                                                         ssb-RLM: supported (0)
//                                                                                         eventB-MeasAndReport: supported (0)
//                                                                                         handoverFDD-TDD: supported (0)
//                                                                                     measAndMobParametersXDD-Diff
//                                                                                         handoverInterF: supported (0)
//                                                                                     measAndMobParametersFRX-Diff
//                                                                                         ss-SINR-Meas: supported (0)
//                                                                                         handoverInterF: supported (0)
//                                                                                         simultaneousRxDataSSB-DiffNumerology: supported (0)
//                                                                                 featureSets
//                                                                                     featureSetsDownlink: 9 items
//                                                                                         Item 0
//                                                                                             FeatureSetDownlink
//                                                                                                 featureSetListPerDownlinkCC: 1 item
//                                                                                                     Item 0
//                                                                                                         FeatureSetDownlinkPerCC-Id: 1
//                                                                                                 ue-SpecificUL-DL-Assignment: supported (0)
//                                                                                         Item 1
//                                                                                             FeatureSetDownlink
//                                                                                                 featureSetListPerDownlinkCC: 1 item
//                                                                                                     Item 0
//                                                                                                         FeatureSetDownlinkPerCC-Id: 2
//                                                                                                 ue-SpecificUL-DL-Assignment: supported (0)
//                                                                                         Item 2
//                                                                                             FeatureSetDownlink
//                                                                                                 featureSetListPerDownlinkCC: 1 item
//                                                                                                     Item 0
//                                                                                                         FeatureSetDownlinkPerCC-Id: 3
//                                                                                                 ue-SpecificUL-DL-Assignment: supported (0)
//                                                                                         Item 3
//                                                                                             FeatureSetDownlink
//                                                                                                 featureSetListPerDownlinkCC: 1 item
//                                                                                                     Item 0
//                                                                                                         FeatureSetDownlinkPerCC-Id: 4
//                                                                                                 ue-SpecificUL-DL-Assignment: supported (0)
//                                                                                         Item 4
//                                                                                             FeatureSetDownlink
//                                                                                                 featureSetListPerDownlinkCC: 1 item
//                                                                                                     Item 0
//                                                                                                         FeatureSetDownlinkPerCC-Id: 5
//                                                                                                 ue-SpecificUL-DL-Assignment: supported (0)
//                                                                                         Item 5
//                                                                                             FeatureSetDownlink
//                                                                                                 featureSetListPerDownlinkCC: 1 item
//                                                                                                     Item 0
//                                                                                                         FeatureSetDownlinkPerCC-Id: 6
//                                                                                                 ue-SpecificUL-DL-Assignment: supported (0)
//                                                                                         Item 6
//                                                                                             FeatureSetDownlink
//                                                                                                 featureSetListPerDownlinkCC: 1 item
//                                                                                                     Item 0
//                                                                                                         FeatureSetDownlinkPerCC-Id: 7
//                                                                                                 ue-SpecificUL-DL-Assignment: supported (0)
//                                                                                         Item 7
//                                                                                             FeatureSetDownlink
//                                                                                                 featureSetListPerDownlinkCC: 1 item
//                                                                                                     Item 0
//                                                                                                         FeatureSetDownlinkPerCC-Id: 8
//                                                                                                 ue-SpecificUL-DL-Assignment: supported (0)
//                                                                                         Item 8
//                                                                                             FeatureSetDownlink
//                                                                                                 featureSetListPerDownlinkCC: 1 item
//                                                                                                     Item 0
//                                                                                                         FeatureSetDownlinkPerCC-Id: 9
//                                                                                                 ue-SpecificUL-DL-Assignment: supported (0)
//                                                                                     featureSetsDownlinkPerCC: 9 items
//                                                                                         Item 0
//                                                                                             FeatureSetDownlinkPerCC
//                                                                                                 supportedSubcarrierSpacingDL: kHz30 (1)
//                                                                                                 supportedBandwidthDL: fr1 (0)
//                                                                                                     fr1: mhz100 (10)
//                                                                                                 maxNumberMIMO-LayersPDSCH: fourLayers (1)
//                                                                                                 supportedModulationOrderDL: qam256 (5)
//                                                                                         Item 1
//                                                                                             FeatureSetDownlinkPerCC
//                                                                                                 supportedSubcarrierSpacingDL: kHz30 (1)
//                                                                                                 supportedBandwidthDL: fr1 (0)
//                                                                                                     fr1: mhz100 (10)
//                                                                                                 channelBW-90mhz: supported (0)
//                                                                                                 maxNumberMIMO-LayersPDSCH: fourLayers (1)
//                                                                                                 supportedModulationOrderDL: qam256 (5)
//                                                                                         Item 2
//                                                                                             FeatureSetDownlinkPerCC
//                                                                                                 supportedSubcarrierSpacingDL: kHz30 (1)
//                                                                                                 supportedBandwidthDL: fr1 (0)
//                                                                                                     fr1: mhz40 (6)
//                                                                                                 maxNumberMIMO-LayersPDSCH: fourLayers (1)
//                                                                                                 supportedModulationOrderDL: qam256 (5)
//                                                                                         Item 3
//                                                                                             FeatureSetDownlinkPerCC
//                                                                                                 supportedSubcarrierSpacingDL: kHz30 (1)
//                                                                                                 supportedBandwidthDL: fr1 (0)
//                                                                                                     fr1: mhz20 (3)
//                                                                                                 maxNumberMIMO-LayersPDSCH: fourLayers (1)
//                                                                                                 supportedModulationOrderDL: qam256 (5)
//                                                                                         Item 4
//                                                                                             FeatureSetDownlinkPerCC
//                                                                                                 supportedSubcarrierSpacingDL: kHz15 (0)
//                                                                                                 supportedBandwidthDL: fr1 (0)
//                                                                                                     fr1: mhz30 (5)
//                                                                                                 maxNumberMIMO-LayersPDSCH: twoLayers (0)
//                                                                                                 supportedModulationOrderDL: qam256 (5)
//                                                                                         Item 5
//                                                                                             FeatureSetDownlinkPerCC
//                                                                                                 supportedSubcarrierSpacingDL: kHz15 (0)
//                                                                                                 supportedBandwidthDL: fr1 (0)
//                                                                                                     fr1: mhz20 (3)
//                                                                                                 maxNumberMIMO-LayersPDSCH: twoLayers (0)
//                                                                                                 supportedModulationOrderDL: qam256 (5)
//                                                                                         Item 6
//                                                                                             FeatureSetDownlinkPerCC
//                                                                                                 supportedSubcarrierSpacingDL: kHz15 (0)
//                                                                                                 supportedBandwidthDL: fr1 (0)
//                                                                                                     fr1: mhz20 (3)
//                                                                                                 maxNumberMIMO-LayersPDSCH: fourLayers (1)
//                                                                                                 supportedModulationOrderDL: qam256 (5)
//                                                                                         Item 7
//                                                                                             FeatureSetDownlinkPerCC
//                                                                                                 supportedSubcarrierSpacingDL: kHz15 (0)
//                                                                                                 supportedBandwidthDL: fr1 (0)
//                                                                                                     fr1: mhz30 (5)
//                                                                                                 maxNumberMIMO-LayersPDSCH: fourLayers (1)
//                                                                                                 supportedModulationOrderDL: qam256 (5)
//                                                                                         Item 8
//                                                                                             FeatureSetDownlinkPerCC
//                                                                                                 supportedSubcarrierSpacingDL: kHz15 (0)
//                                                                                                 supportedBandwidthDL: fr1 (0)
//                                                                                                     fr1: mhz40 (6)
//                                                                                                 maxNumberMIMO-LayersPDSCH: fourLayers (1)
//                                                                                                 supportedModulationOrderDL: qam256 (5)
//                                                                                     featureSetsUplink: 9 items
//                                                                                         Item 0
//                                                                                             FeatureSetUplink
//                                                                                                 featureSetListPerUplinkCC: 1 item
//                                                                                                     Item 0
//                                                                                                         FeatureSetUplinkPerCC-Id: 1
//                                                                                                 supportedSRS-Resources
//                                                                                                     maxNumberAperiodicSRS-PerBWP: n16 (4)
//                                                                                                     maxNumberAperiodicSRS-PerBWP-PerSlot: 6
//                                                                                                     maxNumberPeriodicSRS-PerBWP: n16 (4)
//                                                                                                     maxNumberPeriodicSRS-PerBWP-PerSlot: 6
//                                                                                                     maxNumberSemiPersistentSRS-PerBWP: n2 (1)
//                                                                                                     maxNumberSemiPersistentSRS-PerBWP-PerSlot: 2
//                                                                                                     maxNumberSRS-Ports-PerResource: n2 (1)
//                                                                                         Item 1
//                                                                                             FeatureSetUplink
//                                                                                                 featureSetListPerUplinkCC: 1 item
//                                                                                                     Item 0
//                                                                                                         FeatureSetUplinkPerCC-Id: 2
//                                                                                                 supportedSRS-Resources
//                                                                                                     maxNumberAperiodicSRS-PerBWP: n16 (4)
//                                                                                                     maxNumberAperiodicSRS-PerBWP-PerSlot: 6
//                                                                                                     maxNumberPeriodicSRS-PerBWP: n16 (4)
//                                                                                                     maxNumberPeriodicSRS-PerBWP-PerSlot: 6
//                                                                                                     maxNumberSemiPersistentSRS-PerBWP: n2 (1)
//                                                                                                     maxNumberSemiPersistentSRS-PerBWP-PerSlot: 2
//                                                                                                     maxNumberSRS-Ports-PerResource: n2 (1)
//                                                                                         Item 2
//                                                                                             FeatureSetUplink
//                                                                                                 featureSetListPerUplinkCC: 1 item
//                                                                                                     Item 0
//                                                                                                         FeatureSetUplinkPerCC-Id: 3
//                                                                                                 supportedSRS-Resources
//                                                                                                     maxNumberAperiodicSRS-PerBWP: n16 (4)
//                                                                                                     maxNumberAperiodicSRS-PerBWP-PerSlot: 6
//                                                                                                     maxNumberPeriodicSRS-PerBWP: n16 (4)
//                                                                                                     maxNumberPeriodicSRS-PerBWP-PerSlot: 6
//                                                                                                     maxNumberSemiPersistentSRS-PerBWP: n2 (1)
//                                                                                                     maxNumberSemiPersistentSRS-PerBWP-PerSlot: 2
//                                                                                                     maxNumberSRS-Ports-PerResource: n1 (0)
//                                                                                         Item 3
//                                                                                             FeatureSetUplink
//                                                                                                 featureSetListPerUplinkCC: 1 item
//                                                                                                     Item 0
//                                                                                                         FeatureSetUplinkPerCC-Id: 4
//                                                                                                 supportedSRS-Resources
//                                                                                                     maxNumberAperiodicSRS-PerBWP: n16 (4)
//                                                                                                     maxNumberAperiodicSRS-PerBWP-PerSlot: 6
//                                                                                                     maxNumberPeriodicSRS-PerBWP: n16 (4)
//                                                                                                     maxNumberPeriodicSRS-PerBWP-PerSlot: 6
//                                                                                                     maxNumberSemiPersistentSRS-PerBWP: n2 (1)
//                                                                                                     maxNumberSemiPersistentSRS-PerBWP-PerSlot: 2
//                                                                                                     maxNumberSRS-Ports-PerResource: n1 (0)
//                                                                                         Item 4
//                                                                                             FeatureSetUplink
//                                                                                                 featureSetListPerUplinkCC: 1 item
//                                                                                                     Item 0
//                                                                                                         FeatureSetUplinkPerCC-Id: 5
//                                                                                                 supportedSRS-Resources
//                                                                                                     maxNumberAperiodicSRS-PerBWP: n16 (4)
//                                                                                                     maxNumberAperiodicSRS-PerBWP-PerSlot: 6
//                                                                                                     maxNumberPeriodicSRS-PerBWP: n16 (4)
//                                                                                                     maxNumberPeriodicSRS-PerBWP-PerSlot: 6
//                                                                                                     maxNumberSemiPersistentSRS-PerBWP: n2 (1)
//                                                                                                     maxNumberSemiPersistentSRS-PerBWP-PerSlot: 2
//                                                                                                     maxNumberSRS-Ports-PerResource: n1 (0)
//                                                                                         Item 5
//                                                                                             FeatureSetUplink
//                                                                                                 featureSetListPerUplinkCC: 1 item
//                                                                                                     Item 0
//                                                                                                         FeatureSetUplinkPerCC-Id: 6
//                                                                                                 supportedSRS-Resources
//                                                                                                     maxNumberAperiodicSRS-PerBWP: n16 (4)
//                                                                                                     maxNumberAperiodicSRS-PerBWP-PerSlot: 6
//                                                                                                     maxNumberPeriodicSRS-PerBWP: n16 (4)
//                                                                                                     maxNumberPeriodicSRS-PerBWP-PerSlot: 6
//                                                                                                     maxNumberSemiPersistentSRS-PerBWP: n2 (1)
//                                                                                                     maxNumberSemiPersistentSRS-PerBWP-PerSlot: 2
//                                                                                                     maxNumberSRS-Ports-PerResource: n1 (0)
//                                                                                         Item 6
//                                                                                             FeatureSetUplink
//                                                                                                 featureSetListPerUplinkCC: 1 item
//                                                                                                     Item 0
//                                                                                                         FeatureSetUplinkPerCC-Id: 7
//                                                                                                 supportedSRS-Resources
//                                                                                                     maxNumberAperiodicSRS-PerBWP: n16 (4)
//                                                                                                     maxNumberAperiodicSRS-PerBWP-PerSlot: 6
//                                                                                                     maxNumberPeriodicSRS-PerBWP: n16 (4)
//                                                                                                     maxNumberPeriodicSRS-PerBWP-PerSlot: 6
//                                                                                                     maxNumberSemiPersistentSRS-PerBWP: n2 (1)
//                                                                                                     maxNumberSemiPersistentSRS-PerBWP-PerSlot: 2
//                                                                                                     maxNumberSRS-Ports-PerResource: n1 (0)
//                                                                                         Item 7
//                                                                                             FeatureSetUplink
//                                                                                                 featureSetListPerUplinkCC: 1 item
//                                                                                                     Item 0
//                                                                                                         FeatureSetUplinkPerCC-Id: 8
//                                                                                                 supportedSRS-Resources
//                                                                                                     maxNumberAperiodicSRS-PerBWP: n16 (4)
//                                                                                                     maxNumberAperiodicSRS-PerBWP-PerSlot: 6
//                                                                                                     maxNumberPeriodicSRS-PerBWP: n16 (4)
//                                                                                                     maxNumberPeriodicSRS-PerBWP-PerSlot: 6
//                                                                                                     maxNumberSemiPersistentSRS-PerBWP: n2 (1)
//                                                                                                     maxNumberSemiPersistentSRS-PerBWP-PerSlot: 2
//                                                                                                     maxNumberSRS-Ports-PerResource: n1 (0)
//                                                                                         Item 8
//                                                                                             FeatureSetUplink
//                                                                                                 featureSetListPerUplinkCC: 1 item
//                                                                                                     Item 0
//                                                                                                         FeatureSetUplinkPerCC-Id: 9
//                                                                                                 supportedSRS-Resources
//                                                                                                     maxNumberAperiodicSRS-PerBWP: n16 (4)
//                                                                                                     maxNumberAperiodicSRS-PerBWP-PerSlot: 6
//                                                                                                     maxNumberPeriodicSRS-PerBWP: n16 (4)
//                                                                                                     maxNumberPeriodicSRS-PerBWP-PerSlot: 6
//                                                                                                     maxNumberSemiPersistentSRS-PerBWP: n2 (1)
//                                                                                                     maxNumberSemiPersistentSRS-PerBWP-PerSlot: 2
//                                                                                                     maxNumberSRS-Ports-PerResource: n1 (0)
//                                                                                     featureSetsUplinkPerCC: 9 items
//                                                                                         Item 0
//                                                                                             FeatureSetUplinkPerCC
//                                                                                                 supportedSubcarrierSpacingUL: kHz30 (1)
//                                                                                                 supportedBandwidthUL: fr1 (0)
//                                                                                                     fr1: mhz100 (10)
//                                                                                                 mimo-CB-PUSCH
//                                                                                                     maxNumberMIMO-LayersCB-PUSCH: twoLayers (1)
//                                                                                                     maxNumberSRS-ResourcePerSet: 1
//                                                                                                 supportedModulationOrderUL: qam256 (5)
//                                                                                         Item 1
//                                                                                             FeatureSetUplinkPerCC
//                                                                                                 supportedSubcarrierSpacingUL: kHz30 (1)
//                                                                                                 supportedBandwidthUL: fr1 (0)
//                                                                                                     fr1: mhz100 (10)
//                                                                                                 channelBW-90mhz: supported (0)
//                                                                                                 mimo-CB-PUSCH
//                                                                                                     maxNumberMIMO-LayersCB-PUSCH: twoLayers (1)
//                                                                                                     maxNumberSRS-ResourcePerSet: 1
//                                                                                                 supportedModulationOrderUL: qam256 (5)
//                                                                                         Item 2
//                                                                                             FeatureSetUplinkPerCC
//                                                                                                 supportedSubcarrierSpacingUL: kHz30 (1)
//                                                                                                 supportedBandwidthUL: fr1 (0)
//                                                                                                     fr1: mhz40 (6)
//                                                                                                 mimo-CB-PUSCH
//                                                                                                     maxNumberMIMO-LayersCB-PUSCH: oneLayer (0)
//                                                                                                     maxNumberSRS-ResourcePerSet: 1
//                                                                                                 supportedModulationOrderUL: qam256 (5)
//                                                                                         Item 3
//                                                                                             FeatureSetUplinkPerCC
//                                                                                                 supportedSubcarrierSpacingUL: kHz30 (1)
//                                                                                                 supportedBandwidthUL: fr1 (0)
//                                                                                                     fr1: mhz20 (3)
//                                                                                                 mimo-CB-PUSCH
//                                                                                                     maxNumberMIMO-LayersCB-PUSCH: oneLayer (0)
//                                                                                                     maxNumberSRS-ResourcePerSet: 1
//                                                                                                 supportedModulationOrderUL: qam256 (5)
//                                                                                         Item 4
//                                                                                             FeatureSetUplinkPerCC
//                                                                                                 supportedSubcarrierSpacingUL: kHz15 (0)
//                                                                                                 supportedBandwidthUL: fr1 (0)
//                                                                                                     fr1: mhz30 (5)
//                                                                                                 mimo-CB-PUSCH
//                                                                                                     maxNumberMIMO-LayersCB-PUSCH: oneLayer (0)
//                                                                                                     maxNumberSRS-ResourcePerSet: 1
//                                                                                                 supportedModulationOrderUL: qam256 (5)
//                                                                                         Item 5
//                                                                                             FeatureSetUplinkPerCC
//                                                                                                 supportedSubcarrierSpacingUL: kHz15 (0)
//                                                                                                 supportedBandwidthUL: fr1 (0)
//                                                                                                     fr1: mhz20 (3)
//                                                                                                 mimo-CB-PUSCH
//                                                                                                     maxNumberMIMO-LayersCB-PUSCH: oneLayer (0)
//                                                                                                     maxNumberSRS-ResourcePerSet: 1
//                                                                                                 supportedModulationOrderUL: qam256 (5)
//                                                                                         Item 6
//                                                                                             FeatureSetUplinkPerCC
//                                                                                                 supportedSubcarrierSpacingUL: kHz15 (0)
//                                                                                                 supportedBandwidthUL: fr1 (0)
//                                                                                                     fr1: mhz40 (6)
//                                                                                                 mimo-CB-PUSCH
//                                                                                                     maxNumberMIMO-LayersCB-PUSCH: oneLayer (0)
//                                                                                                     maxNumberSRS-ResourcePerSet: 1
//                                                                                                 supportedModulationOrderUL: qam256 (5)
//                                                                                         Item 7
//                                                                                             FeatureSetUplinkPerCC
//                                                                                                 supportedSubcarrierSpacingUL: kHz30 (1)
//                                                                                                 supportedBandwidthUL: fr1 (0)
//                                                                                                     fr1: mhz100 (10)
//                                                                                                 mimo-CB-PUSCH
//                                                                                                     maxNumberMIMO-LayersCB-PUSCH: oneLayer (0)
//                                                                                                     maxNumberSRS-ResourcePerSet: 1
//                                                                                                 supportedModulationOrderUL: qam256 (5)
//                                                                                         Item 8
//                                                                                             FeatureSetUplinkPerCC
//                                                                                                 supportedSubcarrierSpacingUL: kHz30 (1)
//                                                                                                 supportedBandwidthUL: fr1 (0)
//                                                                                                     fr1: mhz100 (10)
//                                                                                                 channelBW-90mhz: supported (0)
//                                                                                                 mimo-CB-PUSCH
//                                                                                                     maxNumberMIMO-LayersCB-PUSCH: oneLayer (0)
//                                                                                                     maxNumberSRS-ResourcePerSet: 1
//                                                                                                 supportedModulationOrderUL: qam256 (5)
//                                                                                     featureSetsDownlink-v1540: 9 items
//                                                                                         Item 0
//                                                                                             FeatureSetDownlink-v1540
//                                                                                                 twoFL-DMRS-TwoAdditionalDMRS-DL: supported (0)
//                                                                                         Item 1
//                                                                                             FeatureSetDownlink-v1540
//                                                                                                 twoFL-DMRS-TwoAdditionalDMRS-DL: supported (0)
//                                                                                         Item 2
//                                                                                             FeatureSetDownlink-v1540
//                                                                                                 twoFL-DMRS-TwoAdditionalDMRS-DL: supported (0)
//                                                                                         Item 3
//                                                                                             FeatureSetDownlink-v1540
//                                                                                                 twoFL-DMRS-TwoAdditionalDMRS-DL: supported (0)
//                                                                                         Item 4
//                                                                                             FeatureSetDownlink-v1540
//                                                                                                 additionalDMRS-DL-Alt: supported (0)
//                                                                                                 twoFL-DMRS-TwoAdditionalDMRS-DL: supported (0)
//                                                                                         Item 5
//                                                                                             FeatureSetDownlink-v1540
//                                                                                                 additionalDMRS-DL-Alt: supported (0)
//                                                                                                 twoFL-DMRS-TwoAdditionalDMRS-DL: supported (0)
//                                                                                         Item 6
//                                                                                             FeatureSetDownlink-v1540
//                                                                                                 additionalDMRS-DL-Alt: supported (0)
//                                                                                                 twoFL-DMRS-TwoAdditionalDMRS-DL: supported (0)
//                                                                                         Item 7
//                                                                                             FeatureSetDownlink-v1540
//                                                                                                 additionalDMRS-DL-Alt: supported (0)
//                                                                                                 twoFL-DMRS-TwoAdditionalDMRS-DL: supported (0)
//                                                                                         Item 8
//                                                                                             FeatureSetDownlink-v1540
//                                                                                                 additionalDMRS-DL-Alt: supported (0)
//                                                                                                 twoFL-DMRS-TwoAdditionalDMRS-DL: supported (0)
//                                                                                 featureSetCombinations: 1 item
//                                                                                     Item 0
//                                                                                         FeatureSetCombination: 1 item
//                                                                                             Item 0
//                                                                                                 FeatureSetsPerBand: 1 item
//                                                                                                     Item 0
//                                                                                                         FeatureSet: nr (1)
//                                                                                                             nr
//                                                                                                                 downlinkSetNR: 2
//                                                                                                                 uplinkSetNR: 2
//                                                                                 nonCriticalExtension
//                                                                                     inactiveState: supported (0)
//                                                                                     nonCriticalExtension
//                                                                                         ims-Parameters
//                                                                                             ims-ParametersFRX-Diff
//                                                                                                 voiceOverNR: supported (0)
//                         Item 10: id-NAS-PDU
//                             ProtocolIE-Field
//                                 id: id-NAS-PDU (38)
//                                 criticality: ignore (1)
//                                 value
//                                     NAS-PDU: 7e02dea68abe037e004e5002020026020000
//                                         Non-Access-Stratum 5GS (NAS)PDU
//                                             Security protected NAS 5GS message
//                                                 Extended protocol discriminator: 5G mobility management messages (126)
//                                                 0000 .... = Spare Half Octet: 0
//                                                 .... 0010 = Security header type: Integrity protected and ciphered (2)
//                                                 Message authentication code: 0xdea68abe
//                                                 Sequence number: 3
//                                             Plain NAS 5GS Message
//                                                 Extended protocol discriminator: 5G mobility management messages (126)
//                                                 0000 .... = Spare Half Octet: 0
//                                                 .... 0000 = Security header type: Plain NAS message, not security protected (0)
//                                                 Message type: Service accept (0x4e)
//                                                 PDU session status
//                                                     Element ID: 0x50
//                                                     Length: 2
//                                                     0... .... = PSI(7): PDU SESSION INACTIVE
//                                                     .0.. .... = PSI(6): PDU SESSION INACTIVE
//                                                     ..0. .... = PSI(5): PDU SESSION INACTIVE
//                                                     ...0 .... = PSI(4): PDU SESSION INACTIVE
//                                                     .... 0... = PSI(3): PDU SESSION INACTIVE
//                                                     .... .0.. = PSI(2): PDU SESSION INACTIVE
//                                                     .... ..1. = PSI(1): Not PDU SESSION INACTIVE
//                                                     .... ...0 = Spare: False
//                                                     0... .... = PSI(15): PDU SESSION INACTIVE
//                                                     .0.. .... = PSI(14): PDU SESSION INACTIVE
//                                                     ..0. .... = PSI(13): PDU SESSION INACTIVE
//                                                     ...0 .... = PSI(12): PDU SESSION INACTIVE
//                                                     .... 0... = PSI(11): PDU SESSION INACTIVE
//                                                     .... .0.. = PSI(10): PDU SESSION INACTIVE
//                                                     .... ..0. = PSI(9): PDU SESSION INACTIVE
//                                                     .... ...0 = PSI(8): PDU SESSION INACTIVE
//                                                 PDU session reactivation result
//                                                     Element ID: 0x26
//                                                     Length: 2
//                                                     0... .... = PSI(7): 0
//                                                     .0.. .... = PSI(6): 0
//                                                     ..0. .... = PSI(5): 0
//                                                     ...0 .... = PSI(4): 0
//                                                     .... 0... = PSI(3): 0
//                                                     .... .0.. = PSI(2): 0
//                                                     .... ..0. = PSI(1): 0
//                                                     .... ...0 = PSI(0) Spare: 0
//                                                     0... .... = PSI(15): 0
//                                                     .0.. .... = PSI(14): 0
//                                                     ..0. .... = PSI(13): 0
//                                                     ...0 .... = PSI(12): 0
//                                                     .... 0... = PSI(11): 0
//                                                     .... .0.. = PSI(10): 0
//                                                     .... ..0. = PSI(9): 0
//                                                     .... ...0 = PSI(8): 0

func TestNgapInitialContextSetupRequestDecodeEncode(t *testing.T) {
	input := []byte{0x0, 0xe, 0x0, 0x81, 0xe7, 0x0, 0x0, 0xb, 0x0, 0xa, 0x0, 0x3, 0x20, 0x71, 0x92, 0x0, 0x55, 0x0, 0x3, 0x40, 0x1, 0xc5, 0x0, 0x6e, 0x0, 0xa, 0xc, 0x77,
		0x35, 0x94, 0x0, 0x30, 0x77, 0x35, 0x94, 0x0, 0x0, 0x1c, 0x0, 0x7, 0x0, 0x64, 0xf0, 0x2, 0xca, 0xfe, 0x1, 0x0, 0x47, 0x0, 0x39, 0x0, 0x0, 0x1, 0x40, 0x20, 0x0,
		0x0, 0x1, 0x30, 0x0, 0x0, 0x4, 0x0, 0x82, 0x0, 0xa, 0xc, 0x77, 0x35, 0x94, 0x0, 0x30, 0x77, 0x35, 0x94, 0x0, 0x0, 0x8b, 0x0, 0xa, 0x1, 0xf0, 0xc0, 0xa8, 0x58,
		0xc8, 0x0, 0x0, 0x0, 0xd, 0x0, 0x86, 0x0, 0x1, 0x0, 0x0, 0x88, 0x0, 0x8, 0x0, 0x1, 0x0, 0x80, 0x9, 0x59, 0x39, 0x0, 0x0, 0x0, 0x0, 0x5, 0x2, 0x1, 0x0, 0x0, 0x1,
		0x0, 0x77, 0x0, 0x9, 0x1c, 0x0, 0xe, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x5e, 0x0, 0x20, 0xfa, 0xc7, 0x8a, 0xec, 0xfa, 0xa1, 0x7b, 0x2e, 0x6d, 0x49, 0x47, 0x1e,
		0xb3, 0x10, 0xea, 0x1e, 0x5, 0xad, 0x5e, 0xbd, 0x6d, 0xdc, 0xc3, 0x41, 0xb0, 0xdd, 0x67, 0x9a, 0x19, 0xd5, 0x40, 0x55, 0x0, 0x24, 0x40, 0x4, 0x0, 0x64, 0xf0,
		0x2, 0x0, 0x75, 0x40, 0x81, 0x22, 0x81, 0x20, 0x4, 0x8, 0xe8, 0x88, 0x11, 0xae, 0x1a, 0x5, 0x38, 0x5, 0x74, 0xf7, 0xa0, 0x30, 0x20, 0x0, 0x2c, 0xa, 0x2, 0x41,
		0x0, 0x10, 0x18, 0x9, 0x31, 0x60, 0x0, 0x98, 0x35, 0x3, 0x4, 0xd9, 0x6, 0x1c, 0xf9, 0x86, 0x3c, 0xa1, 0x60, 0x70, 0x4c, 0x2, 0x3, 0x11, 0xc0, 0xa, 0x83, 0x62,
		0x6e, 0xb0, 0x46, 0x10, 0xd0, 0x40, 0x83, 0xa4, 0x2, 0x2c, 0xb6, 0x4c, 0x15, 0xd, 0xe, 0x7c, 0x47, 0x1e, 0x81, 0x9f, 0x60, 0x4f, 0x8c, 0x73, 0xe6, 0x18, 0xf2,
		0x85, 0x81, 0xc0, 0xe1, 0xe0, 0xb8, 0x0, 0xaf, 0x80, 0xe, 0x0, 0x2b, 0xe0, 0x0, 0x39, 0x1, 0xc0, 0x6, 0xca, 0x0, 0x0, 0xa0, 0x0, 0x0, 0x1, 0x8, 0x38, 0x9a,
		0x0, 0x0, 0x0, 0x0, 0x40, 0x4d, 0x5, 0x1, 0xa0, 0x18, 0x11, 0x36, 0x39, 0xf0, 0xfd, 0x2, 0x80, 0x38, 0x10, 0xc, 0x3, 0x1, 0x80, 0x2a, 0x3, 0x0, 0x3, 0x1,
		0xf0, 0x20, 0x1, 0x0, 0x0, 0x0, 0x0, 0x80, 0x0, 0x1, 0x0, 0x40, 0x0, 0x1, 0x0, 0x20, 0x0, 0x0, 0xc0, 0x10, 0x0, 0x0, 0x80, 0x8, 0x0, 0x0, 0x50, 0x4, 0x0,
		0x0, 0x30, 0x2, 0x0, 0x0, 0x1c, 0x1, 0x0, 0x0, 0x10, 0x4, 0x32, 0xa6, 0xf2, 0xa6, 0xb2, 0x66, 0xb2, 0x36, 0xb0, 0x52, 0xb0, 0x32, 0xb0, 0x36, 0xb0, 0x56,
		0xb0, 0x66, 0x81, 0x0, 0x80, 0x0, 0x4, 0xb2, 0x92, 0x82, 0x0, 0x0, 0x32, 0xca, 0x4a, 0x8, 0x0, 0x1, 0x4b, 0x29, 0x20, 0x20, 0x0, 0x7, 0x2c, 0xa4, 0x80, 0x80,
		0x0, 0x24, 0xb2, 0x92, 0x2, 0x0, 0x0, 0xb2, 0xca, 0x48, 0x8, 0x0, 0x3, 0x4b, 0x29, 0x20, 0x20, 0x0, 0xf, 0x2c, 0xa4, 0x80, 0x80, 0x0, 0x44, 0xb2, 0x92, 0x1,
		0xa, 0x55, 0x57, 0x4a, 0xaa, 0xa9, 0x34, 0x55, 0x23, 0x8a, 0xa0, 0xb1, 0x54, 0xe, 0x2a, 0x83, 0x45, 0x52, 0xa8, 0xba, 0x55, 0x14, 0x4, 0x32, 0x1, 0x4, 0x2,
		0x1, 0x0, 0x80, 0xc0, 0x60, 0x30, 0x18, 0xc, 0x0, 0x0, 0x0, 0x8, 0x2, 0x0, 0x41, 0x48, 0x14, 0x0, 0x0, 0x26, 0x40, 0x13, 0x12, 0x7e, 0x2, 0xde, 0xa6, 0x8a,
		0xbe, 0x3, 0x7e, 0x0, 0x4e, 0x50, 0x2, 0x2, 0x0, 0x26, 0x2, 0x0, 0x0}
	// decode
	buf1 := goruntime.NewBitBufferFromBytes(input, goruntime.APER)
	var decoded ngap.NGAP_PDU
	require.NoError(t, decoded.Decode(buf1))
	require.Equal(t, ngap.ProcedureCode(ngap.ProcedureCode_id_InitialContextSetup), decoded.InitiatingMessage.ProcedureCode)
	require.Equal(t, ngap.CriticalityReject, decoded.InitiatingMessage.Criticality)
	require.Equal(t, ngap.InitiatingMessageValuePresentInitialContextSetupRequest, decoded.InitiatingMessage.Value.Present)
	require.NotNil(t, decoded.InitiatingMessage.Value.InitialContextSetupRequest)
	require.NotEmpty(t, decoded.InitiatingMessage.Value.InitialContextSetupRequest.ProtocolIEs)

	expectedJson := `{
  "Present": 1,
  "InitiatingMessage": {
    "ProcedureCode": 14,
    "Value": {
      "Present": 25,
      "InitialContextSetupRequest": {
        "ProtocolIEs": [
          {
            "Id": 10,
            "Value": {
              "AMF_UE_NGAP_ID": 29074
            }
          },
          {
            "Id": 85,
            "Value": {
              "Present": 1,
              "RAN_UE_NGAP_ID": 453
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
            "Id": 28,
            "Value": {
              "Present": 5,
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
          },
          {
            "Id": 71,
            "Value": {
              "Present": 6,
              "PDUSessionResourceSetupListCxtReq": [
                {
                  "PDUSessionID": 1,
                  "S_NSSAI": {
                    "SST": "AQ==",
                    "SDPresent": true,
                    "SD": "AAAB"
                  },
                  "PDUSessionResourceSetupRequestTransfer": {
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
              "Present": 7,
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
            "Id": 119,
            "Value": {
              "Present": 8,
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
            "Id": 94,
            "Value": {
              "Present": 9,
              "SecurityKey": {
                "Data": "+seK7Pqhey5tSUcesxDqHgWtXr1t3MNBsN1nmhnVQFU=",
                "BitLen": 256
              }
            }
          },
          {
            "Id": 36,
            "Criticality": 1,
            "Value": {
              "Present": 11,
              "MobilityRestrictionList": {
                "ServingPLMN": "ZPAC"
              }
            }
          },
          {
            "Id": 117,
            "Criticality": 1,
            "Value": {
              "Present": 12,
              "UERadioCapability": "BAjoiBGuGgU4BXT3oDAgACwKAkEAEBgJMWAAmDUDBNkGHPmGPKFgcEwCAxHACoNibrBGENBAg6QCLLZMFQ0OfEcegZ9gT4xz5hjyhYHA4eC4AK+ADgAr4AA5AcAGygAAoAAAAQg4mgAAAABATQUBoBgRNjnw/QKAOBAMAwGAKgMAAwHwIAEAAAAAgAABAEAAAQAgAADAEAAAgAgAAFAEAAAwAgAAHAEAABAEMqbyprJmsjawUrAysDawVrBmgQCAAASykoIAADLKSggAAUspICAAByykgIAAJLKSAgAAsspICAADSykgIAAPLKSAgABEspIBClVXSqqpNFUjiqCxVA4qg0VSqLpVFAQyAQQCAQCAwGAwGAwAAAAIAgBBSBQA"
            }
          },
          {
            "Id": 38,
            "Criticality": 1,
            "Value": {
              "Present": 15,
              "NAS_PDU": "fgLepoq+A34ATlACAgAmAgAA"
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
