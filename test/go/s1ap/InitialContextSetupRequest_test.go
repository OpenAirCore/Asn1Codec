package ngap

import (
	"encoding/json"
	"testing"

	s1ap "codeup.aliyun.com/radionxt/Asn1Codec/gen/go/s1ap"
	"codeup.aliyun.com/radionxt/Asn1Codec/runtime/goruntime"

	"github.com/stretchr/testify/require"
)

// Captured from s1ap.pcap frame 5 (120 octets, APER).
//     SACK (Ack=2, Arwnd=106496) , InitialContextSetupRequest
//
// S1 Application Protocol
//     S1AP-PDU: initiatingMessage (0)
//         initiatingMessage
//             procedureCode: id-InitialContextSetup (9)
//             criticality: reject (0)
//             value
//                 InitialContextSetupRequest
//                     protocolIEs: 6 items
//                         Item 0: id-MME-UE-S1AP-ID
//                             ProtocolIE-Field
//                                 id: id-MME-UE-S1AP-ID (0)
//                                 criticality: reject (0)
//                                 value
//                                     MME-UE-S1AP-ID: 11278
//                         Item 1: id-eNB-UE-S1AP-ID
//                             ProtocolIE-Field
//                                 id: id-eNB-UE-S1AP-ID (8)
//                                 criticality: reject (0)
//                                 value
//                                     ENB-UE-S1AP-ID: 7
//                         Item 2: id-uEaggregateMaximumBitrate
//                             ProtocolIE-Field
//                                 id: id-uEaggregateMaximumBitrate (66)
//                                 criticality: reject (0)
//                                 value
//                                     UEAggregateMaximumBitrate
//                                         uEaggregateMaximumBitRateDL: 2000000000bits/s
//                                         uEaggregateMaximumBitRateUL: 1000000000bits/s
//                         Item 3: id-E-RABToBeSetupListCtxtSUReq
//                             ProtocolIE-Field
//                                 id: id-E-RABToBeSetupListCtxtSUReq (24)
//                                 criticality: reject (0)
//                                 value
//                                     E-RABToBeSetupListCtxtSUReq: 2 items
//                                         Item 0: id-E-RABToBeSetupItemCtxtSUReq
//                                             ProtocolIE-SingleContainer
//                                                 id: id-E-RABToBeSetupItemCtxtSUReq (52)
//                                                 criticality: reject (0)
//                                                 value
//                                                     E-RABToBeSetupItemCtxtSUReq
//                                                         e-RAB-ID: 5
//                                                         e-RABlevelQoSParameters
//                                                             qCI: 9
//                                                             allocationRetentionPriority
//                                                                 priorityLevel: no-priority (15)
//                                                                 pre-emptionCapability: may-trigger-pre-emption (1)
//                                                                 pre-emptionVulnerability: not-pre-emptable (0)
//                                                         transportLayerAddress: 0a58782e [bit length 32, 0000 1010  0101 1000  0111 1000  0010 1110 decimal value 173570094]
//                                                             transportLayerAddress(IPv4): 10.88.120.46
//                                                         gTP-TEID: 00002029
//                                         Item 1: id-E-RABToBeSetupItemCtxtSUReq
//                                             ProtocolIE-SingleContainer
//                                                 id: id-E-RABToBeSetupItemCtxtSUReq (52)
//                                                 criticality: reject (0)
//                                                 value
//                                                     E-RABToBeSetupItemCtxtSUReq
//                                                         e-RAB-ID: 6
//                                                         e-RABlevelQoSParameters
//                                                             qCI: 5
//                                                             allocationRetentionPriority
//                                                                 priorityLevel: no-priority (15)
//                                                                 pre-emptionCapability: may-trigger-pre-emption (1)
//                                                                 pre-emptionVulnerability: not-pre-emptable (0)
//                                                         transportLayerAddress: 0a58782e [bit length 32, 0000 1010  0101 1000  0111 1000  0010 1110 decimal value 173570094]
//                                                             transportLayerAddress(IPv4): 10.88.120.46
//                                                         gTP-TEID: 0000206d
//                         Item 4: id-UESecurityCapabilities
//                             ProtocolIE-Field
//                                 id: id-UESecurityCapabilities (107)
//                                 criticality: reject (0)
//                                 value
//                                     UESecurityCapabilities
//                                         encryptionAlgorithms: e000 [bit length 16, 1110 0000  0000 0000 decimal value 57344]
//                                             1... .... .... .... = 128-EEA1: Supported
//                                             .1.. .... .... .... = 128-EEA2: Supported
//                                             ..1. .... .... .... = 128-EEA3: Supported
//                                             ...0 0000 0000 0000 = Reserved: 0x0000
//                                         integrityProtectionAlgorithms: e000 [bit length 16, 1110 0000  0000 0000 decimal value 57344]
//                                             1... .... .... .... = 128-EIA1: Supported
//                                             .1.. .... .... .... = 128-EIA2: Supported
//                                             ..1. .... .... .... = 128-EIA3: Supported
//                                             .... ..0. .... .... = EIA7: Not supported
//                                             ...0 00.0 0000 0000 = Reserved: 0x0000
//                         Item 5: id-SecurityKey
//                             ProtocolIE-Field
//                                 id: id-SecurityKey (73)
//                                 criticality: reject (0)
//                                 value
//                                     SecurityKey: b9e7662738b4dbd643b6a5382c7f03c13ff0801cc328419f70f9f3a07e9fcce7 [bit length 256]

func TestS1apInitialContextSetupRequestDecodeEncode(t *testing.T) {
	input := []byte{
		0x0, 0x9, 0x0, 0x74, 0x0, 0x0, 0x6, 0x0, 0x0, 0x0, 0x3, 0x40,
		0x2c, 0xe, 0x0, 0x8, 0x0, 0x2, 0x0, 0x7, 0x0, 0x42, 0x0, 0xa,
		0x18, 0x77, 0x35, 0x94, 0x0, 0x60, 0x3b, 0x9a, 0xca, 0x0, 0x0, 0x18,
		0x0, 0x25, 0x1, 0x0, 0x34, 0x0, 0xe, 0x5, 0x0, 0x9, 0x3e, 0xf,
		0x80, 0xa, 0x58, 0x78, 0x2e, 0x0, 0x0, 0x20, 0x29, 0x0, 0x34, 0x0,
		0xe, 0x6, 0x0, 0x5, 0x3e, 0xf, 0x80, 0xa, 0x58, 0x78, 0x2e, 0x0,
		0x0, 0x20, 0x6d, 0x0, 0x6b, 0x0, 0x5, 0x1c, 0x0, 0xe, 0x0, 0x0,
		0x0, 0x49, 0x0, 0x20, 0xb9, 0xe7, 0x66, 0x27, 0x38, 0xb4, 0xdb, 0xd6,
		0x43, 0xb6, 0xa5, 0x38, 0x2c, 0x7f, 0x3, 0xc1, 0x3f, 0xf0, 0x80, 0x1c,
		0xc3, 0x28, 0x41, 0x9f, 0x70, 0xf9, 0xf3, 0xa0, 0x7e, 0x9f, 0xcc, 0xe7}

	// decode
	buf1 := goruntime.NewBitBufferFromBytes(input, goruntime.APER)
	var decoded s1ap.S1AP_PDU
	require.NoError(t, decoded.Decode(buf1))
	require.Equal(t, s1ap.ProcedureCode(s1ap.ProcedureCode_id_InitialContextSetup), decoded.InitiatingMessage.ProcedureCode)
	require.Equal(t, s1ap.CriticalityReject, decoded.InitiatingMessage.Criticality)
	require.Equal(t, s1ap.InitiatingMessageValuePresentInitialContextSetupRequest, decoded.InitiatingMessage.Value.Present)
	require.NotNil(t, decoded.InitiatingMessage.Value.InitialContextSetupRequest)
	require.NotEmpty(t, decoded.InitiatingMessage.Value.InitialContextSetupRequest.ProtocolIEs)

	expectedJson := `{
  "Present": 1,
  "InitiatingMessage": {
    "ProcedureCode": 9,
    "Value": {
      "Present": 9,
      "InitialContextSetupRequest": {
        "ProtocolIEs": [
          {
            "Value": {
              "MME_UE_S1AP_ID": 11278
            }
          },
          {
            "Id": 8,
            "Value": {
              "Present": 1,
              "ENB_UE_S1AP_ID": 7
            }
          },
          {
            "Id": 66,
            "Value": {
              "Present": 2,
              "UEAggregateMaximumBitrate": {
                "UEaggregateMaximumBitRateDL": 2000000000,
                "UEaggregateMaximumBitRateUL": 1000000000
              }
            }
          },
          {
            "Id": 24,
            "Value": {
              "Present": 3,
              "E_RABToBeSetupListCtxtSUReq": [
                {
                  "Id": 52,
                  "Value": {
                    "E_RABToBeSetupItemCtxtSUReq": {
                      "E_RAB_ID": 5,
                      "E_RABlevelQoSParameters": {
                        "QCI": 9,
                        "AllocationRetentionPriority": {
                          "PriorityLevel": 15,
                          "Pre_emptionCapability": 1
                        },
                        "GbrQosInformation": {}
                      },
                      "TransportLayerAddress": {
                        "Data": "Clh4Lg==",
                        "BitLen": 32
                      },
                      "GTP_TEID": "AAAgKQ=="
                    }
                  }
                },
                {
                  "Id": 52,
                  "Value": {
                    "E_RABToBeSetupItemCtxtSUReq": {
                      "E_RAB_ID": 6,
                      "E_RABlevelQoSParameters": {
                        "QCI": 5,
                        "AllocationRetentionPriority": {
                          "PriorityLevel": 15,
                          "Pre_emptionCapability": 1
                        },
                        "GbrQosInformation": {}
                      },
                      "TransportLayerAddress": {
                        "Data": "Clh4Lg==",
                        "BitLen": 32
                      },
                      "GTP_TEID": "AAAgbQ=="
                    }
                  }
                }
              ]
            }
          },
          {
            "Id": 107,
            "Value": {
              "Present": 4,
              "UESecurityCapabilities": {
                "EncryptionAlgorithms": {
                  "Data": "4AA=",
                  "BitLen": 16
                },
                "IntegrityProtectionAlgorithms": {
                  "Data": "4AA=",
                  "BitLen": 16
                }
              }
            }
          },
          {
            "Id": 73,
            "Value": {
              "Present": 5,
              "SecurityKey": {
                "Data": "uedmJzi029ZDtqU4LH8DwT/wgBzDKEGfcPnzoH6fzOc=",
                "BitLen": 256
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

// Captured from 4ho5.pcap frame 1641 (188 octets, APER).
//     InitialContextSetupRequest, Attach accept, Activate default EPS bearer context request (PDN type IPv4 only allowed)
//
// Unlike the existing test, each E-RABToBeSetupItemCtxtSUReq here also carries
// the optional NAS-PDU.
//
// S1 Application Protocol
//     S1AP-PDU: initiatingMessage (0)
//         initiatingMessage
//             procedureCode: id-InitialContextSetup (9)
//             criticality: reject (0)
//             value
//                 InitialContextSetupRequest
//                     protocolIEs: 6 items
//                         Item 0: id-MME-UE-S1AP-ID
//                             ProtocolIE-Field
//                                 id: id-MME-UE-S1AP-ID (0)
//                                 criticality: reject (0)
//                                 value
//                                     MME-UE-S1AP-ID: 55116
//                         Item 1: id-eNB-UE-S1AP-ID
//                             ProtocolIE-Field
//                                 id: id-eNB-UE-S1AP-ID (8)
//                                 criticality: reject (0)
//                                 value
//                                     ENB-UE-S1AP-ID: 16
//                         Item 2: id-uEaggregateMaximumBitrate
//                             ProtocolIE-Field
//                                 id: id-uEaggregateMaximumBitrate (66)
//                                 criticality: reject (0)
//                                 value
//                                     UEAggregateMaximumBitrate
//                                         uEaggregateMaximumBitRateDL: 2000000000bits/s
//                                         uEaggregateMaximumBitRateUL: 1000000000bits/s
//                         Item 3: id-E-RABToBeSetupListCtxtSUReq
//                             ProtocolIE-Field
//                                 id: id-E-RABToBeSetupListCtxtSUReq (24)
//                                 criticality: reject (0)
//                                 value
//                                     E-RABToBeSetupListCtxtSUReq: 1 item
//                                         Item 0: id-E-RABToBeSetupItemCtxtSUReq
//                                             ProtocolIE-SingleContainer
//                                                 id: id-E-RABToBeSetupItemCtxtSUReq (52)
//                                                 criticality: reject (0)
//                                                 value
//                                                     E-RABToBeSetupItemCtxtSUReq
//                                                         e-RAB-ID: 5
//                                                         e-RABlevelQoSParameters
//                                                             qCI: 9
//                                                             allocationRetentionPriority
//                                                                 priorityLevel: no-priority (15)
//                                                                 pre-emptionCapability: shall-not-trigger-pre-emption (0)
//                                                                 pre-emptionVulnerability: pre-emptable (1)
//                                                         transportLayerAddress: 0a58782e [bit length 32, 0000 1010  0101 1000  0111 1000  0010 1110 decimal value 173570094]
//                                                             transportLayerAddress(IPv4): 10.88.120.46
//                                                         gTP-TEID: 0002a7c1
//                                                         nAS-PDU: 2737cad4820107420145064064f011005100315201c101090605636d6e657405010a3900035d0150301024911f2396fefe774bffff00fa00fa005e06fefefafabfbf5832500bf664f01100010100024a30640103
//                                                         Non-Access-Stratum (NAS)PDU
//                                                             0010 .... = Security header type: Integrity protected and ciphered (2)
//                                                             .... 0111 = Protocol discriminator: EPS mobility management messages (0x7)
//                                                             Message authentication code: 0x37cad482
//                                                             Sequence number: 1
//                                                             0000 .... = Security header type: Plain NAS message, not security protected (0)
//                                                             .... 0111 = Protocol discriminator: EPS mobility management messages (0x7)
//                                                             NAS EPS Mobility Management Message Type: Attach accept (0x42)
//                                                             0000 .... = Spare half octet: 0
//                                                             .... 0... = Spare bit(s): 0x00
//                                                             .... .001 = Attach result: EPS only (1)
//                                                             GPRS Timer - T3412 value
//                                                                 GPRS Timer: 30 min
//                                                                     010. .... = Unit: value is incremented in multiples of decihours (2)
//                                                                     ...0 0101 = Timer value: 5
//                                                             Tracking area identity list - TAI list
//                                                                 Length: 6
//                                                                 0... .... = Spare bit(s): 0x00
//                                                                 .10. .... = Type of list: list of TAIs belonging to different PLMNs (2)
//                                                                 ...0 0000 = Number of elements: 0 [+1 = 1 element(s)]
//                                                                 Mobile Country Code (MCC): China (460)
//                                                                 Mobile Network Code (MNC): Unknown (11)
//                                                                 Tracking area code(TAC): 81
//                                                             ESM message container
//                                                                 Length: 49
//                                                                 ESM message container contents: 5201c101090605636d6e657405010a3900035d0150301024911f2396fefe774bffff00fa00fa005e06fefefafabfbf5832
//                                                                     0101 .... = EPS bearer identity: EPS bearer identity value 5 (5)
//                                                                     .... 0010 = Protocol discriminator: EPS session management messages (0x2)
//                                                                     Procedure transaction identity: 1
//                                                                     NAS EPS session management messages: Activate default EPS bearer context request (0xc1)
//                                                                     EPS quality of service
//                                                                         Length: 1
//                                                                         Quality of Service Class Identifier (QCI): QCI 9 (9)
//                                                                     Access Point Name
//                                                                         Length: 6
//                                                                         APN: cmnet
//                                                                     PDN address
//                                                                         Length: 5
//                                                                         0000 0... = Spare bit(s): 0x00
//                                                                         PDN type: IPv4 (1)
//                                                                         PDN IPv4: 10.57.0.3
//                                                                     Linked TI - Transaction identifier
//                                                                         Element ID: 0x5d
//                                                                         Length: 1
//                                                                         0... .... = TI Flag: The message is sent from the side that originates the TI
//                                                                         TI value: 0x05 (5)
//                                                                     Quality Of Service - Negotiated QoS
//                                                                         Element ID: 0x30
//                                                                         Length: 16
//                                                                         00.. .... = Spare bit(s): 0
//                                                                         ..10 0... = Quality of Service Delay class: Delay class 4 (best effort) (4)
//                                                                         .... .100 = Reliability class: Unacknowledged GTP/LLC/RLC, Protected data (4)
//                                                                         1001 .... = Peak throughput: Up to 256 000 octet/s (9)
//                                                                         .... 0... = Spare bit(s): 0
//                                                                         .... .001 = Precedence class: High priority (1)
//                                                                         000. .... = Spare bit(s): 0
//                                                                         ...1 1111 = Mean throughput: Best effort (31)
//                                                                         001. .... = Traffic class: Conversational class (1)
//                                                                         ...0 0... = Delivery order: Subscribed delivery order/Reserved (0)
//                                                                         .... .011 = Delivery of erroneous SDUs: Erroneous SDUs are not delivered('No') (3)
//                                                                         Maximum SDU size: 1500 octets (150)
//                                                                         Maximum bitrate for uplink: 8640 kbps (254)
//                                                                         Maximum bitrate for downlink: 8640 kbps (254)
//                                                                         0111 .... = Residual Bit Error Rate (BER): 1*10-5 (7)
//                                                                         .... 0111 = SDU error ratio: 1*10-1 (7)
//                                                                         0100 10.. = Transfer delay: 300 ms (18)
//                                                                         .... ..11 = Traffic handling priority: Priority level 3 (3)
//                                                                         Guaranteed bitrate for uplink: 0 kbps (255)
//                                                                         Guaranteed bitrate for downlink: 0 kbps (255)
//                                                                         000. .... = Spare bit(s): 0
//                                                                         ...0 .... = Signalling indication: Not optimised for signalling traffic
//                                                                         .... 0000 = Source statistics description: unknown (0)
//                                                                         Maximum bitrate for downlink (extended): 256 Mbps (250)
//                                                                         Guaranteed bitrate for downlink (extended): Use the value indicated by the Guaranteed bit rate for downlink (0)
//                                                                         Maximum bitrate for uplink (extended): 256 Mbps (250)
//                                                                         Guaranteed bitrate for uplink (extended): Use the value indicated by the Guaranteed bit rate for uplink (0)
//                                                                     APN aggregate maximum bit rate
//                                                                         Element ID: 0x5e
//                                                                         Length: 6
//                                                                         APN-AMBR for downlink: 8640 kbps
//                                                                         APN-AMBR for uplink: 8640 kbps
//                                                                         APN-AMBR for downlink (extended): 256 Mbps
//                                                                         APN-AMBR for uplink (extended): 256 Mbps
//                                                                         APN-AMBR for downlink (extended-2): 48896 Mbps
//                                                                         Total APN-AMBR for downlink: 49152.000 Mbps
//                                                                         APN-AMBR for uplink (extended-2): 48896 Mbps
//                                                                         Total APN-AMBR for uplink: 49152.000 Mbps
//                                                                     ESM cause
//                                                                         Element ID: 0x58
//                                                                         Cause: PDN type IPv4 only allowed (50)
//                                                             EPS mobile identity - GUTI
//                                                                 Element ID: 0x50
//                                                                 Length: 11
//                                                                 .... 0... = Odd/even indication: Even number of identity digits
//                                                                 .... .110 = Type of identity: GUTI (6)
//                                                                 Mobile Country Code (MCC): China (460)
//                                                                 Mobile Network Code (MNC): Unknown (11)
//                                                                 MME Group ID: 1
//                                                                 MME Code: 1
//                                                                 M-TMSI: 150064 (0x00024a30)
//                                                             EPS network feature support
//                                                                 Element ID: 0x64
//                                                                 Length: 1
//                                                                 0... .... = Control plane CIoT EPS optimization: Not supported
//                                                                 .0.. .... = EMM-REGISTERED w/o PDN connectivity: Not supported
//                                                                 ..0. .... = Support of EXTENDED SERVICE REQUEST for packet services: Not supported
//                                                                 ...0 0... = CS-LCS: no information about support of location services via CS domain is available (0)
//                                                                 .... .0.. = Location services via EPC: Not supported
//                                                                 .... ..1. = Emergency bearer services in S1 mode: Supported
//                                                                 .... ...1 = IMS voice over PS session in S1 mode: Supported
//                         Item 4: id-UESecurityCapabilities
//                             ProtocolIE-Field
//                                 id: id-UESecurityCapabilities (107)
//                                 criticality: reject (0)
//                                 value
//                                     UESecurityCapabilities
//                                         encryptionAlgorithms: e000 [bit length 16, 1110 0000  0000 0000 decimal value 57344]
//                                             1... .... .... .... = 128-EEA1: Supported
//                                             .1.. .... .... .... = 128-EEA2: Supported
//                                             ..1. .... .... .... = 128-EEA3: Supported
//                                             ...0 0000 0000 0000 = Reserved: 0x0000
//                                         integrityProtectionAlgorithms: e000 [bit length 16, 1110 0000  0000 0000 decimal value 57344]
//                                             1... .... .... .... = 128-EIA1: Supported
//                                             .1.. .... .... .... = 128-EIA2: Supported
//                                             ..1. .... .... .... = 128-EIA3: Supported
//                                             .... ..0. .... .... = EIA7: Not supported
//                                             ...0 00.0 0000 0000 = Reserved: 0x0000
//                         Item 5: id-SecurityKey
//                             ProtocolIE-Field
//                                 id: id-SecurityKey (73)
//                                 criticality: reject (0)
//                                 value
//                                     SecurityKey: 94a76c1031ded47f07324aaa71ccfa093905ac044fba08770b8f2672d5f9a61f [bit length 256]

func TestS1apInitialContextSetupRequestNasPduDecodeEncode(t *testing.T) {
	input := []byte{
		0x0, 0x9, 0x0, 0x80, 0xb7, 0x0, 0x0, 0x6, 0x0, 0x0, 0x0, 0x3,
		0x40, 0xd7, 0x4c, 0x0, 0x8, 0x0, 0x2, 0x0, 0x10, 0x0, 0x42, 0x0,
		0xa, 0x18, 0x77, 0x35, 0x94, 0x0, 0x60, 0x3b, 0x9a, 0xca, 0x0, 0x0,
		0x18, 0x0, 0x68, 0x0, 0x0, 0x34, 0x0, 0x63, 0x45, 0x0, 0x9, 0x3d,
		0xf, 0x80, 0xa, 0x58, 0x78, 0x2e, 0x0, 0x2, 0xa7, 0xc1, 0x54, 0x27,
		0x37, 0xca, 0xd4, 0x82, 0x1, 0x7, 0x42, 0x1, 0x45, 0x6, 0x40, 0x64,
		0xf0, 0x11, 0x0, 0x51, 0x0, 0x31, 0x52, 0x1, 0xc1, 0x1, 0x9, 0x6,
		0x5, 0x63, 0x6d, 0x6e, 0x65, 0x74, 0x5, 0x1, 0xa, 0x39, 0x0, 0x3,
		0x5d, 0x1, 0x50, 0x30, 0x10, 0x24, 0x91, 0x1f, 0x23, 0x96, 0xfe, 0xfe,
		0x77, 0x4b, 0xff, 0xff, 0x0, 0xfa, 0x0, 0xfa, 0x0, 0x5e, 0x6, 0xfe,
		0xfe, 0xfa, 0xfa, 0xbf, 0xbf, 0x58, 0x32, 0x50, 0xb, 0xf6, 0x64, 0xf0,
		0x11, 0x0, 0x1, 0x1, 0x0, 0x2, 0x4a, 0x30, 0x64, 0x1, 0x3, 0x0,
		0x6b, 0x0, 0x5, 0x1c, 0x0, 0xe, 0x0, 0x0, 0x0, 0x49, 0x0, 0x20,
		0x94, 0xa7, 0x6c, 0x10, 0x31, 0xde, 0xd4, 0x7f, 0x7, 0x32, 0x4a, 0xaa,
		0x71, 0xcc, 0xfa, 0x9, 0x39, 0x5, 0xac, 0x4, 0x4f, 0xba, 0x8, 0x77,
		0xb, 0x8f, 0x26, 0x72, 0xd5, 0xf9, 0xa6, 0x1f,
	}

	// decode
	buf1 := goruntime.NewBitBufferFromBytes(input, goruntime.APER)
	var decoded s1ap.S1AP_PDU
	require.NoError(t, decoded.Decode(buf1))
	require.Equal(t, s1ap.ProcedureCode(s1ap.ProcedureCode_id_InitialContextSetup), decoded.InitiatingMessage.ProcedureCode)
	require.Equal(t, s1ap.CriticalityReject, decoded.InitiatingMessage.Criticality)
	require.Equal(t, s1ap.InitiatingMessageValuePresentInitialContextSetupRequest, decoded.InitiatingMessage.Value.Present)
	require.NotNil(t, decoded.InitiatingMessage.Value.InitialContextSetupRequest)
	require.NotEmpty(t, decoded.InitiatingMessage.Value.InitialContextSetupRequest.ProtocolIEs)

	expectedJson := `{
  "Present": 1,
  "InitiatingMessage": {
    "ProcedureCode": 9,
    "Value": {
      "Present": 9,
      "InitialContextSetupRequest": {
        "ProtocolIEs": [
          {
            "Value": {
              "MME_UE_S1AP_ID": 55116
            }
          },
          {
            "Id": 8,
            "Value": {
              "Present": 1,
              "ENB_UE_S1AP_ID": 16
            }
          },
          {
            "Id": 66,
            "Value": {
              "Present": 2,
              "UEAggregateMaximumBitrate": {
                "UEaggregateMaximumBitRateDL": 2000000000,
                "UEaggregateMaximumBitRateUL": 1000000000
              }
            }
          },
          {
            "Id": 24,
            "Value": {
              "Present": 3,
              "E_RABToBeSetupListCtxtSUReq": [
                {
                  "Id": 52,
                  "Value": {
                    "E_RABToBeSetupItemCtxtSUReq": {
                      "E_RAB_ID": 5,
                      "E_RABlevelQoSParameters": {
                        "QCI": 9,
                        "AllocationRetentionPriority": {
                          "PriorityLevel": 15,
                          "Pre_emptionVulnerability": 1
                        },
                        "GbrQosInformation": {}
                      },
                      "TransportLayerAddress": {
                        "Data": "Clh4Lg==",
                        "BitLen": 32
                      },
                      "GTP_TEID": "AAKnwQ==",
                      "NAS_PDUPresent": true,
                      "NAS_PDU": "JzfK1IIBB0IBRQZAZPARAFEAMVIBwQEJBgVjbW5ldAUBCjkAA10BUDAQJJEfI5b+/ndL//8A+gD6AF4G/v76+r+/WDJQC/Zk8BEAAQEAAkowZAED"
                    }
                  }
                }
              ]
            }
          },
          {
            "Id": 107,
            "Value": {
              "Present": 4,
              "UESecurityCapabilities": {
                "EncryptionAlgorithms": {
                  "Data": "4AA=",
                  "BitLen": 16
                },
                "IntegrityProtectionAlgorithms": {
                  "Data": "4AA=",
                  "BitLen": 16
                }
              }
            }
          },
          {
            "Id": 73,
            "Value": {
              "Present": 5,
              "SecurityKey": {
                "Data": "lKdsEDHe1H8HMkqqccz6CTkFrARPugh3C48mctX5ph8=",
                "BitLen": 256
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
