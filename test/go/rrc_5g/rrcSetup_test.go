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
//     DL-CCCH-Message
//         message: c1 (0)
//             c1: rrcSetup (1)
//                 rrcSetup
//                     rrc-TransactionIdentifier: 0
//                     criticalExtensions: rrcSetup (0)
//                         rrcSetup
//                             radioBearerConfig
//                                 srb-ToAddModList: 1 item
//                                     Item 0
//                                         SRB-ToAddMod
//                                             srb-Identity: 1
//                             masterCellGroup […]: 5c00b00110025ca01061e8007c0188a83d20010650492406540047ffffff80000400d61b84210004910b31020259006b006b96401ac01ada8a072440d9186e2091a8824000827085001812821c48d159e2690d241100083b48237086e18dc41b8a371ffa8c6318c625038000
//                                 CellGroupConfig
//                                     cellGroupId: 0
//                                     rlc-BearerToAddModList: 1 item
//                                         Item 0
//                                             RLC-BearerConfig
//                                                 logicalChannelIdentity: 1
//                                                 servedRadioBearer: srb-Identity (0)
//                                                     srb-Identity: 1
//                                                 rlc-Config: am (0)
//                                                     am
//                                                         ul-AM-RLC
//                                                             sn-FieldLength: size12 (0)
//                                                             t-PollRetransmit: ms45 (8)
//                                                             pollPDU: p4 (0)
//                                                             pollByte: kB100 (9)
//                                                             maxRetxThreshold: t4 (3)
//                                                         dl-AM-RLC
//                                                             sn-FieldLength: size12 (0)
//                                                             t-Reassembly: ms50 (10)
//                                                             t-StatusProhibit: ms0 (0)
//                                                 mac-LogicalChannelConfig
//                                                     ul-SpecificParameters
//                                                         priority: 1
//                                                         prioritisedBitRate: infinity (15)
//                                                         bucketSizeDuration: ms100 (4)
//                                                         logicalChannelGroup: 0
//                                                         schedulingRequestID: 0
//                                                         .... .0.. logicalChannelSR-Mask: False
//                                                         .... ..0. logicalChannelSR-DelayTimerApplied: False
//                                     mac-CellGroupConfig
//                                         schedulingRequestConfig
//                                             schedulingRequestToAddModList: 1 item
//                                                 Item 0
//                                                     SchedulingRequestToAddMod
//                                                         schedulingRequestId: 0
//                                                         sr-TransMax: n32 (3)
//                                         bsr-Config
//                                             periodicBSR-Timer: sf20 (4)
//                                             retxBSR-Timer: sf320 (5)
//                                         tag-Config
//                                             tag-ToAddModList: 1 item
//                                                 Item 0
//                                                     TAG
//                                                         tag-Id: 0
//                                                         timeAlignmentTimer: infinity (7)
//                                         phr-Config: setup (1)
//                                             setup
//                                                 phr-PeriodicTimer: sf200 (4)
//                                                 phr-ProhibitTimer: sf100 (4)
//                                                 phr-Tx-PowerFactorChange: dB1 (0)
//                                                 .... ...0 multiplePHR: False
//                                                 0... .... dummy: False
//                                                 .0.. .... phr-Type2OtherCell: False
//                                                 phr-ModeOtherCG: real (0)
//                                         ...0 .... skipUplinkTxDynamic: False
//                                     physicalCellGroupConfig
//                                         p-NR-FR1: 20 dBm
//                                         pdsch-HARQ-ACK-Codebook: dynamic (1)
//                                     spCellConfig
//                                         spCellConfigDedicated
//                                             initialDownlinkBWP
//                                                 pdcch-Config: setup (1)
//                                                     setup
//                                                         controlResourceSetToAddModList: 1 item
//                                                             Item 0
//                                                                 ControlResourceSet
//                                                                     controlResourceSetId: 1
//                                                                     frequencyDomainResources: ffffffe00000 [bit length 45, 3 LSB pad bits, 1111 1111  1111 1111  1111 1111  1110 0000  0000 0000  0000 0... decimal value 35184371826688]
//                                                                     duration: 1
//                                                                     cce-REG-MappingType: nonInterleaved (1)
//                                                                         nonInterleaved: NULL
//                                                                     precoderGranularity: sameAsREG-bundle (0)
//                                                                     pdcch-DMRS-ScramblingID: 107
//                                                         searchSpacesToAddModList: 1 item
//                                                             Item 0
//                                                                 SearchSpace
//                                                                     searchSpaceId: 2
//                                                                     controlResourceSetId: 1
//                                                                     monitoringSlotPeriodicityAndOffset: sl1 (0)
//                                                                         sl1: NULL
//                                                                     monitoringSymbolsWithinSlot: 8000 [bit length 14, 2 LSB pad bits, 1000 0000  0000 00.. decimal value 8192]
//                                                                     nrofCandidates
//                                                                         aggregationLevel1: n4 (4)
//                                                                         aggregationLevel2: n4 (4)
//                                                                         aggregationLevel4: n4 (4)
//                                                                         aggregationLevel8: n2 (2)
//                                                                         aggregationLevel16: n0 (0)
//                                                                     searchSpaceType: ue-Specific (1)
//                                                                         ue-Specific
//                                                                             dci-Formats: formats0-1-And-1-1 (1)
//                                                 pdsch-Config: setup (1)
//                                                     setup
//                                                         dmrs-DownlinkForPDSCH-MappingTypeA: setup (1)
//                                                             setup
//                                                                 dmrs-AdditionalPosition: pos1 (1)
//                                                                 scramblingID0: 107
//                                                                 scramblingID1: 107
//                                                         dmrs-DownlinkForPDSCH-MappingTypeB: setup (1)
//                                                             setup
//                                                                 dmrs-AdditionalPosition: pos1 (1)
//                                                                 scramblingID0: 107
//                                                                 scramblingID1: 107
//                                                         resourceAllocation: resourceAllocationType1 (1)
//                                                         pdsch-TimeDomainAllocationList: setup (1)
//                                                             setup: 6 items
//                                                                 Item 0
//                                                                     PDSCH-TimeDomainResourceAllocation
//                                                                         mappingType: typeA (0)
//                                                                         startSymbolAndLength: 40
//                                                                 Item 1
//                                                                     PDSCH-TimeDomainResourceAllocation
//                                                                         mappingType: typeA (0)
//                                                                         startSymbolAndLength: 57
//                                                                 Item 2
//                                                                     PDSCH-TimeDomainResourceAllocation
//                                                                         mappingType: typeA (0)
//                                                                         startSymbolAndLength: 68
//                                                                 Item 3
//                                                                     PDSCH-TimeDomainResourceAllocation
//                                                                         mappingType: typeA (0)
//                                                                         startSymbolAndLength: 27
//                                                                 Item 4
//                                                                     PDSCH-TimeDomainResourceAllocation
//                                                                         mappingType: typeA (0)
//                                                                         startSymbolAndLength: 70
//                                                                 Item 5
//                                                                     PDSCH-TimeDomainResourceAllocation
//                                                                         mappingType: typeA (0)
//                                                                         startSymbolAndLength: 55
//                                                         rbg-Size: config1 (0)
//                                                         maxNrofCodeWordsScheduledByDCI: n1 (0)
//                                                         prb-BundlingType: staticBundling (0)
//                                                             staticBundling
//                                                                 bundleSize: n4 (0)
//                                             firstActiveDownlinkBWP-Id: 0
//                                             uplinkConfig
//                                                 initialUplinkBWP
//                                                     pucch-Config: setup (1)
//                                                         setup
//                                                             resourceToAddModList: 1 item
//                                                                 Item 0
//                                                                     PUCCH-Resource
//                                                                         pucch-ResourceId: 16
//                                                                         startingPRB: 156
//                                                                         format: format1 (1)
//                                                                             format1
//                                                                                 initialCyclicShift: 0
//                                                                                 nrofSymbols: 14
//                                                                                 startingSymbolIndex: 0
//                                                                                 timeDomainOCC: 0
//                                                             schedulingRequestResourceToAddModList: 1 item
//                                                                 Item 0
//                                                                     SchedulingRequestResourceConfig
//                                                                         schedulingRequestResourceId: 1
//                                                                         schedulingRequestID: 0
//                                                                         periodicityAndOffset: sl20 (9)
//                                                                             sl20: 8
//                                                                         resource: 16
//                                                             dl-DataToUL-ACK: 8 items
//                                                                 Item 0
//                                                                     dl-DataToUL-ACK item: 1
//                                                                 Item 1
//                                                                     dl-DataToUL-ACK item: 2
//                                                                 Item 2
//                                                                     dl-DataToUL-ACK item: 3
//                                                                 Item 3
//                                                                     dl-DataToUL-ACK item: 4
//                                                                 Item 4
//                                                                     dl-DataToUL-ACK item: 5
//                                                                 Item 5
//                                                                     dl-DataToUL-ACK item: 6
//                                                                 Item 6
//                                                                     dl-DataToUL-ACK item: 7
//                                                                 Item 7
//                                                                     dl-DataToUL-ACK item: 8
//                                                     pusch-Config: setup (1)
//                                                         setup
//                                                             txConfig: codebook (0)
//                                                             dmrs-UplinkForPUSCH-MappingTypeA: setup (1)
//                                                                 setup
//                                                                     dmrs-AdditionalPosition: pos1 (1)
//                                                             pusch-PowerControl
//                                                                 p0-AlphaSets: 1 item
//                                                                     Item 0
//                                                                         P0-PUSCH-AlphaSet
//                                                                             p0-PUSCH-AlphaSetId: 0
//                                                                             alpha: alpha1 (7)
//                                                             resourceAllocation: resourceAllocationType1 (1)
//                                                             pusch-TimeDomainAllocationList: setup (1)
//                                                                 setup: 5 items
//                                                                     Item 0
//                                                                         PUSCH-TimeDomainResourceAllocation
//                                                                             k2: 1
//                                                                             mappingType: typeA (0)
//                                                                             startSymbolAndLength: 27
//                                                                     Item 1
//                                                                         PUSCH-TimeDomainResourceAllocation
//                                                                             k2: 2
//                                                                             mappingType: typeA (0)
//                                                                             startSymbolAndLength: 27
//                                                                     Item 2
//                                                                         PUSCH-TimeDomainResourceAllocation
//                                                                             k2: 3
//                                                                             mappingType: typeA (0)
//                                                                             startSymbolAndLength: 27
//                                                                     Item 3
//                                                                         PUSCH-TimeDomainResourceAllocation
//                                                                             k2: 4
//                                                                             mappingType: typeA (0)
//                                                                             startSymbolAndLength: 27
//                                                                     Item 4
//                                                                         PUSCH-TimeDomainResourceAllocation
//                                                                             k2: 5
//                                                                             mappingType: typeA (0)
//                                                                             startSymbolAndLength: 27
//                                                             codebookSubset: nonCoherent (2)
//                                                             maxRank: 1
//                                                             uci-OnPUSCH: setup (1)
//                                                                 setup
//                                                                     betaOffsets: semiStatic (1)
//                                                                         semiStatic
//                                                                             betaOffsetACK-Index1: 10
//                                                                             betaOffsetACK-Index2: 6
//                                                                             betaOffsetACK-Index3: 6
//                                                                             betaOffsetCSI-Part1-Index1: 6
//                                                                             betaOffsetCSI-Part1-Index2: 6
//                                                                             betaOffsetCSI-Part2-Index1: 6
//                                                                             betaOffsetCSI-Part2-Index2: 6
//                                                                     scaling: f0p5 (0)
//                                                     srs-Config: setup (1)
//                                                         setup
//                                                             srs-ResourceSetToAddModList: 1 item
//                                                                 Item 0
//                                                                     SRS-ResourceSet
//                                                                         srs-ResourceSetId: 0
//                                                                         srs-ResourceIdList: 1 item
//                                                                             Item 0
//                                                                                 SRS-ResourceId: 0
//                                                                         resourceType: periodic (2)
//                                                                             periodic
//                                                                         usage: codebook (1)
//                                                                         alpha: alpha04 (1)
//                                                                         p0: -90 dBm
//                                                             srs-ResourceToAddModList: 1 item
//                                                                 Item 0
//                                                                     SRS-Resource
//                                                                         srs-ResourceId: 0
//                                                                         nrofSRS-Ports: port1 (0)
//                                                                         transmissionComb: n4 (1)
//                                                                             n4
//                                                                                 combOffset-n4: 0
//                                                                                 cyclicShift-n4: 0
//                                                                         resourceMapping
//                                                                             startPosition: 1
//                                                                             nrofSymbols: n1 (0)
//                                                                             repetitionFactor: n1 (0)
//                                                                         freqDomainPosition: 0
//                                                                         freqDomainShift: 0
//                                                                         freqHopping
//                                                                             c-SRS: 9
//                                                                             b-SRS: 0
//                                                                             b-hop: 0
//                                                                         groupOrSequenceHopping: neither (0)
//                                                                         resourceType: periodic (2)
//                                                                             periodic
//                                                                                 periodicityAndOffset-p: sl160 (12)
//                                                                                     sl160: 157
//                                                                         sequenceId: 1
//                                                 firstActiveUplinkBWP-Id: 0
//                                             pdsch-ServingCellConfig: setup (1)
//                                                 setup
//                                                     nrofHARQ-ProcessesForPDSCH: n16 (5)
//                                                     maxMIMO-Layers: 2
//                                             tag-Id: 0

func TestRrcSetupDecodeEncode(t *testing.T) {
	goruntime.SetLogWriter(os.Stderr)
	input := []byte{0x20, 0x40, 0x3, 0xf2, 0xe0, 0x5, 0x80, 0x8, 0x80, 0x12, 0xe5, 0x0, 0x83, 0xf, 0x40, 0x3, 0xe0, 0xc, 0x45, 0x41,
		0xe9, 0x0, 0x8, 0x32, 0x82, 0x49, 0x20, 0x32, 0xa0, 0x2, 0x3f, 0xff, 0xff, 0xfc, 0x0, 0x0, 0x20, 0x6, 0xb0, 0xdc, 0x21, 0x8,
		0x0, 0x24, 0x88, 0x59, 0x88, 0x10, 0x12, 0xc8, 0x3, 0x58, 0x3, 0x5c, 0xb2, 0x0, 0xd6, 0x0, 0xd6, 0xd4, 0x50, 0x39, 0x22,
		0x6, 0xc8, 0xc3, 0x71, 0x4, 0x8d, 0x44, 0x12, 0x0, 0x4, 0x13, 0x84, 0x28, 0x0, 0xc0, 0x94, 0x10, 0xe2, 0x46, 0x8a, 0xcf,
		0x13, 0x48, 0x69, 0x20, 0x88, 0x0, 0x41, 0xda, 0x41, 0x1b, 0x84, 0x37, 0xc, 0x6e, 0x20, 0xdc, 0x51, 0xb8, 0xff, 0xd4, 0x63,
		0x18, 0xc6, 0x31, 0x28, 0x1c, 0x0, 0x2, 0x12, 0xe0, 0x0, 0x0, 0x80, 0x40, 0x0, 0x0, 0x90, 0x23, 0x27, 0x40, 0x11, 0x95, 0x3,
		0x0, 0xc4, 0x0}

	// decode
	buf1 := goruntime.NewBitBufferFromBytes(input, goruntime.UPER)
	var decoded rrc.DL_CCCH_Message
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
