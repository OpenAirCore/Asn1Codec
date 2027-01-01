package ngap

import (
	"encoding/json"
	"testing"

	s1ap "codeup.aliyun.com/radionxt/Asn1Codec/gen/go/s1ap"
	"codeup.aliyun.com/radionxt/Asn1Codec/runtime/goruntime"

	"github.com/stretchr/testify/require"
)

// Captured from s1ap.pcap frame 155 (134 octets, APER).
//     SACK (Ack=109, Arwnd=106496) , E-RABSetupRequest, Activate default EPS bearer context request (PDN type IPv4 only allowed)
//
// S1 Application Protocol
//     S1AP-PDU: initiatingMessage (0)
//         initiatingMessage
//             procedureCode: id-E-RABSetup (5)
//             criticality: reject (0)
//             value
//                 E-RABSetupRequest
//                     protocolIEs: 3 items
//                         Item 0: id-MME-UE-S1AP-ID
//                             ProtocolIE-Field
//                                 id: id-MME-UE-S1AP-ID (0)
//                                 criticality: reject (0)
//                                 value
//                                     MME-UE-S1AP-ID: 11282
//                         Item 1: id-eNB-UE-S1AP-ID
//                             ProtocolIE-Field
//                                 id: id-eNB-UE-S1AP-ID (8)
//                                 criticality: reject (0)
//                                 value
//                                     ENB-UE-S1AP-ID: 15
//                         Item 2: id-E-RABToBeSetupListBearerSUReq
//                             ProtocolIE-Field
//                                 id: id-E-RABToBeSetupListBearerSUReq (16)
//                                 criticality: reject (0)
//                                 value
//                                     E-RABToBeSetupListBearerSUReq: 1 item
//                                         Item 0: id-E-RABToBeSetupItemBearerSUReq
//                                             ProtocolIE-SingleContainer
//                                                 id: id-E-RABToBeSetupItemBearerSUReq (17)
//                                                 criticality: reject (0)
//                                                 value
//                                                     E-RABToBeSetupItemBearerSUReq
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
//                                                         nAS-PDU: 27798194bb026202c101050403696d7305010a3a00035d0160301024911fe396fefe7749ffff00fa00fa005e06fefefafabfbf583227228080211002000010810672727272830608080404000d0472727272000c040a58a028
//                                                         Non-Access-Stratum (NAS)PDU
//                                                             0010 .... = Security header type: Integrity protected and ciphered (2)
//                                                             .... 0111 = Protocol discriminator: EPS mobility management messages (0x7)
//                                                             Message authentication code: 0x798194bb
//                                                             Sequence number: 2
//                                                             0110 .... = EPS bearer identity: EPS bearer identity value 6 (6)
//                                                             .... 0010 = Protocol discriminator: EPS session management messages (0x2)
//                                                             Procedure transaction identity: 2
//                                                             NAS EPS session management messages: Activate default EPS bearer context request (0xc1)
//                                                             EPS quality of service
//                                                                 Length: 1
//                                                                 Quality of Service Class Identifier (QCI): QCI 5 (5)
//                                                             Access Point Name
//                                                                 Length: 4
//                                                                 APN: ims
//                                                             PDN address
//                                                                 Length: 5
//                                                                 0000 0... = Spare bit(s): 0x00
//                                                                 PDN type: IPv4 (1)
//                                                                 PDN IPv4: 10.58.0.3
//                                                             Linked TI - Transaction identifier
//                                                                 Element ID: 0x5d
//                                                                 Length: 1
//                                                                 0... .... = TI Flag: The message is sent from the side that originates the TI
//                                                                 TI value: 0x06 (6)
//                                                             Quality Of Service - Negotiated QoS
//                                                                 Element ID: 0x30
//                                                                 Length: 16
//                                                                 00.. .... = Spare bit(s): 0
//                                                                 ..10 0... = Quality of Service Delay class: Delay class 4 (best effort) (4)
//                                                                 .... .100 = Reliability class: Unacknowledged GTP/LLC/RLC, Protected data (4)
//                                                                 1001 .... = Peak throughput: Up to 256 000 octet/s (9)
//                                                                 .... 0... = Spare bit(s): 0
//                                                                 .... .001 = Precedence class: High priority (1)
//                                                                 000. .... = Spare bit(s): 0
//                                                                 ...1 1111 = Mean throughput: Best effort (31)
//                                                                 111. .... = Traffic class: Reserved (7)
//                                                                 ...0 0... = Delivery order: Subscribed delivery order/Reserved (0)
//                                                                 .... .011 = Delivery of erroneous SDUs: Erroneous SDUs are not delivered('No') (3)
//                                                                 Maximum SDU size: 1500 octets (150)
//                                                                 Maximum bitrate for uplink: 8640 kbps (254)
//                                                                 Maximum bitrate for downlink: 8640 kbps (254)
//                                                                 0111 .... = Residual Bit Error Rate (BER): 1*10-5 (7)
//                                                                 .... 0111 = SDU error ratio: 1*10-1 (7)
//                                                                 0100 10.. = Transfer delay: 300 ms (18)
//                                                                 .... ..01 = Traffic handling priority: Priority level 1 (1)
//                                                                 Guaranteed bitrate for uplink: 0 kbps (255)
//                                                                 Guaranteed bitrate for downlink: 0 kbps (255)
//                                                                 000. .... = Spare bit(s): 0
//                                                                 ...0 .... = Signalling indication: Not optimised for signalling traffic
//                                                                 .... 0000 = Source statistics description: unknown (0)
//                                                                 Maximum bitrate for downlink (extended): 256 Mbps (250)
//                                                                 Guaranteed bitrate for downlink (extended): Use the value indicated by the Guaranteed bit rate for downlink (0)
//                                                                 Maximum bitrate for uplink (extended): 256 Mbps (250)
//                                                                 Guaranteed bitrate for uplink (extended): Use the value indicated by the Guaranteed bit rate for uplink (0)
//                                                             APN aggregate maximum bit rate
//                                                                 Element ID: 0x5e
//                                                                 Length: 6
//                                                                 APN-AMBR for downlink: 8640 kbps
//                                                                 APN-AMBR for uplink: 8640 kbps
//                                                                 APN-AMBR for downlink (extended): 256 Mbps
//                                                                 APN-AMBR for uplink (extended): 256 Mbps
//                                                                 APN-AMBR for downlink (extended-2): 48896 Mbps
//                                                                 Total APN-AMBR for downlink: 49152.000 Mbps
//                                                                 APN-AMBR for uplink (extended-2): 48896 Mbps
//                                                                 Total APN-AMBR for uplink: 49152.000 Mbps
//                                                             ESM cause
//                                                                 Element ID: 0x58
//                                                                 Cause: PDN type IPv4 only allowed (50)
//                                                             Protocol Configuration Options
//                                                                 Element ID: 0x27
//                                                                 Length: 34
//                                                                 [Link direction: Network to MS (1)]
//                                                                 1... .... = Extension: True
//                                                                 .... .000 = Configuration Protocol: PPP for use with IP PDP type or IP PDN type (0)
//                                                                 Protocol or Container ID: Internet Protocol Control Protocol (0x8021)
//                                                                     Length: 0x10 (16)
//                                                                     PPP IP Control Protocol
//                                                                         Code: Configuration Ack (2)
//                                                                         Identifier: 0 (0x00)
//                                                                         Length: 16
//                                                                         Options: (12 bytes), Primary DNS Server IP Address, Secondary DNS Server IP Address
//                                                                             Primary DNS Server IP Address
//                                                                                 Type: Primary DNS Server IP Address (129)
//                                                                                 Length: 6
//                                                                                 Primary DNS Address: 114.114.114.114
//                                                                             Secondary DNS Server IP Address
//                                                                                 Type: Secondary DNS Server IP Address (131)
//                                                                                 Length: 6
//                                                                                 Secondary DNS Address: 8.8.4.4
//                                                                 Protocol or Container ID: DNS Server IPv4 Address (0x000d)
//                                                                     Length: 0x04 (4)
//                                                                     IPv4: 114.114.114.114
//                                                                 Protocol or Container ID: P-CSCF IPv4 Address (0x000c)
//                                                                     Length: 0x04 (4)
//                                                                     IPv4: 10.88.160.40

func TestS1apE_RABSetupRequestDecodeEncode(t *testing.T) {
	input := []byte{
		0x0, 0x5, 0x0, 0x80, 0x81, 0x0, 0x0, 0x3, 0x0, 0x0, 0x0, 0x3,
		0x40, 0x2c, 0x12, 0x0, 0x8, 0x0, 0x2, 0x0, 0xf, 0x0, 0x10, 0x0,
		0x6d, 0x0, 0x0, 0x11, 0x0, 0x68, 0xc, 0x0, 0x5, 0x3e, 0xf, 0x80,
		0xa, 0x58, 0x78, 0x2e, 0x0, 0x0, 0x20, 0x6d, 0x59, 0x27, 0x79, 0x81,
		0x94, 0xbb, 0x2, 0x62, 0x2, 0xc1, 0x1, 0x5, 0x4, 0x3, 0x69, 0x6d,
		0x73, 0x5, 0x1, 0xa, 0x3a, 0x0, 0x3, 0x5d, 0x1, 0x60, 0x30, 0x10,
		0x24, 0x91, 0x1f, 0xe3, 0x96, 0xfe, 0xfe, 0x77, 0x49, 0xff, 0xff, 0x0,
		0xfa, 0x0, 0xfa, 0x0, 0x5e, 0x6, 0xfe, 0xfe, 0xfa, 0xfa, 0xbf, 0xbf,
		0x58, 0x32, 0x27, 0x22, 0x80, 0x80, 0x21, 0x10, 0x2, 0x0, 0x0, 0x10,
		0x81, 0x6, 0x72, 0x72, 0x72, 0x72, 0x83, 0x6, 0x8, 0x8, 0x4, 0x4,
		0x0, 0xd, 0x4, 0x72, 0x72, 0x72, 0x72, 0x0, 0xc, 0x4, 0xa, 0x58,
		0xa0, 0x28}

	// decode
	buf1 := goruntime.NewBitBufferFromBytes(input, goruntime.APER)
	var decoded s1ap.S1AP_PDU
	require.NoError(t, decoded.Decode(buf1))
	require.Equal(t, s1ap.ProcedureCode(s1ap.ProcedureCode_id_E_RABSetup), decoded.InitiatingMessage.ProcedureCode)
	require.Equal(t, s1ap.CriticalityReject, decoded.InitiatingMessage.Criticality)
	require.Equal(t, s1ap.InitiatingMessageValuePresentE_RABSetupRequest, decoded.InitiatingMessage.Value.Present)
	require.NotNil(t, decoded.InitiatingMessage.Value.E_RABSetupRequest)
	require.NotEmpty(t, decoded.InitiatingMessage.Value.E_RABSetupRequest.ProtocolIEs)

	expectedJson := `{
  "Present": 1,
  "InitiatingMessage": {
    "ProcedureCode": 5,
    "Value": {
      "Present": 5,
      "E_RABSetupRequest": {
        "ProtocolIEs": [
          {
            "Value": {
              "MME_UE_S1AP_ID": 11282
            }
          },
          {
            "Id": 8,
            "Value": {
              "Present": 1,
              "ENB_UE_S1AP_ID": 15
            }
          },
          {
            "Id": 16,
            "Value": {
              "Present": 3,
              "E_RABToBeSetupListBearerSUReq": [
                {
                  "Id": 17,
                  "Value": {
                    "E_RABToBeSetupItemBearerSUReq": {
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
                      "GTP_TEID": "AAAgbQ==",
                      "NAS_PDU": "J3mBlLsCYgLBAQUEA2ltcwUBCjoAA10BYDAQJJEf45b+/ndJ//8A+gD6AF4G/v76+r+/WDInIoCAIRACAAAQgQZycnJygwYICAQEAA0EcnJycgAMBApYoCg="
                    }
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

// Captured from 4ho5.pcap frame 2302 (194 octets, APER).
//     E-RABSetupRequest, Activate dedicated EPS bearer context request
//
// Unlike the existing test, E_RABlevelQoSParameters here carries a populated
// GbrQosInformation (all four bitrates present).
//
// S1 Application Protocol
//     S1AP-PDU: initiatingMessage (0)
//         initiatingMessage
//             procedureCode: id-E-RABSetup (5)
//             criticality: reject (0)
//             value
//                 E-RABSetupRequest
//                     protocolIEs: 3 items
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
//                         Item 2: id-E-RABToBeSetupListBearerSUReq
//                             ProtocolIE-Field
//                                 id: id-E-RABToBeSetupListBearerSUReq (16)
//                                 criticality: reject (0)
//                                 value
//                                     E-RABToBeSetupListBearerSUReq: 1 item
//                                         Item 0: id-E-RABToBeSetupItemBearerSUReq
//                                             ProtocolIE-SingleContainer
//                                                 id: id-E-RABToBeSetupItemBearerSUReq (17)
//                                                 criticality: reject (0)
//                                                 value
//                                                     E-RABToBeSetupItemBearerSUReq
//                                                         e-RAB-ID: 7
//                                                         e-RABlevelQoSParameters
//                                                             qCI: 1
//                                                             allocationRetentionPriority
//                                                                 priorityLevel: highest (1)
//                                                                 pre-emptionCapability: may-trigger-pre-emption (1)
//                                                                 pre-emptionVulnerability: not-pre-emptable (0)
//                                                             gbrQosInformation
//                                                                 e-RAB-MaximumBitrateDL: 41000bits/s
//                                                                 e-RAB-MaximumBitrateUL: 41000bits/s
//                                                                 e-RAB-GuaranteedBitrateDL: 41000bits/s
//                                                                 e-RAB-GuaranteedBitrateUL: 41000bits/s
//                                                         transportLayerAddress: 0a58782e [bit length 32, 0000 1010  0101 1000  0111 1000  0010 1110 decimal value 173570094]
//                                                             transportLayerAddress(IPv4): 10.88.120.46
//                                                         gTP-TEID: 0002a806
//                                                         nAS-PDU [truncated]: 273aa35c0c037200c506050129292929752410011a3011100a3a0005ffffffff110a3a0003ffffffff50793e40791a21021a3011110a3a0003ffffffff100a3a0005ffffffff40791a50793e12031a3011100a3a0005ffffffff110a3a0003ffffffff50793f40791b23041a30
//                                                         Non-Access-Stratum (NAS)PDU
//                                                             0010 .... = Security header type: Integrity protected and ciphered (2)
//                                                             .... 0111 = Protocol discriminator: EPS mobility management messages (0x7)
//                                                             Message authentication code: 0x3aa35c0c
//                                                             Sequence number: 3
//                                                             0111 .... = EPS bearer identity: EPS bearer identity value 7 (7)
//                                                             .... 0010 = Protocol discriminator: EPS session management messages (0x2)
//                                                             Procedure transaction identity: 0
//                                                             NAS EPS session management messages: Activate dedicated EPS bearer context request (0xc5)
//                                                             0000 .... = Spare half octet: 0
//                                                             .... 0110 = Linked EPS bearer identity: EPS bearer identity value 6 (6)
//                                                             EPS quality of service
//                                                                 Length: 5
//                                                                 Quality of Service Class Identifier (QCI): QCI 1 (1)
//                                                                 Maximum bit rate for uplink: 41 kbps
//                                                                 Maximum bit rate for downlink: 41 kbps
//                                                                 Guaranteed bit rate for uplink: 41 kbps
//                                                                 Guaranteed bit rate for downlink: 41 kbps
//                                                             Traffic Flow Template
//                                                                 Length: 117
//                                                                 001. .... = TFT operation code: Create new TFT (1)
//                                                                 ...0 .... = E bit: Parameters list is not included
//                                                                 .... 0100 = Number of packet filters: 4
//                                                                 Packet filter: 0
//                                                                     00.. .... = Spare bit(s): 0
//                                                                     ..01 .... = Packet filter direction: Downlink only (1)
//                                                                     .... 0000 = Packet filter identifier: 1 (0)
//                                                                     Packet evaluation precedence: 0x01 (1)
//                                                                     Packet filter length: 0x1a (26)
//                                                                     Packet filter component type identifier: Protocol identifier/Next header type (48)
//                                                                         Protocol/header: UDP (0x11)
//                                                                     Packet filter component type identifier: IPv4 remote address type (16)
//                                                                         IPv4 address: 10.58.0.5
//                                                                         IPv4 address mask: 255.255.255.255
//                                                                     Packet filter component type identifier: IPv4 local address type (17)
//                                                                         IPv4 address: 10.58.0.3
//                                                                         IPv4 address mask: 255.255.255.255
//                                                                     Packet filter component type identifier: Single remote port type (80)
//                                                                         Port: 31038
//                                                                     Packet filter component type identifier: Single local port type (64)
//                                                                         Port: 31002
//                                                                 Packet filter: 1
//                                                                     00.. .... = Spare bit(s): 0
//                                                                     ..10 .... = Packet filter direction: Uplink only (2)
//                                                                     .... 0001 = Packet filter identifier: 2 (1)
//                                                                     Packet evaluation precedence: 0x02 (2)
//                                                                     Packet filter length: 0x1a (26)
//                                                                     Packet filter component type identifier: Protocol identifier/Next header type (48)
//                                                                         Protocol/header: UDP (0x11)
//                                                                     Packet filter component type identifier: IPv4 local address type (17)
//                                                                         IPv4 address: 10.58.0.3
//                                                                         IPv4 address mask: 255.255.255.255
//                                                                     Packet filter component type identifier: IPv4 remote address type (16)
//                                                                         IPv4 address: 10.58.0.5
//                                                                         IPv4 address mask: 255.255.255.255
//                                                                     Packet filter component type identifier: Single local port type (64)
//                                                                         Port: 31002
//                                                                     Packet filter component type identifier: Single remote port type (80)
//                                                                         Port: 31038
//                                                                 Packet filter: 2
//                                                                     00.. .... = Spare bit(s): 0
//                                                                     ..01 .... = Packet filter direction: Downlink only (1)
//                                                                     .... 0010 = Packet filter identifier: 3 (2)
//                                                                     Packet evaluation precedence: 0x03 (3)
//                                                                     Packet filter length: 0x1a (26)
//                                                                     Packet filter component type identifier: Protocol identifier/Next header type (48)
//                                                                         Protocol/header: UDP (0x11)
//                                                                     Packet filter component type identifier: IPv4 remote address type (16)
//                                                                         IPv4 address: 10.58.0.5
//                                                                         IPv4 address mask: 255.255.255.255
//                                                                     Packet filter component type identifier: IPv4 local address type (17)
//                                                                         IPv4 address: 10.58.0.3
//                                                                         IPv4 address mask: 255.255.255.255
//                                                                     Packet filter component type identifier: Single remote port type (80)
//                                                                         Port: 31039
//                                                                     Packet filter component type identifier: Single local port type (64)
//                                                                         Port: 31003
//                                                                 Packet filter: 3
//                                                                     00.. .... = Spare bit(s): 0
//                                                                     ..10 .... = Packet filter direction: Uplink only (2)
//                                                                     .... 0011 = Packet filter identifier: 4 (3)
//                                                                     Packet evaluation precedence: 0x04 (4)
//                                                                     Packet filter length: 0x1a (26)
//                                                                     Packet filter component type identifier: Protocol identifier/Next header type (48)
//                                                                         Protocol/header: UDP (0x11)
//                                                                     Packet filter component type identifier: IPv4 local address type (17)
//                                                                         IPv4 address: 10.58.0.3
//                                                                         IPv4 address mask: 255.255.255.255
//                                                                     Packet filter component type identifier: IPv4 remote address type (16)
//                                                                         IPv4 address: 10.58.0.5
//                                                                         IPv4 address mask: 255.255.255.255
//                                                                     Packet filter component type identifier: Single local port type (64)
//                                                                         Port: 31003
//                                                                     Packet filter component type identifier: Single remote port type (80)
//                                                                         Port: 31039

func TestS1apE_RABSetupRequestGbrQosDecodeEncode(t *testing.T) {
	input := []byte{
		0x0, 0x5, 0x0, 0x80, 0xbd, 0x0, 0x0, 0x3, 0x0, 0x0, 0x0, 0x3,
		0x40, 0xd7, 0x4c, 0x0, 0x8, 0x0, 0x2, 0x0, 0x10, 0x0, 0x10, 0x0,
		0x80, 0xa8, 0x0, 0x0, 0x11, 0x0, 0x80, 0xa2, 0xe, 0x80, 0x1, 0x6,
		0x8, 0xa0, 0x28, 0x20, 0xa0, 0x28, 0x20, 0xa0, 0x28, 0x20, 0xa0, 0x28,
		0xf, 0x80, 0xa, 0x58, 0x78, 0x2e, 0x0, 0x2, 0xa8, 0x6, 0x80, 0x86,
		0x27, 0x3a, 0xa3, 0x5c, 0xc, 0x3, 0x72, 0x0, 0xc5, 0x6, 0x5, 0x1,
		0x29, 0x29, 0x29, 0x29, 0x75, 0x24, 0x10, 0x1, 0x1a, 0x30, 0x11, 0x10,
		0xa, 0x3a, 0x0, 0x5, 0xff, 0xff, 0xff, 0xff, 0x11, 0xa, 0x3a, 0x0,
		0x3, 0xff, 0xff, 0xff, 0xff, 0x50, 0x79, 0x3e, 0x40, 0x79, 0x1a, 0x21,
		0x2, 0x1a, 0x30, 0x11, 0x11, 0xa, 0x3a, 0x0, 0x3, 0xff, 0xff, 0xff,
		0xff, 0x10, 0xa, 0x3a, 0x0, 0x5, 0xff, 0xff, 0xff, 0xff, 0x40, 0x79,
		0x1a, 0x50, 0x79, 0x3e, 0x12, 0x3, 0x1a, 0x30, 0x11, 0x10, 0xa, 0x3a,
		0x0, 0x5, 0xff, 0xff, 0xff, 0xff, 0x11, 0xa, 0x3a, 0x0, 0x3, 0xff,
		0xff, 0xff, 0xff, 0x50, 0x79, 0x3f, 0x40, 0x79, 0x1b, 0x23, 0x4, 0x1a,
		0x30, 0x11, 0x11, 0xa, 0x3a, 0x0, 0x3, 0xff, 0xff, 0xff, 0xff, 0x10,
		0xa, 0x3a, 0x0, 0x5, 0xff, 0xff, 0xff, 0xff, 0x40, 0x79, 0x1b, 0x50,
		0x79, 0x3f,
	}

	// decode
	buf1 := goruntime.NewBitBufferFromBytes(input, goruntime.APER)
	var decoded s1ap.S1AP_PDU
	require.NoError(t, decoded.Decode(buf1))
	require.Equal(t, s1ap.ProcedureCode(s1ap.ProcedureCode_id_E_RABSetup), decoded.InitiatingMessage.ProcedureCode)
	require.Equal(t, s1ap.CriticalityReject, decoded.InitiatingMessage.Criticality)
	require.Equal(t, s1ap.InitiatingMessageValuePresentE_RABSetupRequest, decoded.InitiatingMessage.Value.Present)
	require.NotNil(t, decoded.InitiatingMessage.Value.E_RABSetupRequest)
	require.NotEmpty(t, decoded.InitiatingMessage.Value.E_RABSetupRequest.ProtocolIEs)

	expectedJson := `{
  "Present": 1,
  "InitiatingMessage": {
    "ProcedureCode": 5,
    "Value": {
      "Present": 5,
      "E_RABSetupRequest": {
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
            "Id": 16,
            "Value": {
              "Present": 3,
              "E_RABToBeSetupListBearerSUReq": [
                {
                  "Id": 17,
                  "Value": {
                    "E_RABToBeSetupItemBearerSUReq": {
                      "E_RAB_ID": 7,
                      "E_RABlevelQoSParameters": {
                        "QCI": 1,
                        "AllocationRetentionPriority": {
                          "PriorityLevel": 1,
                          "Pre_emptionCapability": 1
                        },
                        "GbrQosInformationPresent": true,
                        "GbrQosInformation": {
                          "E_RAB_MaximumBitrateDL": 41000,
                          "E_RAB_MaximumBitrateUL": 41000,
                          "E_RAB_GuaranteedBitrateDL": 41000,
                          "E_RAB_GuaranteedBitrateUL": 41000
                        }
                      },
                      "TransportLayerAddress": {
                        "Data": "Clh4Lg==",
                        "BitLen": 32
                      },
                      "GTP_TEID": "AAKoBg==",
                      "NAS_PDU": "JzqjXAwDcgDFBgUBKSkpKXUkEAEaMBEQCjoABf////8RCjoAA/////9QeT5AeRohAhowEREKOgAD/////xAKOgAF/////0B5GlB5PhIDGjAREAo6AAX/////EQo6AAP/////UHk/QHkbIwQaMBERCjoAA/////8QCjoABf////9AeRtQeT8="
                    }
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
