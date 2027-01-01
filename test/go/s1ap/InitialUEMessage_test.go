package ngap

import (
	"encoding/json"
	"testing"

	s1ap "codeup.aliyun.com/radionxt/Asn1Codec/gen/go/s1ap"
	"codeup.aliyun.com/radionxt/Asn1Codec/runtime/goruntime"

	"github.com/stretchr/testify/require"
)

// S1 Application Protocol
//     S1AP-PDU: initiatingMessage (0)
//         initiatingMessage
//             procedureCode: id-initialUEMessage (12)
//             criticality: ignore (1)
//             value
//                 InitialUEMessage
//                     protocolIEs: 6 items
//                         Item 0: id-eNB-UE-S1AP-ID
//                             ProtocolIE-Field
//                                 id: id-eNB-UE-S1AP-ID (8)
//                                 criticality: reject (0)
//                                 value
//                                     ENB-UE-S1AP-ID: 77
//                         Item 1: id-NAS-PDU
//                             ProtocolIE-Field
//                                 id: id-NAS-PDU (26)
//                                 criticality: reject (0)
//                                 value
//                                     NAS-PDU: c70c8cda
//                                     Non-Access-Stratum (NAS)PDU
//                                         1100 .... = Security header type: Security header for the SERVICE REQUEST message (12)
//                                         .... 0111 = Protocol discriminator: EPS mobility management messages (0x7)
//                                         KSI and sequence number
//                                             000. .... = NAS key set identifier:  (0)
//                                             ...0 1100 = Sequence number (short): 12
//                                         Short MAC - Message authentication code (short)
//                                             Message authentication code (short): 0x8cda
//                         Item 2: id-TAI
//                             ProtocolIE-Field
//                                 id: id-TAI (67)
//                                 criticality: reject (0)
//                                 value
//                                     TAI
//                                         pLMNidentity: 00f110
//                                         Mobile Country Code (MCC): Test network (001)
//                                         Mobile Network Code (MNC): Test network (01)
//                                         tAC: 81 (0x0051)
//                         Item 3: id-EUTRAN-CGI
//                             ProtocolIE-Field
//                                 id: id-EUTRAN-CGI (100)
//                                 criticality: ignore (1)
//                                 value
//                                     EUTRAN-CGI
//                                         pLMNidentity: 00f110
//                                         Mobile Country Code (MCC): Test network (001)
//                                         Mobile Network Code (MNC): Test network (01)
//                                         0001 1101 0101 0110 1011 0000 0001 .... = cell-ID: 0x1d56b01
//                         Item 4: id-RRC-Establishment-Cause
//                             ProtocolIE-Field
//                                 id: id-RRC-Establishment-Cause (134)
//                                 criticality: ignore (1)
//                                 value
//                                     RRC-Establishment-Cause: mt-Access (2)
//                         Item 5: id-S-TMSI
//                             ProtocolIE-Field
//                                 id: id-S-TMSI (96)
//                                 criticality: reject (0)
//                                 value
//                                     S-TMSI
//                                         mMEC: 1 (0x01)
//                                         m-TMSI: 1452852320 (0x5698c460)

func TestS1apInitialUEMessageDecodeEncode(t *testing.T) {
	input := []byte{0x0, 0xc, 0x40, 0x37, 0x0, 0x0, 0x6, 0x0, 0x8, 0x0, 0x2, 0x0, 0x4d, 0x0, 0x1a, 0x0, 0x5, 0x4, 0xc7, 0xc, 0x8c, 0xda, 0x0, 0x43, 0x0,
		0x6, 0x0, 0x0, 0xf1, 0x10, 0x0, 0x51, 0x0, 0x64, 0x40, 0x8, 0x0, 0x0, 0xf1, 0x10, 0x1d, 0x56, 0xb0, 0x10, 0x0, 0x86, 0x40, 0x1, 0x20, 0x0, 0x60, 0x0,
		0x6, 0x0, 0x40, 0x56, 0x98, 0xc4, 0x60}

	// decode
	buf1 := goruntime.NewBitBufferFromBytes(input, goruntime.APER)
	var decoded s1ap.S1AP_PDU
	require.NoError(t, decoded.Decode(buf1))
	require.Equal(t, s1ap.ProcedureCode(s1ap.ProcedureCode_id_initialUEMessage), decoded.InitiatingMessage.ProcedureCode)
	require.Equal(t, s1ap.CriticalityIgnore, decoded.InitiatingMessage.Criticality)
	require.Equal(t, s1ap.InitiatingMessageValuePresentInitialUEMessage, decoded.InitiatingMessage.Value.Present)
	require.NotNil(t, decoded.InitiatingMessage.Value.InitialUEMessage)
	require.NotEmpty(t, decoded.InitiatingMessage.Value.InitialUEMessage.ProtocolIEs)

	expectedJson := `{
  "Present": 1,
  "InitiatingMessage": {
    "ProcedureCode": 12,
    "Criticality": 1,
    "Value": {
      "Present": 13,
      "InitialUEMessage": {
        "ProtocolIEs": [
          {
            "Id": 8,
            "Value": {
              "ENB_UE_S1AP_ID": 77
            }
          },
          {
            "Id": 26,
            "Value": {
              "Present": 1,
              "NAS_PDU": "xwyM2g=="
            }
          },
          {
            "Id": 67,
            "Value": {
              "Present": 2,
              "TAI": {
                "PLMNidentity": "APEQ",
                "TAC": "AFE="
              }
            }
          },
          {
            "Id": 100,
            "Criticality": 1,
            "Value": {
              "Present": 3,
              "EUTRAN_CGI": {
                "PLMNidentity": "APEQ",
                "Cell_ID": {
                  "Data": "HVawEA==",
                  "BitLen": 28
                }
              }
            }
          },
          {
            "Id": 134,
            "Criticality": 1,
            "Value": {
              "Present": 4,
              "RRC_Establishment_Cause": 2
            }
          },
          {
            "Id": 96,
            "Value": {
              "Present": 5,
              "S_TMSI": {
                "MMEC": "AQ==",
                "M_TMSI": "VpjEYA=="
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

// Captured from 4ho5.pcap frame 3501 (161 octets, APER).
//     InitialUEMessage, Tracking area update request
//
// The existing InitialUEMessage test carries S-TMSI; this one carries GUMMEI.
//
// S1 Application Protocol
//     S1AP-PDU: initiatingMessage (0)
//         initiatingMessage
//             procedureCode: id-initialUEMessage (12)
//             criticality: ignore (1)
//             value
//                 InitialUEMessage
//                     protocolIEs: 6 items
//                         Item 0: id-eNB-UE-S1AP-ID
//                             ProtocolIE-Field
//                                 id: id-eNB-UE-S1AP-ID (8)
//                                 criticality: reject (0)
//                                 value
//                                     ENB-UE-S1AP-ID: 1
//                         Item 1: id-NAS-PDU
//                             ProtocolIE-Field
//                                 id: id-NAS-PDU (26)
//                                 criticality: reject (0)
//                                 value
//                                     NAS-PDU: 178741af19030748580bf664f01101004100024a31500bf664f0110001019af69cb15807f0f0c0c00180305264f01100515c2000a157022000310465603c011103575882200b6014005230200243c0008040080402600400021f005d0103e06f04f000f0006d0102
//                                     Non-Access-Stratum (NAS)PDU
//                                         0001 .... = Security header type: Integrity protected (1)
//                                         .... 0111 = Protocol discriminator: EPS mobility management messages (0x7)
//                                         Message authentication code: 0x8741af19
//                                         Sequence number: 3
//                                         0000 .... = Security header type: Plain NAS message, not security protected (0)
//                                         .... 0111 = Protocol discriminator: EPS mobility management messages (0x7)
//                                         NAS EPS Mobility Management Message Type: Tracking area update request (0x48)
//                                         0... .... = Type of security context flag (TSC): Native security context (for KSIasme or KSIamf)
//                                         .101 .... = NAS key set identifier:  (5) ASME
//                                         .... 1... = Active flag: Bearer establishment requested
//                                         .... .000 = EPS update type value: TA updating (0)
//                                         EPS mobile identity - Old GUTI
//                                             Length: 11
//                                             .... 0... = Odd/even indication: Even number of identity digits
//                                             .... .110 = Type of identity: GUTI (6)
//                                             Mobile Country Code (MCC): China (460)
//                                             Mobile Network Code (MNC): Unknown (11)
//                                             MME Group ID: 256
//                                             MME Code: 65
//                                             M-TMSI: 150065 (0x00024a31)
//                                         EPS mobile identity - Additional GUTI
//                                             Element ID: 0x50
//                                             Length: 11
//                                             .... 0... = Odd/even indication: Even number of identity digits
//                                             .... .110 = Type of identity: GUTI (6)
//                                             Mobile Country Code (MCC): China (460)
//                                             Mobile Network Code (MNC): Unknown (11)
//                                             MME Group ID: 1
//                                             MME Code: 1
//                                             M-TMSI: 2599853233 (0x9af69cb1)
//                                         UE network capability
//                                             Element ID: 0x58
//                                             Length: 7
//                                             1... .... = EEA0: Supported
//                                             .1.. .... = 128-EEA1: Supported
//                                             ..1. .... = 128-EEA2: Supported
//                                             ...1 .... = 128-EEA3: Supported
//                                             .... 0... = EEA4: Not supported
//                                             .... .0.. = EEA5: Not supported
//                                             .... ..0. = EEA6: Not supported
//                                             .... ...0 = EEA7: Not supported
//                                             1... .... = EIA0: Supported
//                                             .1.. .... = 128-EIA1: Supported
//                                             ..1. .... = 128-EIA2: Supported
//                                             ...1 .... = 128-EIA3: Supported
//                                             .... 0... = EIA4: Not supported
//                                             .... .0.. = EIA5: Not supported
//                                             .... ..0. = EIA6: Not supported
//                                             .... ...0 = EPS-UPIP: Not supported
//                                             1... .... = UEA0: Supported
//                                             .1.. .... = UEA1: Supported
//                                             ..0. .... = UEA2: Not supported
//                                             ...0 .... = UEA3: Not supported
//                                             .... 0... = UEA4: Not supported
//                                             .... .0.. = UEA5: Not supported
//                                             .... ..0. = UEA6: Not supported
//                                             .... ...0 = UEA7: Not supported
//                                             1... .... = UCS2 support (UCS2): The UE has no preference between the use of the default alphabet and the use of UCS2
//                                             .1.. .... = UMTS integrity algorithm UIA1: Supported
//                                             ..0. .... = UMTS integrity algorithm UIA2: Not supported
//                                             ...0 .... = UMTS integrity algorithm UIA3: Not supported
//                                             .... 0... = UMTS integrity algorithm UIA4: Not supported
//                                             .... .0.. = UMTS integrity algorithm UIA5: Not supported
//                                             .... ..0. = UMTS integrity algorithm UIA6: Not supported
//                                             .... ...0 = UMTS integrity algorithm UIA7: Not supported
//                                             0... .... = ProSe direct discovery: Not supported
//                                             .0.. .... = ProSe: Not supported
//                                             ..0. .... = H.245 After SRVCC Handover: Not supported
//                                             ...0 .... = Access class control for CSFB: Not supported
//                                             .... 0... = LTE Positioning Protocol: Not supported
//                                             .... .0.. = Location services (LCS) notification mechanisms: Not supported
//                                             .... ..0. = SRVCC from E-UTRAN to cdma2000 1xCS: Not supported
//                                             .... ...1 = Notification procedure: Supported
//                                             1... .... = Extended protocol configuration options: Supported
//                                             .0.. .... = Header compression for control plane CIoT EPS optimization: Not supported
//                                             ..0. .... = EMM-REGISTERED w/o PDN connectivity: Not supported
//                                             ...0 .... = S1-U data transfer: Not supported
//                                             .... 0... = User plane CIoT EPS optimization: Not supported
//                                             .... .0.. = Control plane CIoT EPS optimization: Not supported
//                                             .... ..0. = ProSe UE-to-network relay: Not supported
//                                             .... ...0 = ProSe direct communication: Not supported
//                                             0... .... = Signalling for a maximum number of 15 EPS bearer contexts: Not supported
//                                             .0.. .... = Service gap control: Not supported
//                                             ..1. .... = N1 mode for 3GPP access: Supported
//                                             ...1 .... = Dual connectivity with NR: Supported
//                                             .... 0... = Control plane data backoff: Not supported
//                                             .... .0.. = Restriction on use of enhanced coverage: Not supported
//                                             .... ..0. = V2X communication over PC5: Not supported
//                                             .... ...0 = Multiple DRB: Not supported
//                                         Tracking area identity - Last visited registered TAI
//                                             Element ID: 0x52
//                                             Mobile Country Code (MCC): China (460)
//                                             Mobile Network Code (MNC): Unknown (11)
//                                             Tracking area code(TAC): 81
//                                         DRX Parameter
//                                             Element ID: 0x5c
//                                             SPLIT PG CYCLE CODE: 32 (32)
//                                             0000 .... = CN Specific DRX cycle length coefficient: CN Specific DRX cycle length coefficient / value not specified by the MS (0)
//                                             .... 0... = SPLIT on CCCH: Split pg cycle on CCCH is not supported by the mobile station
//                                             .... .000 = Non-DRX timer: no non-DRX mode after transfer state (0)
//                                         UE radio capability information update needed
//                                             1010 .... = Element ID: 0xa-
//                                             .... 000. = Spare bit(s): 0x00
//                                             .... ...1 = URC upd: UE radio capability information update needed
//                                         EPS bearer context status
//                                             Element ID: 0x57
//                                             Length: 2
//                                             0... .... = EBI(7): BEARER CONTEXT-INACTIVE
//                                             .0.. .... = EBI(6): BEARER CONTEXT-INACTIVE
//                                             ..1. .... = EBI(5): BEARER CONTEXT-ACTIVE
//                                             ...0 .... = EBI(4): BEARER CONTEXT-INACTIVE
//                                             .... 0... = EBI(3): BEARER CONTEXT-INACTIVE
//                                             .... .0.. = EBI(2): BEARER CONTEXT-INACTIVE
//                                             .... ..0. = EBI(1): BEARER CONTEXT-INACTIVE
//                                             .... ...0 = EBI(0) spare: False
//                                             0... .... = EBI(15): BEARER CONTEXT-INACTIVE
//                                             .0.. .... = EBI(14): BEARER CONTEXT-INACTIVE
//                                             ..0. .... = EBI(13): BEARER CONTEXT-INACTIVE
//                                             ...0 .... = EBI(12): BEARER CONTEXT-INACTIVE
//                                             .... 0... = EBI(11): BEARER CONTEXT-INACTIVE
//                                             .... .0.. = EBI(10): BEARER CONTEXT-INACTIVE
//                                             .... ..0. = EBI(9): BEARER CONTEXT-INACTIVE
//                                             .... ...0 = EBI(8): BEARER CONTEXT-INACTIVE
//                                         MS Network Capability
//                                             Element ID: 0x31
//                                             Length: 4
//                                             0... .... = GEA/1: Encryption algorithm not available
//                                             .1.. .... = SM capabilities via dedicated channels: Mobile station supports mobile terminated point to point SMS via dedicated signalling channels
//                                             ..1. .... = SM capabilities via GPRS channels: Mobile station supports mobile terminated point to point SMS via GPRS packet data channels
//                                             ...0 .... = UCS2 support: The ME has a preference for the default alphabet (defined in 3GPP TS 23.038 [8b]) over UCS2
//                                             .... 01.. = SS Screening Indicator: capability of handling of ellipsis notation and phase 2 error handling (0x1)
//                                             .... ..0. = SoLSA Capability: The ME does not support SoLSA
//                                             .... ...1 = Revision level indicator: Used by a mobile station supporting R99 or later versions of the protocol
//                                             0... .... = PFC feature mode: Mobile station does not support BSS packet flow procedures
//                                             .110 000. = Extended GEA bits: 0x30
//                                                 .1.. .... = GEA/2: Encryption algorithm available
//                                                 ..1. .... = GEA/3: Encryption algorithm available
//                                                 ...0 .... = GEA/4: Encryption algorithm not available
//                                                 .... 0... = GEA/5: Encryption algorithm not available
//                                                 .... .0.. = GEA/6: Encryption algorithm not available
//                                                 .... ..0. = GEA/7: Encryption algorithm not available
//                                             .... ...0 = LCS VA capability: LCS value added location request notification capability not supported
//                                             0... .... = PS inter-RAT HO from GERAN to UTRAN Iu mode capability: PS inter-RAT HO to UTRAN Iu mode not supported
//                                             .0.. .... = PS inter-RAT HO from GERAN to E-UTRAN S1 mode capability: PS inter-RAT HO to E-UTRAN S1 mode not supported
//                                             ..1. .... = EMM Combined procedures capability: Mobile station supports EMM combined procedures
//                                             ...1 .... = ISR support: The mobile station supports ISR
//                                             .... 1... = SRVCC to GERAN/UTRAN capability: SRVCC from UTRAN HSPA or E-UTRAN to GERAN/UTRAN supported
//                                             .... .1.. = EPC capability: EPC supported
//                                             .... ..0. = NF capability: Mobile station does not support the notification procedure
//                                             .... ...0 = GERAN network sharing capability: Mobile station does not support GERAN network sharing
//                                             0... .... = User plane integrity protection support: Not supported
//                                             .0.. .... = GIA/4: Integrity algorithm not available
//                                             ..0. .... = GIA/5: Integrity algorithm not available
//                                             ...0 .... = GIA/6: Integrity algorithm not available
//                                             .... 0... = GIA/7: Integrity algorithm not available
//                                             .... .0.. = ePCO IE indicator: Used by a mobile station not supporting extended protocol configuration options IE
//                                             .... ..0. = Restriction on use of enhanced coverage capability: Mobile station does not support restriction on use of enhanced coverage
//                                             .... ...1 = Dual connectivity of E-UTRA with NR capability: Mobile station supports dual connectivity of E-UTRA with NR
//                                         Mobile station classmark 2
//                                             Element ID: 0x11
//                                             Length: 3
//                                             0... .... = Spare: 0
//                                             .10. .... = Revision Level: Used by mobile stations supporting R99 or later versions of the protocol (2)
//                                             ...1 .... = ES IND: Controlled Early Classmark Sending option is implemented in the MS
//                                             .... 0... = A5/1 algorithm supported: encryption algorithm A5/1 available
//                                             .... .111 = RF Power Capability: RF Power capability is irrelevant in this information element (7)
//                                             0... .... = Spare: 0
//                                             .1.. .... = PS capability (pseudo-synchronization capability): PS capability present
//                                             ..01 .... = SS Screening Indicator: Capability of handling of ellipsis notation and phase 2 error handling  (1)
//                                             .... 1... = SM capability (MT SMS pt to pt capability): Mobile station supports mobile terminated point to point SMS
//                                             .... .0.. = VBS notification reception: no VBS capability or no notifications wanted
//                                             .... ..0. = VGCS notification reception: no VGCS capability or no notifications wanted
//                                             .... ...0 = FC Frequency Capability: The MS does not support the E-GSM or R-GSM band
//                                             1... .... = CM3: The MS supports options that are indicated in classmark 3 IE
//                                             .0.. .... = Spare: 0
//                                             ..0. .... = LCS VA capability (LCS value added location request notification capability): LCS value added location request notification capability not supported
//                                             ...0 .... = UCS2 treatment: the ME has a preference for the default alphabet
//                                             .... 0... = SoLSA: The ME does not support SoLSA
//                                             .... .0.. = CMSP: CM Service Prompt: Network initiated MO CM connection request not supported
//                                             .... ..1. = A5/3 algorithm supported: encryption algorithm A5/3 available
//                                             .... ...0 = A5/2 algorithm supported: encryption algorithm A5/2 not available
//                                         Mobile station classmark 3
//                                             Element ID: 0x20
//                                             Length: 11
//                                             0... .... = Spare bit(s): 0
//                                             .110 .... = Multiband supported field: 6
//                                                 .1.. .... = GSM 1800 Supported: True
//                                                 ..1. .... = E-GSM or R-GSM Supported: True
//                                                 ...0 .... = P-GSM Supported: False
//                                             .... 0000 = A5 bits: 0x00
//                                                 .... 0... = A5/7 algorithm supported: encryption algorithm A5/7 not available
//                                                 .... .0.. = A5/6 algorithm supported: encryption algorithm A5/6 not available
//                                                 .... ..0. = A5/5 algorithm supported: encryption algorithm A5/5 not available
//                                                 .... ...0 = A5/4 algorithm supported: encryption algorithm A5/4 not available
//                                             0001 .... = Associated Radio Capability 2: 1
//                                             .... 0100 = Associated Radio Capability 1: 4
//                                             0... .... = R Support: False
//                                             .0.. .... = HSCSD Multi Slot Capability: False
//                                             ..0. .... = UCS2 treatment: the ME has a preference for the default alphabet
//                                             ...0 .... = Extended Measurement Capability: False
//                                             .... 0... = MS measurement capability: False
//                                             .... .0.. = MS Positioning Method Capability present: False
//                                             .... ..0. = ECSD Multi Slot Capability present: False
//                                             .... ...0 = 8-PSK Struct present: False
//                                             0... .... = GSM 400 Band Information present: False
//                                             .1.. .... = GSM 850 Associated Radio Capability present: True
//                                             ..01 00.. = GSM 850 Associated Radio Capability: 0x04
//                                             .... ..1. = GSM 1900 Associated Radio Capability present: True
//                                             .... ...0  001. .... = GSM 1900 Associated Radio Capability: 0x01
//                                             ...1 .... = UMTS FDD Radio Access Technology Capability: UMTS FDD supported
//                                             .... 0... = UMTS 3.84 Mcps TDD Radio Access Technology Capability: UMTS 3.84 Mcps TDD not supported
//                                             .... .0.. = CDMA 2000 Radio Access Technology Capability: CDMA 2000 not supported
//                                             .... ..0. = DTM E/GPRS Multi Slot Information present: False
//                                             .... ...0 = Single Band Support: False
//                                             0... .... = GSM 750 Associated Radio Capability present: False
//                                             .0.. .... = UMTS 1.28 Mcps TDD Radio Access Technology Capability: UMTS 1.28 Mcps TDD not supported
//                                             ..1. .... = GERAN Feature Package 1: GERAN feature package 1 supported
//                                             ...0 .... = Extended DTM E/GPRS Multi Slot Information present: False
//                                             .... 0... = High Multislot Capability present: False
//                                             .... .0.. = GERAN Iu Mode Support: False
//                                             .... ..0. = GERAN Feature Package 2: GERAN feature package 2 not supported
//                                             .... ...0  0... .... = GMSK Multislot Power Profile: GMSK_MULTISLOT_POWER_PROFILE 0 (0)
//                                             .00. .... = 8-PSK Multislot Power Profile: 8-PSK_MULTISLOT_POWER_PROFILE 0 (0)
//                                             ...0 .... = T-GSM 400 Band Information present: False
//                                             .... 0... = T-GSM 900 Associated Radio Capability present: False
//                                             .... .01. = Downlink Advanced Receiver Performance: Downlink Advanced Receiver Performance - phase I supported (1)
//                                             .... ...0 = DTM Enhancements Capability: The mobile station does not support enhanced DTM CS establishment and release procedures
//                                             0... .... = DTM E/GPRS High Multi Slot Information present: False
//                                             .1.. .... = Repeated ACCH Capability: The mobile station supports Repeated SACCH and Repeated Downlink FACCH
//                                             ..0. .... = GSM 710 Associated Radio Capability present: False
//                                             ...0 .... = T-GSM 810 Associated Radio Capability present: False
//                                             .... 0... = Ciphering Mode Setting Capability: The mobile station does not support the Ciphering Mode Setting IE in the DTM ASSIGNMENT COMMAND message
//                                             .... .0.. = Additional Positioning Capabilities: The mobile station does not support additional positioning capabilities which can be retrieved using RRLP
//                                             .... ..1. = E-UTRA FDD support: E-UTRA FDD supported
//                                             .... ...1 = E-UTRA TDD support: E-UTRA TDD supported
//                                             1... .... = E-UTRA Measurement and Reporting support: E-UTRAN Neighbour Cell measurements and measurement reporting while having an RR connection supported
//                                             .1.. .... = Priority-based reselection support: Priority-based cell reselection supported
//                                             ..0. .... = UTRA CSG Cells Reporting: Reporting of UTRAN CSG cells not supported
//                                             ...0 0... = VAMOS Level: VAMOS not supported (0)
//                                             .... .00. = TIGHTER Capability: TIGHTER not supported (0)
//                                             .... ...0 = Selective Ciphering of Downlink SACCH: Not supported
//                                             00.. .... = CS to PS SRVCC from GERAN to UTRA: CS to PS SRVCC from GERAN to UMTS FDD and 1.28 Mcps TDD not supported (0)
//                                             ..00 .... = CS to PS SRVCC from GERAN to E-UTRA: CS to PS SRVCC from GERAN to E-UTRA FDD and TDD not supported (0)
//                                             .... 0... = GERAN Network Sharing support: False
//                                             .... .0.. = E-UTRA Wideband RSRQ measurements support: False
//                                             .... ..0. = ER Band support: False
//                                             .... ...0 = UTRA Multiple Frequency Band Indicators support: False
//                                             1... .... = E-UTRA Multiple Frequency Band Indicators support: True
//                                             .0.. .... = Extended TSC Set Capability support: False
//                                             ..0. .... = Extended EARFCN value range: Not supported
//                                             ...0 0000 = Spare bit(s): 0
//                                         Supported Codec List - Supported Codecs
//                                             Element ID: 0x40
//                                             Length: 8
//                                             System Identification (SysID): UMTS (0x04)
//                                             Bitmap Length: 2
//                                             Codec Bitmap for SysID 1
//                                                 0... .... = TDMA EFR: False
//                                                 .1.. .... = UMTS AMR 2: True
//                                                 ..1. .... = UMTS AMR: True
//                                                 ...0 .... = HR AMR: False
//                                                 .... 0... = FR AMR: False
//                                                 .... .0.. = GSM EFR: False
//                                                 .... ..0. = GSM HR: False
//                                                 .... ...0 = GSM FR: False
//                                                 0... .... = Spare bit(s): 0
//                                                 .0.. .... = UMTS EVS: False
//                                                 ..0. .... = OHR AMR-WB: False
//                                                 ...0 .... = OFR AMR-WB: False
//                                                 .... 0... = OHR AMR: False
//                                                 .... .1.. = UMTS AMR-WB: True
//                                                 .... ..0. = FR AMR-WB: False
//                                                 .... ...0 = PDC EFR: False
//                                             System Identification (SysID): GSM (0x00)
//                                             Bitmap Length: 2
//                                             Codec Bitmap for SysID 2
//                                                 0... .... = TDMA EFR: False
//                                                 .0.. .... = UMTS AMR 2: False
//                                                 ..0. .... = UMTS AMR: False
//                                                 ...1 .... = HR AMR: True
//                                                 .... 1... = FR AMR: True
//                                                 .... .1.. = GSM EFR: True
//                                                 .... ..1. = GSM HR: True
//                                                 .... ...1 = GSM FR: True
//                                                 0... .... = Spare bit(s): 0
//                                                 .0.. .... = UMTS EVS: False
//                                                 ..0. .... = OHR AMR-WB: False
//                                                 ...0 .... = OFR AMR-WB: False
//                                                 .... 0... = OHR AMR: False
//                                                 .... .0.. = UMTS AMR-WB: False
//                                                 .... ..0. = FR AMR-WB: False
//                                                 .... ...0 = PDC EFR: False
//                                         Voice Domain Preference and UE's Usage Setting
//                                             Element ID: 0x5d
//                                             Length: 1
//                                             0000 0... = Spare bit(s): 0
//                                             .... .0.. = UE's usage setting: Voice centric
//                                             .... ..11 = Voice domain preference for E-UTRAN: IMS PS voice preferred, CS Voice as secondary (3)
//                                         GUTI type - Old GUTI type
//                                             1110 .... = Element ID: 0xe-
//                                             .... 000. = Spare bit(s): 0x00
//                                             .... ...0 = GUTI type: Native GUTI
//                                         UE additional security capability
//                                             Element ID: 0x6f
//                                             Length: 4
//                                             1... .... = 5G-EA0: Supported
//                                             .1.. .... = 128-5G-EA1: Supported
//                                             ..1. .... = 128-5G-EA2: Supported
//                                             ...1 .... = 128-5G-EA3: Supported
//                                             .... 0... = 5G-EA4: Not supported
//                                             .... .0.. = 5G-EA5: Not supported
//                                             .... ..0. = 5G-EA6: Not supported
//                                             .... ...0 = 5G-EA7: Not supported
//                                             0... .... = 5G-EA8: Not supported
//                                             .0.. .... = 5G-EA9: Not supported
//                                             ..0. .... = 5G-EA10: Not supported
//                                             ...0 .... = 5G-EA11: Not supported
//                                             .... 0... = 5G-EA12: Not supported
//                                             .... .0.. = 5G-EA13: Not supported
//                                             .... ..0. = 5G-EA14: Not supported
//                                             .... ...0 = 5G-EA15: Not supported
//                                             1... .... = 5G-IA0: Supported
//                                             .1.. .... = 128-5G-IA1: Supported
//                                             ..1. .... = 128-5G-IA2: Supported
//                                             ...1 .... = 128-5G-IA3: Supported
//                                             .... 0... = 5G-IA4: Not supported
//                                             .... .0.. = 5G-IA5: Not supported
//                                             .... ..0. = 5G-IA6: Not supported
//                                             .... ...0 = 5G-IA7: Not supported
//                                             0... .... = 5G-IA8: Not supported
//                                             .0.. .... = 5G-IA9: Not supported
//                                             ..0. .... = 5G-IA10: Not supported
//                                             ...0 .... = 5G-IA11: Not supported
//                                             .... 0... = 5G-IA12: Not supported
//                                             .... .0.. = 5G-IA13: Not supported
//                                             .... ..0. = 5G-IA14: Not supported
//                                             .... ...0 = 5G-IA15: Not supported
//                                         UE status
//                                             Element ID: 0x6d
//                                             Length: 1
//                                             0... .... = Spare: 0
//                                             .0.. .... = Spare: 0
//                                             ..0. .... = Spare: 0
//                                             ...0 .... = Spare: 0
//                                             .... 0... = Spare: 0
//                                             .... .0.. = Spare: 0
//                                             .... ..1. = N1 mode reg: UE is in 5GMM-REGISTERED state
//                                             .... ...0 = S1 mode reg: UE is not in EMM-REGISTERED state
//                         Item 2: id-TAI
//                             ProtocolIE-Field
//                                 id: id-TAI (67)
//                                 criticality: reject (0)
//                                 value
//                                     TAI
//                                         pLMNidentity: 64f011
//                                         Mobile Country Code (MCC): China (460)
//                                         Mobile Network Code (MNC): Unknown (11)
//                                         tAC: 81 (0x0051)
//                         Item 3: id-EUTRAN-CGI
//                             ProtocolIE-Field
//                                 id: id-EUTRAN-CGI (100)
//                                 criticality: ignore (1)
//                                 value
//                                     EUTRAN-CGI
//                                         pLMNidentity: 64f010
//                                         Mobile Country Code (MCC): China (460)
//                                         Mobile Network Code (MNC): China Unicom (01)
//                                         0000 0000 0000 0000 0001 0000 0001 .... = cell-ID: 0x0000101
//                         Item 4: id-RRC-Establishment-Cause
//                             ProtocolIE-Field
//                                 id: id-RRC-Establishment-Cause (134)
//                                 criticality: ignore (1)
//                                 value
//                                     RRC-Establishment-Cause: mo-Signalling (3)
//                         Item 5: id-GUMMEI-ID
//                             ProtocolIE-Field
//                                 id: id-GUMMEI-ID (75)
//                                 criticality: reject (0)
//                                 value
//                                     GUMMEI
//                                         pLMN-Identity: 64f011
//                                         Mobile Country Code (MCC): China (460)
//                                         Mobile Network Code (MNC): Unknown (11)
//                                         mME-Group-ID: 256 (0x0100)
//                                         mME-Code: 65 (0x41)

func TestS1apInitialUEMessageGummeiDecodeEncode(t *testing.T) {
	input := []byte{
		0x0, 0xc, 0x40, 0x80, 0x9c, 0x0, 0x0, 0x6, 0x0, 0x8, 0x0, 0x2,
		0x0, 0x1, 0x0, 0x1a, 0x0, 0x69, 0x68, 0x17, 0x87, 0x41, 0xaf, 0x19,
		0x3, 0x7, 0x48, 0x58, 0xb, 0xf6, 0x64, 0xf0, 0x11, 0x1, 0x0, 0x41,
		0x0, 0x2, 0x4a, 0x31, 0x50, 0xb, 0xf6, 0x64, 0xf0, 0x11, 0x0, 0x1,
		0x1, 0x9a, 0xf6, 0x9c, 0xb1, 0x58, 0x7, 0xf0, 0xf0, 0xc0, 0xc0, 0x1,
		0x80, 0x30, 0x52, 0x64, 0xf0, 0x11, 0x0, 0x51, 0x5c, 0x20, 0x0, 0xa1,
		0x57, 0x2, 0x20, 0x0, 0x31, 0x4, 0x65, 0x60, 0x3c, 0x1, 0x11, 0x3,
		0x57, 0x58, 0x82, 0x20, 0xb, 0x60, 0x14, 0x0, 0x52, 0x30, 0x20, 0x2,
		0x43, 0xc0, 0x0, 0x80, 0x40, 0x8, 0x4, 0x2, 0x60, 0x4, 0x0, 0x2,
		0x1f, 0x0, 0x5d, 0x1, 0x3, 0xe0, 0x6f, 0x4, 0xf0, 0x0, 0xf0, 0x0,
		0x6d, 0x1, 0x2, 0x0, 0x43, 0x0, 0x6, 0x0, 0x64, 0xf0, 0x11, 0x0,
		0x51, 0x0, 0x64, 0x40, 0x8, 0x0, 0x64, 0xf0, 0x10, 0x0, 0x0, 0x10,
		0x10, 0x0, 0x86, 0x40, 0x1, 0x30, 0x0, 0x4b, 0x0, 0x7, 0x0, 0x64,
		0xf0, 0x11, 0x1, 0x0, 0x41,
	}

	// decode
	buf1 := goruntime.NewBitBufferFromBytes(input, goruntime.APER)
	var decoded s1ap.S1AP_PDU
	require.NoError(t, decoded.Decode(buf1))
	require.Equal(t, s1ap.ProcedureCode(s1ap.ProcedureCode_id_initialUEMessage), decoded.InitiatingMessage.ProcedureCode)
	require.Equal(t, s1ap.CriticalityIgnore, decoded.InitiatingMessage.Criticality)
	require.Equal(t, s1ap.InitiatingMessageValuePresentInitialUEMessage, decoded.InitiatingMessage.Value.Present)
	require.NotNil(t, decoded.InitiatingMessage.Value.InitialUEMessage)
	require.NotEmpty(t, decoded.InitiatingMessage.Value.InitialUEMessage.ProtocolIEs)

	expectedJson := `{
  "Present": 1,
  "InitiatingMessage": {
    "ProcedureCode": 12,
    "Criticality": 1,
    "Value": {
      "Present": 13,
      "InitialUEMessage": {
        "ProtocolIEs": [
          {
            "Id": 8,
            "Value": {
              "ENB_UE_S1AP_ID": 1
            }
          },
          {
            "Id": 26,
            "Value": {
              "Present": 1,
              "NAS_PDU": "F4dBrxkDB0hYC/Zk8BEBAEEAAkoxUAv2ZPARAAEBmvacsVgH8PDAwAGAMFJk8BEAUVwgAKFXAiAAMQRlYDwBEQNXWIIgC2AUAFIwIAJDwACAQAgEAmAEAAIfAF0BA+BvBPAA8ABtAQI="
            }
          },
          {
            "Id": 67,
            "Value": {
              "Present": 2,
              "TAI": {
                "PLMNidentity": "ZPAR",
                "TAC": "AFE="
              }
            }
          },
          {
            "Id": 100,
            "Criticality": 1,
            "Value": {
              "Present": 3,
              "EUTRAN_CGI": {
                "PLMNidentity": "ZPAQ",
                "Cell_ID": {
                  "Data": "AAAQEA==",
                  "BitLen": 28
                }
              }
            }
          },
          {
            "Id": 134,
            "Criticality": 1,
            "Value": {
              "Present": 4,
              "RRC_Establishment_Cause": 3
            }
          },
          {
            "Id": 75,
            "Value": {
              "Present": 7,
              "GUMMEI": {
                "PLMN_Identity": "ZPAR",
                "MME_Group_ID": "AQA=",
                "MME_Code": "QQ=="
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
