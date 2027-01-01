package rrc

import (
	rrc "codeup.aliyun.com/radionxt/Asn1Codec/gen/go/rrc_5g"
	"codeup.aliyun.com/radionxt/Asn1Codec/runtime/goruntime"
	"encoding/json"
	"os"
	"testing"

	"github.com/stretchr/testify/require"
)

// NR Radio Resource Control (RRC) protocol
//     DL-DCCH-Message
//         message: c1 (0)
//             c1: rrcReconfiguration (0)
//                 rrcReconfiguration
//                     rrc-TransactionIdentifier: 0
//                     criticalExtensions: rrcReconfiguration (0)
//                         rrcReconfiguration
//                             radioBearerConfig
//                                 srb-ToAddModList: 1 item
//                                     Item 0
//                                         SRB-ToAddMod
//                                             srb-Identity: 2
//                                 drb-ToAddModList: 1 item
//                                     Item 0
//                                         DRB-ToAddMod
//                                             cnAssociation: sdap-Config (1)
//                                                 sdap-Config
//                                                     pdu-Session: 1
//                                                     sdap-HeaderDL: absent (1)
//                                                     sdap-HeaderUL: present (0)
//                                                     ..1. .... defaultDRB: True
//                                                     mappedQoS-FlowsToAdd: 1 item
//                                                         Item 0
//                                                             QFI: 1
//                                             drb-Identity: 1
//                                             pdcp-Config
//                                                 drb
//                                                     discardTimer: ms1500 (14)
//                                                     pdcp-SN-SizeUL: len18bits (1)
//                                                     pdcp-SN-SizeDL: len18bits (1)
//                                                     headerCompression: notUsed (0)
//                                                         notUsed: NULL
//                                                     statusReportRequired: true (0)
//                                                 t-Reordering: ms120 (15)
//                             measConfig
//                                 measObjectToAddModList: 1 item
//                                     Item 0
//                                         MeasObjectToAddMod
//                                             measObjectId: 1
//                                             measObject: measObjectNR (0)
//                                                 measObjectNR
//                                                     ssbFrequency: 635328
//                                                     ssbSubcarrierSpacing: kHz30 (1)
//                                                     smtc1
//                                                         periodicityAndOffset: sf20 (2)
//                                                             sf20: 0
//                                                         duration: sf1 (0)
//                                                     smtc2
//                                                         pci-List: 2 items
//                                                             Item 0
//                                                                 PhysCellId: 102
//                                                             Item 1
//                                                                 PhysCellId: 108
//                                                         periodicity: sf10 (1)
//                                                     refFreqCSI-RS: 634724
//                                                     referenceSignalConfig
//                                                         ssb-ConfigMobility
//                                                             ..1. .... deriveSSB-IndexFromCell: True
//                                                     nrofSS-BlocksToAverage: 2
//                                                     quantityConfigIndex: 1
//                                                     offsetMO
//                                                     cellsToAddModList: 2 items
//                                                         Item 0
//                                                             CellsToAddMod
//                                                                 physCellId: 102
//                                                                 cellIndividualOffset
//                                                         Item 1
//                                                             CellsToAddMod
//                                                                 physCellId: 108
//                                                                 cellIndividualOffset
//                                 reportConfigToAddModList: 1 item
//                                     Item 0
//                                         ReportConfigToAddMod
//                                             reportConfigId: 1
//                                             reportConfig: reportConfigNR (0)
//                                                 reportConfigNR
//                                                     reportType: eventTriggered (1)
//                                                         eventTriggered
//                                                             eventId: eventA3 (2)
//                                                                 eventA3
//                                                                     a3-Offset: rsrp (0)
//                                                                         rsrp: 2.0dB (4)
//                                                                     ..0. .... reportOnLeave: False
//                                                                     hysteresis: 1dB (2)
//                                                                     timeToTrigger: ms320 (8)
//                                                                     .... 0... useAllowedCellList: False
//                                                             rsType: ssb (0)
//                                                             reportInterval: ms240 (1)
//                                                             reportAmount: r1 (0)
//                                                             reportQuantityCell
//                                                                 .... .1.. rsrp: True
//                                                                 .... ..0. rsrq: False
//                                                                 .... ...0 sinr: False
//                                                             maxReportCells: 4
//                                                             ...1 .... includeBeamMeasurements: True
//                                                             reportAddNeighMeas: setup (0)
//                                 measIdToAddModList: 1 item
//                                     Item 0
//                                         MeasIdToAddMod
//                                             measId: 1
//                                             measObjectId: 1
//                                             reportConfigId: 1
//                                 s-MeasureConfig: ssb-RSRP (0)
//                                     ssb-RSRP: SS-RSRP < -156dBm (0)
//                                 quantityConfig
//                                     quantityConfigNR-List: 1 item
//                                         Item 0
//                                             QuantityConfigNR
//                                                 quantityConfigCell
//                                                     ssb-FilterConfig
//                                                     csi-RS-FilterConfig
//                                                 quantityConfigRS-Index
//                                                     ssb-FilterConfig
//                                                     csi-RS-FilterConfig
//                                     quantityConfigEUTRA
//                             nonCriticalExtension
//                                 masterCellGroup […]: 5c02b091117adca01061e800b1c031c15fd0020c15180f80311507a40020ca0924c0ca8008fffffff00000801ac37084200092216620404b200d600d72c80358035b5140e4881b230dc41235534881c001040c2050c1e9c409142c60d1c3c11008910027cc50200a7c850301
//                                     CellGroupConfig
//                                         cellGroupId: 0
//                                         rlc-BearerToAddModList: 2 items
//                                             Item 0
//                                                 RLC-BearerConfig
//                                                     logicalChannelIdentity: 2
//                                                     servedRadioBearer: srb-Identity (0)
//                                                         srb-Identity: 2
//                                                     rlc-Config: am (0)
//                                                         am
//                                                             ul-AM-RLC
//                                                                 sn-FieldLength: size12 (0)
//                                                                 t-PollRetransmit: ms45 (8)
//                                                                 pollPDU: infinity (23)
//                                                                 pollByte: infinity (43)
//                                                                 maxRetxThreshold: t4 (3)
//                                                             dl-AM-RLC
//                                                                 sn-FieldLength: size12 (0)
//                                                                 t-Reassembly: ms50 (10)
//                                                                 t-StatusProhibit: ms0 (0)
//                                                     mac-LogicalChannelConfig
//                                                         ul-SpecificParameters
//                                                             priority: 1
//                                                             prioritisedBitRate: infinity (15)
//                                                             bucketSizeDuration: ms100 (4)
//                                                             logicalChannelGroup: 0
//                                                             schedulingRequestID: 0
//                                                             .... .0.. logicalChannelSR-Mask: False
//                                                             .... ..0. logicalChannelSR-DelayTimerApplied: False
//                                             Item 1
//                                                 RLC-BearerConfig
//                                                     logicalChannelIdentity: 4
//                                                     servedRadioBearer: drb-Identity (1)
//                                                         drb-Identity: 1
//                                                     rlc-Config: am (0)
//                                                         am
//                                                             ul-AM-RLC
//                                                                 sn-FieldLength: size18 (1)
//                                                                 t-PollRetransmit: ms40 (7)
//                                                                 pollPDU: p4 (0)
//                                                                 pollByte: infinity (43)
//                                                                 maxRetxThreshold: t32 (7)
//                                                             dl-AM-RLC
//                                                                 sn-FieldLength: size18 (1)
//                                                                 t-Reassembly: ms40 (8)
//                                                                 t-StatusProhibit: ms0 (0)
//                                                     mac-LogicalChannelConfig
//                                                         ul-SpecificParameters
//                                                             priority: 1
//                                                             prioritisedBitRate: kBps128 (5)
//                                                             bucketSizeDuration: ms100 (4)
//                                                             logicalChannelGroup: 3
//                                                             schedulingRequestID: 0
//                                                             0... .... logicalChannelSR-Mask: False
//                                                             .0.. .... logicalChannelSR-DelayTimerApplied: False
//                                         mac-CellGroupConfig
//                                             schedulingRequestConfig
//                                                 schedulingRequestToAddModList: 1 item
//                                                     Item 0
//                                                         SchedulingRequestToAddMod
//                                                             schedulingRequestId: 0
//                                                             sr-TransMax: n32 (3)
//                                             bsr-Config
//                                                 periodicBSR-Timer: sf20 (4)
//                                                 retxBSR-Timer: sf320 (5)
//                                             tag-Config
//                                                 tag-ToAddModList: 1 item
//                                                     Item 0
//                                                         TAG
//                                                             tag-Id: 0
//                                                             timeAlignmentTimer: infinity (7)
//                                             phr-Config: setup (1)
//                                                 setup
//                                                     phr-PeriodicTimer: sf200 (4)
//                                                     phr-ProhibitTimer: sf100 (4)
//                                                     phr-Tx-PowerFactorChange: dB1 (0)
//                                                     ..0. .... multiplePHR: False
//                                                     ...0 .... dummy: False
//                                                     .... 0... phr-Type2OtherCell: False
//                                                     phr-ModeOtherCG: real (0)
//                                             .... ..0. skipUplinkTxDynamic: False
//                                         physicalCellGroupConfig
//                                             p-NR-FR1: 20 dBm
//                                             pdsch-HARQ-ACK-Codebook: dynamic (1)
//                                         spCellConfig
//                                             spCellConfigDedicated
//                                                 initialDownlinkBWP
//                                                     pdcch-Config: setup (1)
//                                                         setup
//                                                             controlResourceSetToAddModList: 1 item
//                                                                 Item 0
//                                                                     ControlResourceSet
//                                                                         controlResourceSetId: 1
//                                                                         frequencyDomainResources: ffffffe00000 [bit length 45, 3 LSB pad bits, 1111 1111  1111 1111  1111 1111  1110 0000  0000 0000  0000 0... decimal value 35184371826688]
//                                                                         duration: 1
//                                                                         cce-REG-MappingType: nonInterleaved (1)
//                                                                             nonInterleaved: NULL
//                                                                         precoderGranularity: sameAsREG-bundle (0)
//                                                                         pdcch-DMRS-ScramblingID: 107
//                                                             searchSpacesToAddModList: 1 item
//                                                                 Item 0
//                                                                     SearchSpace
//                                                                         searchSpaceId: 2
//                                                                         controlResourceSetId: 1
//                                                                         monitoringSlotPeriodicityAndOffset: sl1 (0)
//                                                                             sl1: NULL
//                                                                         monitoringSymbolsWithinSlot: 8000 [bit length 14, 2 LSB pad bits, 1000 0000  0000 00.. decimal value 8192]
//                                                                         nrofCandidates
//                                                                             aggregationLevel1: n4 (4)
//                                                                             aggregationLevel2: n4 (4)
//                                                                             aggregationLevel4: n4 (4)
//                                                                             aggregationLevel8: n2 (2)
//                                                                             aggregationLevel16: n0 (0)
//                                                                         searchSpaceType: ue-Specific (1)
//                                                                             ue-Specific
//                                                                                 dci-Formats: formats0-1-And-1-1 (1)
//                                                     pdsch-Config: setup (1)
//                                                         setup
//                                                             dmrs-DownlinkForPDSCH-MappingTypeA: setup (1)
//                                                                 setup
//                                                                     dmrs-AdditionalPosition: pos1 (1)
//                                                                     scramblingID0: 107
//                                                                     scramblingID1: 107
//                                                             dmrs-DownlinkForPDSCH-MappingTypeB: setup (1)
//                                                                 setup
//                                                                     dmrs-AdditionalPosition: pos1 (1)
//                                                                     scramblingID0: 107
//                                                                     scramblingID1: 107
//                                                             resourceAllocation: resourceAllocationType1 (1)
//                                                             pdsch-TimeDomainAllocationList: setup (1)
//                                                                 setup: 6 items
//                                                                     Item 0
//                                                                         PDSCH-TimeDomainResourceAllocation
//                                                                             mappingType: typeA (0)
//                                                                             startSymbolAndLength: 40
//                                                                     Item 1
//                                                                         PDSCH-TimeDomainResourceAllocation
//                                                                             mappingType: typeA (0)
//                                                                             startSymbolAndLength: 57
//                                                                     Item 2
//                                                                         PDSCH-TimeDomainResourceAllocation
//                                                                             mappingType: typeA (0)
//                                                                             startSymbolAndLength: 68
//                                                                     Item 3
//                                                                         PDSCH-TimeDomainResourceAllocation
//                                                                             mappingType: typeA (0)
//                                                                             startSymbolAndLength: 27
//                                                                     Item 4
//                                                                         PDSCH-TimeDomainResourceAllocation
//                                                                             mappingType: typeA (0)
//                                                                             startSymbolAndLength: 70
//                                                                     Item 5
//                                                                         PDSCH-TimeDomainResourceAllocation
//                                                                             mappingType: typeA (0)
//                                                                             startSymbolAndLength: 55
//                                                             rbg-Size: config1 (0)
//                                                             maxNrofCodeWordsScheduledByDCI: n1 (0)
//                                                             prb-BundlingType: staticBundling (0)
//                                                                 staticBundling
//                                                                     bundleSize: n4 (0)
//                                                 firstActiveDownlinkBWP-Id: 0
//                                                 uplinkConfig
//                                                     initialUplinkBWP
//                                                         pucch-Config: setup (1)
//                                                             setup
//                                                                 resourceSetToAddModList: 3 items
//                                                                     Item 0
//                                                                         PUCCH-ResourceSet
//                                                                             pucch-ResourceSetId: 0
//                                                                             resourceList: 8 items
//                                                                                 Item 0
//                                                                                     PUCCH-ResourceId: 0
//                                                                                 Item 1
//                                                                                     PUCCH-ResourceId: 1
//                                                                                 Item 2
//                                                                                     PUCCH-ResourceId: 2
//                                                                                 Item 3
//                                                                                     PUCCH-ResourceId: 3
//                                                                                 Item 4
//                                                                                     PUCCH-ResourceId: 4
//                                                                                 Item 5
//                                                                                     PUCCH-ResourceId: 5
//                                                                                 Item 6
//                                                                                     PUCCH-ResourceId: 6
//                                                                                 Item 7
//                                                                                     PUCCH-ResourceId: 7
//                                                                     Item 1
//                                                                         PUCCH-ResourceSet
//                                                                             pucch-ResourceSetId: 1
//                                                                             resourceList: 8 items
//                                                                                 Item 0
//                                                                                     PUCCH-ResourceId: 8
//                                                                                 Item 1
//                                                                                     PUCCH-ResourceId: 9
//                                                                                 Item 2
//                                                                                     PUCCH-ResourceId: 10
//                                                                                 Item 3
//                                                                                     PUCCH-ResourceId: 11
//                                                                                 Item 4
//                                                                                     PUCCH-ResourceId: 12
//                                                                                 Item 5
//                                                                                     PUCCH-ResourceId: 13
//                                                                                 Item 6
//                                                                                     PUCCH-ResourceId: 14
//                                                                                 Item 7
//                                                                                     PUCCH-ResourceId: 15
//                                                                             maxPayloadSize: 8
//                                                                     Item 2
//                                                                         PUCCH-ResourceSet
//                                                                             pucch-ResourceSetId: 2
//                                                                             resourceList: 1 item
//                                                                                 Item 0
//                                                                                     PUCCH-ResourceId: 17
//                                                                 resourceToAddModList: 18 items
//                                                                     Item 0
//                                                                         PUCCH-Resource
//                                                                             pucch-ResourceId: 0
//                                                                             startingPRB: 159
//                                                                             format: format1 (1)
//                                                                                 format1
//                                                                                     initialCyclicShift: 8
//                                                                                     nrofSymbols: 14
//                                                                                     startingSymbolIndex: 0
//                                                                                     timeDomainOCC: 2
//                                                                     Item 1
//                                                                         PUCCH-Resource
//                                                                             pucch-ResourceId: 1
//                                                                             startingPRB: 159
//                                                                             format: format1 (1)
//                                                                                 format1
//                                                                                     initialCyclicShift: 0
//                                                                                     nrofSymbols: 14
//                                                                                     startingSymbolIndex: 0
//                                                                                     timeDomainOCC: 3
//                                                                     Item 2
//                                                                         PUCCH-Resource
//                                                                             pucch-ResourceId: 2
//                                                                             startingPRB: 159
//                                                                             format: format1 (1)
//                                                                                 format1
//                                                                                     initialCyclicShift: 4
//                                                                                     nrofSymbols: 14
//                                                                                     startingSymbolIndex: 0
//                                                                                     timeDomainOCC: 3
//                                                                     Item 3
//                                                                         PUCCH-Resource
//                                                                             pucch-ResourceId: 3
//                                                                             startingPRB: 159
//                                                                             format: format1 (1)
//                                                                                 format1
//                                                                                     initialCyclicShift: 8
//                                                                                     nrofSymbols: 14
//                                                                                     startingSymbolIndex: 0
//                                                                                     timeDomainOCC: 3
//                                                                     Item 4
//                                                                         PUCCH-Resource
//                                                                             pucch-ResourceId: 4
//                                                                             startingPRB: 159
//                                                                             format: format1 (1)
//                                                                                 format1
//                                                                                     initialCyclicShift: 0
//                                                                                     nrofSymbols: 14
//                                                                                     startingSymbolIndex: 0
//                                                                                     timeDomainOCC: 4
//                                                                     Item 5
//                                                                         PUCCH-Resource
//                                                                             pucch-ResourceId: 5
//                                                                             startingPRB: 159
//                                                                             format: format1 (1)
//                                                                                 format1
//                                                                                     initialCyclicShift: 4
//                                                                                     nrofSymbols: 14
//                                                                                     startingSymbolIndex: 0
//                                                                                     timeDomainOCC: 4
//                                                                     Item 6
//                                                                         PUCCH-Resource
//                                                                             pucch-ResourceId: 6
//                                                                             startingPRB: 159
//                                                                             format: format1 (1)
//                                                                                 format1
//                                                                                     initialCyclicShift: 8
//                                                                                     nrofSymbols: 14
//                                                                                     startingSymbolIndex: 0
//                                                                                     timeDomainOCC: 4
//                                                                     Item 7
//                                                                         PUCCH-Resource
//                                                                             pucch-ResourceId: 7
//                                                                             startingPRB: 159
//                                                                             format: format1 (1)
//                                                                                 format1
//                                                                                     initialCyclicShift: 0
//                                                                                     nrofSymbols: 14
//                                                                                     startingSymbolIndex: 0
//                                                                                     timeDomainOCC: 5
//                                                                     Item 8
//                                                                         PUCCH-Resource
//                                                                             pucch-ResourceId: 8
//                                                                             startingPRB: 158
//                                                                             format: format2 (2)
//                                                                                 format2
//                                                                                     nrofPRBs: 1
//                                                                                     nrofSymbols: 2
//                                                                                     startingSymbolIndex: 0
//                                                                     Item 9
//                                                                         PUCCH-Resource
//                                                                             pucch-ResourceId: 9
//                                                                             startingPRB: 158
//                                                                             format: format2 (2)
//                                                                                 format2
//                                                                                     nrofPRBs: 1
//                                                                                     nrofSymbols: 2
//                                                                                     startingSymbolIndex: 2
//                                                                     Item 10
//                                                                         PUCCH-Resource
//                                                                             pucch-ResourceId: 10
//                                                                             startingPRB: 158
//                                                                             format: format2 (2)
//                                                                                 format2
//                                                                                     nrofPRBs: 1
//                                                                                     nrofSymbols: 2
//                                                                                     startingSymbolIndex: 4
//                                                                     Item 11
//                                                                         PUCCH-Resource
//                                                                             pucch-ResourceId: 11
//                                                                             startingPRB: 158
//                                                                             format: format2 (2)
//                                                                                 format2
//                                                                                     nrofPRBs: 1
//                                                                                     nrofSymbols: 2
//                                                                                     startingSymbolIndex: 6
//                                                                     Item 12
//                                                                         PUCCH-Resource
//                                                                             pucch-ResourceId: 12
//                                                                             startingPRB: 158
//                                                                             format: format2 (2)
//                                                                                 format2
//                                                                                     nrofPRBs: 1
//                                                                                     nrofSymbols: 2
//                                                                                     startingSymbolIndex: 8
//                                                                     Item 13
//                                                                         PUCCH-Resource
//                                                                             pucch-ResourceId: 13
//                                                                             startingPRB: 158
//                                                                             format: format2 (2)
//                                                                                 format2
//                                                                                     nrofPRBs: 1
//                                                                                     nrofSymbols: 2
//                                                                                     startingSymbolIndex: 10
//                                                                     Item 14
//                                                                         PUCCH-Resource
//                                                                             pucch-ResourceId: 14
//                                                                             startingPRB: 158
//                                                                             format: format2 (2)
//                                                                                 format2
//                                                                                     nrofPRBs: 1
//                                                                                     nrofSymbols: 2
//                                                                                     startingSymbolIndex: 12
//                                                                     Item 15
//                                                                         PUCCH-Resource
//                                                                             pucch-ResourceId: 15
//                                                                             startingPRB: 157
//                                                                             format: format2 (2)
//                                                                                 format2
//                                                                                     nrofPRBs: 1
//                                                                                     nrofSymbols: 2
//                                                                                     startingSymbolIndex: 0
//                                                                     Item 16
//                                                                         PUCCH-Resource
//                                                                             pucch-ResourceId: 16
//                                                                             startingPRB: 156
//                                                                             format: format1 (1)
//                                                                                 format1
//                                                                                     initialCyclicShift: 0
//                                                                                     nrofSymbols: 14
//                                                                                     startingSymbolIndex: 0
//                                                                                     timeDomainOCC: 0
//                                                                     Item 17
//                                                                         PUCCH-Resource
//                                                                             pucch-ResourceId: 17
//                                                                             startingPRB: 155
//                                                                             format: format3 (3)
//                                                                                 format3
//                                                                                     nrofPRBs: 1
//                                                                                     nrofSymbols: 4
//                                                                                     startingSymbolIndex: 0
//                                                                 format2: setup (1)
//                                                                     setup
//                                                                         maxCodeRate: zeroDot60 (5)
//                                                                         simultaneousHARQ-ACK-CSI: true (0)
//                                                                 format3: setup (1)
//                                                                     setup
//                                                                         maxCodeRate: zeroDot60 (5)
//                                                                         simultaneousHARQ-ACK-CSI: true (0)
//                                                                 schedulingRequestResourceToAddModList: 1 item
//                                                                     Item 0
//                                                                         SchedulingRequestResourceConfig
//                                                                             schedulingRequestResourceId: 1
//                                                                             schedulingRequestID: 0
//                                                                             periodicityAndOffset: sl20 (9)
//                                                                                 sl20: 9
//                                                                             resource: 16
//                                                                 dl-DataToUL-ACK: 8 items
//                                                                     Item 0
//                                                                         dl-DataToUL-ACK item: 1
//                                                                     Item 1
//                                                                         dl-DataToUL-ACK item: 2
//                                                                     Item 2
//                                                                         dl-DataToUL-ACK item: 3
//                                                                     Item 3
//                                                                         dl-DataToUL-ACK item: 4
//                                                                     Item 4
//                                                                         dl-DataToUL-ACK item: 5
//                                                                     Item 5
//                                                                         dl-DataToUL-ACK item: 6
//                                                                     Item 6
//                                                                         dl-DataToUL-ACK item: 7
//                                                                     Item 7
//                                                                         dl-DataToUL-ACK item: 8
//                                                         pusch-Config: setup (1)
//                                                             setup
//                                                                 txConfig: codebook (0)
//                                                                 dmrs-UplinkForPUSCH-MappingTypeA: setup (1)
//                                                                     setup
//                                                                         dmrs-AdditionalPosition: pos1 (1)
//                                                                 pusch-PowerControl
//                                                                     p0-AlphaSets: 1 item
//                                                                         Item 0
//                                                                             P0-PUSCH-AlphaSet
//                                                                                 p0-PUSCH-AlphaSetId: 0
//                                                                                 alpha: alpha1 (7)
//                                                                 resourceAllocation: resourceAllocationType1 (1)
//                                                                 pusch-TimeDomainAllocationList: setup (1)
//                                                                     setup: 5 items
//                                                                         Item 0
//                                                                             PUSCH-TimeDomainResourceAllocation
//                                                                                 k2: 1
//                                                                                 mappingType: typeA (0)
//                                                                                 startSymbolAndLength: 27
//                                                                         Item 1
//                                                                             PUSCH-TimeDomainResourceAllocation
//                                                                                 k2: 2
//                                                                                 mappingType: typeA (0)
//                                                                                 startSymbolAndLength: 27
//                                                                         Item 2
//                                                                             PUSCH-TimeDomainResourceAllocation
//                                                                                 k2: 3
//                                                                                 mappingType: typeA (0)
//                                                                                 startSymbolAndLength: 27
//                                                                         Item 3
//                                                                             PUSCH-TimeDomainResourceAllocation
//                                                                                 k2: 4
//                                                                                 mappingType: typeA (0)
//                                                                                 startSymbolAndLength: 27
//                                                                         Item 4
//                                                                             PUSCH-TimeDomainResourceAllocation
//                                                                                 k2: 5
//                                                                                 mappingType: typeA (0)
//                                                                                 startSymbolAndLength: 27
//                                                                 codebookSubset: nonCoherent (2)
//                                                                 maxRank: 1
//                                                                 uci-OnPUSCH: setup (1)
//                                                                     setup
//                                                                         betaOffsets: semiStatic (1)
//                                                                             semiStatic
//                                                                                 betaOffsetACK-Index1: 10
//                                                                                 betaOffsetACK-Index2: 6
//                                                                                 betaOffsetACK-Index3: 6
//                                                                                 betaOffsetCSI-Part1-Index1: 6
//                                                                                 betaOffsetCSI-Part1-Index2: 6
//                                                                                 betaOffsetCSI-Part2-Index1: 6
//                                                                                 betaOffsetCSI-Part2-Index2: 6
//                                                                         scaling: f0p5 (0)
//                                                         srs-Config: setup (1)
//                                                             setup
//                                                                 srs-ResourceSetToAddModList: 1 item
//                                                                     Item 0
//                                                                         SRS-ResourceSet
//                                                                             srs-ResourceSetId: 0
//                                                                             srs-ResourceIdList: 1 item
//                                                                                 Item 0
//                                                                                     SRS-ResourceId: 0
//                                                                             resourceType: periodic (2)
//                                                                                 periodic
//                                                                             usage: codebook (1)
//                                                                             alpha: alpha04 (1)
//                                                                             p0: -90 dBm
//                                                                 srs-ResourceToAddModList: 1 item
//                                                                     Item 0
//                                                                         SRS-Resource
//                                                                             srs-ResourceId: 0
//                                                                             nrofSRS-Ports: port1 (0)
//                                                                             transmissionComb: n4 (1)
//                                                                                 n4
//                                                                                     combOffset-n4: 0
//                                                                                     cyclicShift-n4: 2
//                                                                             resourceMapping
//                                                                                 startPosition: 1
//                                                                                 nrofSymbols: n1 (0)
//                                                                                 repetitionFactor: n1 (0)
//                                                                             freqDomainPosition: 0
//                                                                             freqDomainShift: 0
//                                                                             freqHopping
//                                                                                 c-SRS: 40
//                                                                                 b-SRS: 0
//                                                                                 b-hop: 0
//                                                                             groupOrSequenceHopping: neither (0)
//                                                                             resourceType: periodic (2)
//                                                                                 periodic
//                                                                                     periodicityAndOffset-p: sl80 (11)
//                                                                                         sl80: 7
//                                                                             sequenceId: 1
//                                                     firstActiveUplinkBWP-Id: 0
//                                                 pdsch-ServingCellConfig: setup (1)
//                                                     setup
//                                                         nrofHARQ-ProcessesForPDSCH: n16 (5)
//                                                         maxMIMO-Layers: 2
//                                                 csi-MeasConfig: setup (1)
//                                                     setup
//                                                         nzp-CSI-RS-ResourceToAddModList: 1 item
//                                                             Item 0
//                                                                 NZP-CSI-RS-Resource
//                                                                     nzp-CSI-RS-ResourceId: 0
//                                                                     resourceMapping
//                                                                         frequencyDomainAllocation: other (3)
//                                                                             other: 08 [bit length 6, 2 LSB pad bits, 0000 10.. decimal value 2]
//                                                                         nrofPorts: p2 (1)
//                                                                         firstOFDMSymbolInTimeDomain: 13
//                                                                         cdm-Type: fd-CDM2 (1)
//                                                                         density: one (1)
//                                                                             one: NULL
//                                                                         freqBand
//                                                                             startingRB: 0
//                                                                             nrofRBs: 276
//                                                                     powerControlOffset: 0 dB
//                                                                     powerControlOffsetSS: db0 (1)
//                                                                     scramblingID: 107
//                                                                     periodicityAndOffset: slots80 (9)
//                                                                         slots80: 0
//                                                         nzp-CSI-RS-ResourceSetToAddModList: 1 item
//                                                             Item 0
//                                                                 NZP-CSI-RS-ResourceSet
//                                                                     nzp-CSI-ResourceSetId: 0
//                                                                     nzp-CSI-RS-Resources: 1 item
//                                                                         Item 0
//                                                                             NZP-CSI-RS-ResourceId: 0
//                                                                     aperiodicTriggeringOffset: 0
//                                                         csi-IM-ResourceToAddModList: 1 item
//                                                             Item 0
//                                                                 CSI-IM-Resource
//                                                                     csi-IM-ResourceId: 0
//                                                                     csi-IM-ResourceElementPattern: pattern1 (1)
//                                                                         pattern1
//                                                                             subcarrierLocation-p1: s8 (2)
//                                                                             symbolLocation-p1: 12
//                                                                     freqBand
//                                                                         startingRB: 0
//                                                                         nrofRBs: 276
//                                                                     periodicityAndOffset: slots80 (9)
//                                                                         slots80: 0
//                                                         csi-IM-ResourceSetToAddModList: 1 item
//                                                             Item 0
//                                                                 CSI-IM-ResourceSet
//                                                                     csi-IM-ResourceSetId: 0
//                                                                     csi-IM-Resources: 1 item
//                                                                         Item 0
//                                                                             CSI-IM-ResourceId: 0
//                                                         csi-ResourceConfigToAddModList: 2 items
//                                                             Item 0
//                                                                 CSI-ResourceConfig
//                                                                     csi-ResourceConfigId: 0
//                                                                     csi-RS-ResourceSetList: nzp-CSI-RS-SSB (0)
//                                                                         nzp-CSI-RS-SSB
//                                                                             nzp-CSI-RS-ResourceSetList: 1 item
//                                                                                 Item 0
//                                                                                     NZP-CSI-RS-ResourceSetId: 0
//                                                                     bwp-Id: 0
//                                                                     resourceType: periodic (2)
//                                                             Item 1
//                                                                 CSI-ResourceConfig
//                                                                     csi-ResourceConfigId: 1
//                                                                     csi-RS-ResourceSetList: csi-IM-ResourceSetList (1)
//                                                                         csi-IM-ResourceSetList: 1 item
//                                                                             Item 0
//                                                                                 CSI-IM-ResourceSetId: 0
//                                                                     bwp-Id: 0
//                                                                     resourceType: periodic (2)
//                                                         csi-ReportConfigToAddModList: 1 item
//                                                             Item 0
//                                                                 CSI-ReportConfig
//                                                                     reportConfigId: 0
//                                                                     resourcesForChannelMeasurement: 0
//                                                                     csi-IM-ResourcesForInterference: 1
//                                                                     reportConfigType: periodic (0)
//                                                                         periodic
//                                                                             reportSlotConfig: slots80 (7)
//                                                                                 slots80: 78
//                                                                             pucch-CSI-ResourceList: 1 item
//                                                                                 Item 0
//                                                                                     PUCCH-CSI-Resource
//                                                                                         uplinkBandwidthPartId: 0
//                                                                                         pucch-Resource: 17
//                                                                     reportQuantity: cri-RI-PMI-CQI (1)
//                                                                         cri-RI-PMI-CQI: NULL
//                                                                     reportFreqConfiguration
//                                                                         cqi-FormatIndicator: widebandCQI (0)
//                                                                         pmi-FormatIndicator: widebandPMI (0)
//                                                                         csi-ReportingBand: subbands6 (3)
//                                                                             subbands6: fc [bit length 6, 2 LSB pad bits, 1111 11.. decimal value 63]
//                                                                     timeRestrictionForChannelMeasurements: notConfigured (1)
//                                                                     timeRestrictionForInterferenceMeasurements: notConfigured (1)
//                                                                     codebookConfig
//                                                                         codebookType: type1 (0)
//                                                                             type1
//                                                                                 subType: typeI-SinglePanel (0)
//                                                                                     typeI-SinglePanel
//                                                                                         nrOfAntennaPorts: two (0)
//                                                                                             two
//                                                                                                 twoTX-CodebookSubsetRestriction: fc [bit length 6, 2 LSB pad bits, 1111 11.. decimal value 63]
//                                                                                         typeI-SinglePanel-ri-Restriction: 03 [bit length 8, 0000 0011 decimal value 3]
//                                                                                 codebookMode: 1
//                                                                     dummy: n2 (1)
//                                                                     groupBasedBeamReporting: disabled (1)
//                                                                         disabled
//                                                                     cqi-Table: table1 (0)
//                                                                     subbandSize: value2 (1)
//                                                         reportTriggerSize: 0
//                                                 tag-Id: 0
//                                 dedicatedNAS-MessageList: 1 item
//                                     Item 0
//                                         DedicatedNAS-Message: 7e02cd3d2a82057e006801005a2e0102c211000901000631310101ff01060607d00607d059322905010a5800582204010000017900060120410101097b002080000d0472727272000310200148604860000000000000000088880010020578250605636d6e65741201
//                                             Non-Access-Stratum 5GS (NAS)PDU
//                                                 Security protected NAS 5GS message
//                                                     Extended protocol discriminator: 5G mobility management messages (126)
//                                                     0000 .... = Spare Half Octet: 0
//                                                     .... 0010 = Security header type: Integrity protected and ciphered (2)
//                                                     Message authentication code: 0xcd3d2a82
//                                                     Sequence number: 5
//                                                 Plain NAS 5GS Message
//                                                     Extended protocol discriminator: 5G mobility management messages (126)
//                                                     0000 .... = Spare Half Octet: 0
//                                                     .... 0000 = Security header type: Plain NAS message, not security protected (0)
//                                                     Message type: DL NAS transport (0x68)
//                                                     0000 .... = Spare Half Octet: 0
//                                                     Payload container type
//                                                         .... 0001 = Payload container type: N1 SM information (1)
//                                                     Payload container
//                                                         Length: 90
//                                                         Plain NAS 5GS Message
//                                                             Extended protocol discriminator: 5G session management messages (46)
//                                                             PDU session identity: PDU session identity value 1 (1)
//                                                             Procedure transaction identity: 2
//                                                             Message type: PDU session establishment accept (0xc2)
//                                                             .001 .... = Selected SSC mode: SSC mode 1 (1)
//                                                             PDU session type - Selected PDU session type
//                                                                 .... .001 = PDU session type: IPv4 (1)
//                                                             QoS rules - Authorized QoS rules
//                                                                 Length: 9
//                                                                 QoS rule 1
//                                                                     QoS rule identifier: 1
//                                                                     Length: 6
//                                                                     001. .... = Rule operation code: Create new QoS rule (1)
//                                                                     ...1 .... = DQR: The QoS rule is the default QoS rule
//                                                                     .... 0001 = Number of packet filters: 1
//                                                                     Packet filter 1
//                                                                         ..11 .... = Packet filter direction: Bidirectional (3)
//                                                                         .... 0001 = Packet filter identifier: 1
//                                                                         Length: 1
//                                                                         Packet filter component 1
//                                                                             Packet filter component type: Match-all type (1)
//                                                                     QoS rule precedence: 255
//                                                                     0... .... = Spare: 0
//                                                                     .0.. .... = Spare: 0
//                                                                     ..00 0001 = Qos flow identifier: 1
//                                                             Session-AMBR
//                                                                 Length: 6
//                                                                 Unit for Session-AMBR for downlink: value is incremented in multiples of 1 Mbps (6)
//                                                                 Session-AMBR for downlink: 2000 Mbps (2000)
//                                                                 Unit for Session-AMBR for uplink: value is incremented in multiples of 1 Mbps (6)
//                                                                 Session-AMBR for uplink: 2000 Mbps (2000)
//                                                             5GSM cause
//                                                                 Element ID: 0x59
//                                                                 5GSM cause: PDU session type IPv4 only allowed (50)
//                                                             PDU address
//                                                                 Element ID: 0x29
//                                                                 Length: 5
//                                                                 .... 0... = SMF's IPv6 link local address (SI6LLA): Absent
//                                                                 .... .001 = PDU session type: IPv4 (1)
//                                                                 PDU address information: 10.88.0.88
//                                                             S-NSSAI
//                                                                 Element ID: 0x22
//                                                                 Length: 4
//                                                                 Slice/service type (SST): eMBB (1)
//                                                                 Slice differentiator (SD): 1
//                                                             QoS flow descriptions - Authorized
//                                                                 Element ID: 0x79
//                                                                 Length: 6
//                                                                 QoS flow description 1 - 5QI
//                                                                     ..00 0001 = Qos flow identifier: 1
//                                                                     001. .... = Operation code: Create new QoS flow description (1)
//                                                                     .1.. .... = E bit: 1
//                                                                     ..00 0001 = Number of parameters: 1
//                                                                     Parameter 1
//                                                                         Parameter identifier: 5QI (1)
//                                                                         Length: 1
//                                                                         5QI: 9
//                                                             Extended protocol configuration options
//                                                                 Element ID: 0x7b
//                                                                 Length: 32
//                                                                 [Link direction: Network to MS (1)]
//                                                                 1... .... = Extension: True
//                                                                 .... .000 = Configuration Protocol: PPP for use with IP PDP type or IP PDN type (0)
//                                                                 Protocol or Container ID: DNS Server IPv4 Address (0x000d)
//                                                                     Length: 0x04 (4)
//                                                                     IPv4: 114.114.114.114
//                                                                 Protocol or Container ID: DNS Server IPv6 Address (0x0003)
//                                                                     Length: 0x10 (16)
//                                                                     IPv6: 2001:4860:4860::8888
//                                                                 Protocol or Container ID: IPv4 Link MTU (0x0010)
//                                                                     Length: 0x02 (2)
//                                                                     IPv4 link MTU size: 1400 octets
//                                                             DNN
//                                                                 Element ID: 0x25
//                                                                 Length: 6
//                                                                 DNN: cmnet
//                                                     PDU session identity 2 - PDU session ID
//                                                         Element ID: 0x12
//                                                         PDU session identity: PDU session identity value 1 (1)

func TestRrcReconfigurationDecodeEncode(t *testing.T) {
	// t.Skip("")
	goruntime.SetLogWriter(os.Stderr)
	input := []byte{0x0, 0xaa, 0x80, 0x40, 0x9a, 0x1, 0xa0, 0x2, 0x5, 0xeb, 0xb0, 0x79, 0x5c, 0x0, 0x3, 0xe4, 0x81, 0x36, 0x38, 0x5, 0x0, 0x41, 0x19, 0x86, 0xc2, 0x4d, 0x7b,
		0x24, 0x20, 0x0, 0x23, 0x30, 0x3, 0x60, 0x0, 0x0, 0x44, 0x88, 0x82, 0x80, 0x44, 0x70, 0x0, 0x0, 0x0, 0xd, 0x0, 0x0, 0x30, 0xc, 0x5, 0x4, 0x8, 0x9a, 0xe0, 0x15, 0x84,
		0x88, 0x8b, 0xd6, 0xe5, 0x0, 0x83, 0xf, 0x40, 0x5, 0x8e, 0x1, 0x8e, 0xa, 0xfe, 0x80, 0x10, 0x60, 0xa8, 0xc0, 0x7c, 0x1, 0x88, 0xa8, 0x3d, 0x20, 0x1, 0x6, 0x50, 0x49,
		0x26, 0x6, 0x54, 0x0, 0x47, 0xff, 0xff, 0xff, 0x80, 0x0, 0x4, 0x0, 0xd6, 0x1b, 0x84, 0x21, 0x0, 0x4, 0x91, 0xb, 0x31, 0x2, 0x2, 0x59, 0x0, 0x6b, 0x0, 0x6b, 0x96,
		0x40, 0x1a, 0xc0, 0x1a, 0xda, 0x8a, 0x7, 0x24, 0x40, 0xd9, 0x18, 0x6e, 0x20, 0x91, 0xaa, 0x9a, 0x44, 0xe, 0x0, 0x8, 0x20, 0x61, 0x2, 0x86, 0xf, 0x4e, 0x20, 0x48,
		0xa1, 0x63, 0x6, 0x8e, 0x1e, 0x8, 0x80, 0x44, 0x88, 0x1, 0x3e, 0x62, 0x81, 0x0, 0x53, 0xe4, 0x28, 0x18, 0x9, 0x3e, 0x52, 0x81, 0x80, 0xd3, 0xe6, 0x28, 0x18, 0x11,
		0x3e, 0x42, 0x82, 0x1, 0x53, 0xe5, 0x28, 0x20, 0x19, 0x3e, 0x62, 0x82, 0x1, 0xd3, 0xe4, 0x28, 0x28, 0x21, 0x3c, 0x82, 0x0, 0x94, 0xf2, 0x9, 0x2, 0x93, 0xc8, 0x28,
		0xb, 0x4f, 0x20, 0xb0, 0x31, 0x3c, 0x83, 0x0, 0xd4, 0xf2, 0xd, 0x3, 0x93, 0xc8, 0x38, 0xf, 0x4e, 0xa0, 0x80, 0x41, 0x38, 0x42, 0x80, 0x4, 0x53, 0x6c, 0x0, 0x24,
		0xd9, 0x34, 0x60, 0x4a, 0x48, 0x71, 0x23, 0x45, 0x67, 0x89, 0xa4, 0x34, 0x90, 0x44, 0x0, 0x20, 0xed, 0x20, 0x8d, 0xc2, 0x1b, 0x86, 0x37, 0x10, 0x6e, 0x28, 0xdc,
		0x7f, 0xea, 0x31, 0x8c, 0x63, 0x18, 0x94, 0xe, 0x0, 0x1, 0x9, 0x70, 0x0, 0x0, 0x42, 0x20, 0x0, 0x1, 0x40, 0x11, 0x61, 0xc0, 0x11, 0x95, 0x3, 0x0, 0xc4, 0x55, 0x45,
		0x40, 0x6, 0x0, 0x30, 0x8e, 0xa8, 0x1, 0xf8, 0x84, 0x6b, 0x90, 0x0, 0x10, 0x0, 0x0, 0x0, 0x38, 0x36, 0x0, 0x1f, 0x92, 0x0, 0x0, 0x0, 0x0, 0x40, 0x10, 0x0, 0x20,
		0x18, 0x0, 0x20, 0xb, 0xc0, 0x0, 0x2, 0x3c, 0xe0, 0x11, 0x3c, 0x1f, 0xf8, 0xfc, 0xd, 0x88, 0x0, 0x1a, 0x5f, 0x80, 0xb3, 0x4f, 0x4a, 0xa0, 0x81, 0x5f, 0x80, 0x1a,
		0x0, 0x40, 0x16, 0x8b, 0x80, 0x40, 0xb0, 0x84, 0x40, 0x2, 0x40, 0x40, 0x1, 0x8c, 0x4c, 0x40, 0x40, 0x7f, 0xc0, 0x41, 0x81, 0x81, 0xf4, 0x1, 0x81, 0xf4, 0x16,
		0x4c, 0x8a, 0x41, 0x40, 0x42, 0x96, 0x0, 0x16, 0x8, 0x81, 0x0, 0x40, 0x0, 0x0, 0x5e, 0x40, 0x1, 0x80, 0x48, 0x10, 0x40, 0x40, 0x42, 0x5e, 0xc0, 0x8, 0x20, 0x0,
		0x3, 0x41, 0x1c, 0x9c, 0x9c, 0x9c, 0x80, 0x0, 0xc4, 0x8, 0x0, 0x52, 0x18, 0x12, 0x18, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x22, 0x22, 0x0, 0x4, 0x0, 0x81,
		0x5e, 0x9, 0x41, 0x81, 0x58, 0xdb, 0x5b, 0x99, 0x5d, 0x4, 0x80, 0x40}

	// decode
	buf1 := goruntime.NewBitBufferFromBytes(input, goruntime.UPER)
	var decoded rrc.DL_DCCH_Message
	require.NoError(t, decoded.Decode(buf1))
	// require.Equal(t, ngap.ProcedureCode(ngap.ProcedureCode_id_DownlinkNASTransport), decoded.InitiatingMessage.ProcedureCode)
	// require.Equal(t, ngap.CriticalityIgnore, decoded.InitiatingMessage.Criticality)
	// require.Equal(t, ngap.NGAP_ELEMENTARY_PROCEDURE_InitiatingMessageValuePresentDownlinkNASTransport, decoded.InitiatingMessage.Value.Present)
	// require.NotNil(t, decoded.InitiatingMessage.Value.DownlinkNASTransport)
	// require.NotEmpty(t, decoded.InitiatingMessage.Value.DownlinkNASTransport.ProtocolIEs)

	jsonStr, _ := json.MarshalIndent(decoded, "", "  ")
	t.Logf("Decoded JSON: %s", string(jsonStr))

	// encode
	buf2 := goruntime.NewBitBuffer(goruntime.UPER)
	require.NoError(t, decoded.Encode(buf2))

	require.Equal(t, input, buf2.Bytes())
}
