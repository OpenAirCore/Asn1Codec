package ngap

import (
	"encoding/json"
	"testing"

	ngap "codeup.aliyun.com/radionxt/Asn1Codec/gen/go/ngap"
	"codeup.aliyun.com/radionxt/Asn1Codec/runtime/goruntime"

	"github.com/stretchr/testify/require"
)

// NG Application Protocol (InitialUEMessage)
//     NGAP-PDU: initiatingMessage (0)
//         initiatingMessage
//             procedureCode: id-InitialUEMessage (15)
//             criticality: ignore (1)
//             value
//                 InitialUEMessage
//                     protocolIEs: 4 items
//                         Item 0: id-RAN-UE-NGAP-ID
//                             ProtocolIE-Field
//                                 id: id-RAN-UE-NGAP-ID (85)
//                                 criticality: reject (0)
//                                 value
//                                     RAN-UE-NGAP-ID: 3
//                         Item 1: id-NAS-PDU
//                             ProtocolIE-Field
//                                 id: id-NAS-PDU (38)
//                                 criticality: reject (0)
//                                 value
//                                     NAS-PDU […]: 7e01ba307265047e004112000bf264f0000362d4d65d62c22e02f0f02b010177000bf264f0000902af789cbd4f7000151798f01cea050748900bf664f0000362d4d65d62c271005f7e004112000bf264f0000362d4d65d62c21001032e02f0f02f0201015264f0001411c31707f0f0c0
//                                         Non-Access-Stratum 5GS (NAS)PDU
//                                             Security protected NAS 5GS message
//                                                 Extended protocol discriminator: 5G mobility management messages (126)
//                                                 0000 .... = Spare Half Octet: 0
//                                                 .... 0001 = Security header type: Integrity protected (1)
//                                                 Message authentication code: 0xba307265
//                                                 Sequence number: 4
//                                             Plain NAS 5GS Message
//                                                 Extended protocol discriminator: 5G mobility management messages (126)
//                                                 0000 .... = Spare Half Octet: 0
//                                                 .... 0000 = Security header type: Plain NAS message, not security protected (0)
//                                                 Message type: Registration request (0x41)
//                                                 5GS registration type
//                                                     .... 0... = Follow-On Request bit (FOR): No follow-on request pending
//                                                     .... .010 = 5GS registration type: mobility registration updating (2)
//                                                 NAS key set identifier
//                                                     0... .... = Type of security context flag (TSC): Native security context (for KSIAMF)
//                                                     .001 .... = NAS key set identifier: 1
//                                                 5GS mobile identity
//                                                     Length: 11
//                                                     1... .... = Spare: 1
//                                                     .1.. .... = Spare: 1
//                                                     ..1. .... = Spare: 1
//                                                     ...1 .... = Spare: 1
//                                                     .... 0... = Spare: 0
//                                                     .... .010 = Type of identity: 5G-GUTI (2)
//                                                     Mobile Country Code (MCC): China (460)
//                                                     Mobile Network Code (MNC): China Mobile (00)
//                                                     AMF Region ID: 3
//                                                     0110 0010 11.. .... = AMF Set ID: 395
//                                                     ..01 0100 = AMF Pointer: 20
//                                                     5G-TMSI: 3596444354 (0xd65d62c2)
//                                                 UE security capability
//                                                     Element ID: 0x2e
//                                                     Length: 2
//                                                     1... .... = 5G-EA0: Supported
//                                                     .1.. .... = 128-5G-EA1: Supported
//                                                     ..1. .... = 128-5G-EA2: Supported
//                                                     ...1 .... = 128-5G-EA3: Supported
//                                                     .... 0... = 5G-EA4: Not supported
//                                                     .... .0.. = 5G-EA5: Not supported
//                                                     .... ..0. = 5G-EA6: Not supported
//                                                     .... ...0 = 5G-EA7: Not supported
//                                                     1... .... = 5G-IA0: Supported
//                                                     .1.. .... = 128-5G-IA1: Supported
//                                                     ..1. .... = 128-5G-IA2: Supported
//                                                     ...1 .... = 128-5G-IA3: Supported
//                                                     .... 0... = 5G-IA4: Not supported
//                                                     .... .0.. = 5G-IA5: Not supported
//                                                     .... ..0. = 5G-IA6: Not supported
//                                                     .... ...0 = 5G-IA7: Not supported
//                                                 UE status
//                                                     Element ID: 0x2b
//                                                     Length: 1
//                                                     0... .... = Spare: 0
//                                                     .0.. .... = Spare: 0
//                                                     ..0. .... = Spare: 0
//                                                     ...0 .... = Spare: 0
//                                                     .... 0... = Spare: 0
//                                                     .... .0.. = Spare: 0
//                                                     .... ..0. = N1 mode reg: UE is not in 5GMM-REGISTERED state
//                                                     .... ...1 = S1 mode reg: UE is in EMM-REGISTERED state
//                                                 5GS mobile identity -  Additional GUTI
//                                                     Element ID: 0x77
//                                                     Length: 11
//                                                     1... .... = Spare: 1
//                                                     .1.. .... = Spare: 1
//                                                     ..1. .... = Spare: 1
//                                                     ...1 .... = Spare: 1
//                                                     .... 0... = Spare: 0
//                                                     .... .010 = Type of identity: 5G-GUTI (2)
//                                                     Mobile Country Code (MCC): China (460)
//                                                     Mobile Network Code (MNC): China Mobile (00)
//                                                     AMF Region ID: 9
//                                                     0000 0010 10.. .... = AMF Set ID: 10
//                                                     ..10 1111 = AMF Pointer: 47
//                                                     5G-TMSI: 2023537999 (0x789cbd4f)
//                                                 EPS NAS message container
//                                                     Element ID: 0x70
//                                                     Length: 21
//                                                     Non-Access-Stratum (NAS)PDU
//                                                         0001 .... = Security header type: Integrity protected (1)
//                                                         .... 0111 = Protocol discriminator: EPS mobility management messages (0x7)
//                                                         Message authentication code: 0x98f01cea
//                                                         Sequence number: 5
//                                                         0000 .... = Security header type: Plain NAS message, not security protected (0)
//                                                         .... 0111 = Protocol discriminator: EPS mobility management messages (0x7)
//                                                         NAS EPS Mobility Management Message Type: Tracking area update request (0x48)
//                                                         1... .... = Type of security context flag (TSC): Mapped security context (for KSIsgsn or KSIamf)
//                                                         .001 .... = NAS key set identifier:  (1) ASME
//                                                         .... 0... = Active flag: No bearer establishment requested
//                                                         .... .000 = EPS update type value: TA updating (0)
//                                                         EPS mobile identity - Old GUTI
//                                                             Length: 11
//                                                             .... 0... = Odd/even indication: Even number of identity digits
//                                                             .... .110 = Type of identity: GUTI (6)
//                                                             Mobile Country Code (MCC): China (460)
//                                                             Mobile Network Code (MNC): China Mobile (00)
//                                                             MME Group ID: 866
//                                                             MME Code: 212
//                                                             M-TMSI: 3596444354 (0xd65d62c2)
//                                                 NAS message container
//                                                     Element ID: 0x71
//                                                     Length: 95
//                                                     Non-Access-Stratum 5GS (NAS)PDU
//                                                         Plain NAS 5GS Message
//                                                             Extended protocol discriminator: 5G mobility management messages (126)
//                                                             0000 .... = Spare Half Octet: 0
//                                                             .... 0000 = Security header type: Plain NAS message, not security protected (0)
//                                                             Message type: Registration request (0x41)
//                                                             5GS registration type
//                                                                 .... 0... = Follow-On Request bit (FOR): No follow-on request pending
//                                                                 .... .010 = 5GS registration type: mobility registration updating (2)
//                                                             NAS key set identifier
//                                                                 0... .... = Type of security context flag (TSC): Native security context (for KSIAMF)
//                                                                 .001 .... = NAS key set identifier: 1
//                                                             5GS mobile identity
//                                                                 Length: 11
//                                                                 1... .... = Spare: 1
//                                                                 .1.. .... = Spare: 1
//                                                                 ..1. .... = Spare: 1
//                                                                 ...1 .... = Spare: 1
//                                                                 .... 0... = Spare: 0
//                                                                 .... .010 = Type of identity: 5G-GUTI (2)
//                                                                 Mobile Country Code (MCC): China (460)
//                                                                 Mobile Network Code (MNC): China Mobile (00)
//                                                                 AMF Region ID: 3
//                                                                 0110 0010 11.. .... = AMF Set ID: 395
//                                                                 ..01 0100 = AMF Pointer: 20
//                                                                 5G-TMSI: 3596444354 (0xd65d62c2)
//                                                             5GMM capability
//                                                                 Element ID: 0x10
//                                                                 Length: 1
//                                                                 0... .... = Service gap control (SGC): Not supported
//                                                                 .0.. .... = IP header compression for control plane CIoT 5GS optimization (5G-IPHC-CP CIoT): Not supported
//                                                                 ..0. .... = N3 data transfer (N3 data): Not supported
//                                                                 ...0 .... = Control plane CIoT 5GS optimization (5G-CP CIoT): Not supported
//                                                                 .... 0... = Restriction on use of enhanced coverage support (RestrictEC): Not supported
//                                                                 .... .0.. = LTE Positioning Protocol (LPP) capability: Not supported
//                                                                 .... ..1. = ATTACH REQUEST message containing PDN CONNECTIVITY REQUEST message for handover support (HO attach): Supported
//                                                                 .... ...1 = EPC NAS supported (S1 mode): Supported
//                                                             UE security capability
//                                                                 Element ID: 0x2e
//                                                                 Length: 2
//                                                                 1... .... = 5G-EA0: Supported
//                                                                 .1.. .... = 128-5G-EA1: Supported
//                                                                 ..1. .... = 128-5G-EA2: Supported
//                                                                 ...1 .... = 128-5G-EA3: Supported
//                                                                 .... 0... = 5G-EA4: Not supported
//                                                                 .... .0.. = 5G-EA5: Not supported
//                                                                 .... ..0. = 5G-EA6: Not supported
//                                                                 .... ...0 = 5G-EA7: Not supported
//                                                                 1... .... = 5G-IA0: Supported
//                                                                 .1.. .... = 128-5G-IA1: Supported
//                                                                 ..1. .... = 128-5G-IA2: Supported
//                                                                 ...1 .... = 128-5G-IA3: Supported
//                                                                 .... 0... = 5G-IA4: Not supported
//                                                                 .... .0.. = 5G-IA5: Not supported
//                                                                 .... ..0. = 5G-IA6: Not supported
//                                                                 .... ...0 = 5G-IA7: Not supported
//                                                             NSSAI - Requested NSSAI
//                                                                 Element ID: 0x2f
//                                                                 Length: 2
//                                                                 S-NSSAI 1
//                                                                     Length: 1
//                                                                     Slice/service type (SST): eMBB (1)
//                                                             5GS tracking area identity - Last visited registered TAI
//                                                                 Element ID: 0x52
//                                                                 Mobile Country Code (MCC): China (460)
//                                                                 Mobile Network Code (MNC): China Mobile (00)
//                                                                 TAC: 1315267
//                                                             UE network capability
//                                                                 Element ID: 0x17
//                                                                 Length: 7
//                                                                 1... .... = EEA0: Supported
//                                                                 .1.. .... = 128-EEA1: Supported
//                                                                 ..1. .... = 128-EEA2: Supported
//                                                                 ...1 .... = 128-EEA3: Supported
//                                                                 .... 0... = EEA4: Not supported
//                                                                 .... .0.. = EEA5: Not supported
//                                                                 .... ..0. = EEA6: Not supported
//                                                                 .... ...0 = EEA7: Not supported
//                                                                 1... .... = EIA0: Supported
//                                                                 .1.. .... = 128-EIA1: Supported
//                                                                 ..1. .... = 128-EIA2: Supported
//                                                                 ...1 .... = 128-EIA3: Supported
//                                                                 .... 0... = EIA4: Not supported
//                                                                 .... .0.. = EIA5: Not supported
//                                                                 .... ..0. = EIA6: Not supported
//                                                                 .... ...0 = EPS-UPIP: Not supported
//                                                                 1... .... = UEA0: Supported
//                                                                 .1.. .... = UEA1: Supported
//                                                                 ..0. .... = UEA2: Not supported
//                                                                 ...0 .... = UEA3: Not supported
//                                                                 .... 0... = UEA4: Not supported
//                                                                 .... .0.. = UEA5: Not supported
//                                                                 .... ..0. = UEA6: Not supported
//                                                                 .... ...0 = UEA7: Not supported
//                                                                 1... .... = UCS2 support (UCS2): The UE has no preference between the use of the default alphabet and the use of UCS2
//                                                                 .1.. .... = UMTS integrity algorithm UIA1: Supported
//                                                                 ..0. .... = UMTS integrity algorithm UIA2: Not supported
//                                                                 ...0 .... = UMTS integrity algorithm UIA3: Not supported
//                                                                 .... 0... = UMTS integrity algorithm UIA4: Not supported
//                                                                 .... .0.. = UMTS integrity algorithm UIA5: Not supported
//                                                                 .... ..0. = UMTS integrity algorithm UIA6: Not supported
//                                                                 .... ...0 = UMTS integrity algorithm UIA7: Not supported
//                                                                 0... .... = ProSe direct discovery: Not supported
//                                                                 .0.. .... = ProSe: Not supported
//                                                                 ..0. .... = H.245 After SRVCC Handover: Not supported
//                                                                 ...0 .... = Access class control for CSFB: Not supported
//                                                                 .... 0... = LTE Positioning Protocol: Not supported
//                                                                 .... .0.. = Location services (LCS) notification mechanisms: Not supported
//                                                                 .... ..0. = SRVCC from E-UTRAN to cdma2000 1xCS: Not supported
//                                                                 .... ...1 = Notification procedure: Supported
//                                                                 1... .... = Extended protocol configuration options: Supported
//                                                                 .0.. .... = Header compression for control plane CIoT EPS optimization: Not supported
//                                                                 ..0. .... = EMM-REGISTERED w/o PDN connectivity: Not supported
//                                                                 ...0 .... = S1-U data transfer: Not supported
//                                                                 .... 0... = User plane CIoT EPS optimization: Not supported
//                                                                 .... .0.. = Control plane CIoT EPS optimization: Not supported
//                                                                 .... ..0. = ProSe UE-to-network relay: Not supported
//                                                                 .... ...0 = ProSe direct communication: Not supported
//                                                                 0... .... = Signalling for a maximum number of 15 EPS bearer contexts: Not supported
//                                                                 .0.. .... = Service gap control: Not supported
//                                                                 ..1. .... = N1 mode for 3GPP access: Supported
//                                                                 ...1 .... = Dual connectivity with NR: Supported
//                                                                 .... 0... = Control plane data backoff: Not supported
//                                                                 .... .0.. = Restriction on use of enhanced coverage: Not supported
//                                                                 .... ..0. = V2X communication over PC5: Not supported
//                                                                 .... ...0 = Multiple DRB: Not supported
//                                                             PDU session status
//                                                                 Element ID: 0x50
//                                                                 Length: 2
//                                                                 0... .... = PSI(7): PDU SESSION INACTIVE
//                                                                 .1.. .... = PSI(6): Not PDU SESSION INACTIVE
//                                                                 ..0. .... = PSI(5): PDU SESSION INACTIVE
//                                                                 ...0 .... = PSI(4): PDU SESSION INACTIVE
//                                                                 .... 0... = PSI(3): PDU SESSION INACTIVE
//                                                                 .... .0.. = PSI(2): PDU SESSION INACTIVE
//                                                                 .... ..0. = PSI(1): PDU SESSION INACTIVE
//                                                                 .... ...0 = Spare: False
//                                                                 0... .... = PSI(15): PDU SESSION INACTIVE
//                                                                 .0.. .... = PSI(14): PDU SESSION INACTIVE
//                                                                 ..0. .... = PSI(13): PDU SESSION INACTIVE
//                                                                 ...0 .... = PSI(12): PDU SESSION INACTIVE
//                                                                 .... 0... = PSI(11): PDU SESSION INACTIVE
//                                                                 .... .0.. = PSI(10): PDU SESSION INACTIVE
//                                                                 .... ..0. = PSI(9): PDU SESSION INACTIVE
//                                                                 .... ...0 = PSI(8): PDU SESSION INACTIVE
//                                                             UE status
//                                                                 Element ID: 0x2b
//                                                                 Length: 1
//                                                                 0... .... = Spare: 0
//                                                                 .0.. .... = Spare: 0
//                                                                 ..0. .... = Spare: 0
//                                                                 ...0 .... = Spare: 0
//                                                                 .... 0... = Spare: 0
//                                                                 .... .0.. = Spare: 0
//                                                                 .... ..0. = N1 mode reg: UE is not in 5GMM-REGISTERED state
//                                                                 .... ...1 = S1 mode reg: UE is in EMM-REGISTERED state
//                                                             5GS mobile identity -  Additional GUTI
//                                                                 Element ID: 0x77
//                                                                 Length: 11
//                                                                 1... .... = Spare: 1
//                                                                 .1.. .... = Spare: 1
//                                                                 ..1. .... = Spare: 1
//                                                                 ...1 .... = Spare: 1
//                                                                 .... 0... = Spare: 0
//                                                                 .... .010 = Type of identity: 5G-GUTI (2)
//                                                                 Mobile Country Code (MCC): China (460)
//                                                                 Mobile Network Code (MNC): China Mobile (00)
//                                                                 AMF Region ID: 9
//                                                                 0000 0010 10.. .... = AMF Set ID: 10
//                                                                 ..10 1111 = AMF Pointer: 47
//                                                                 5G-TMSI: 2023537999 (0x789cbd4f)
//                                                             UE's usage setting
//                                                                 Element ID: 0x18
//                                                                 Length: 1
//                                                                 .... 0... = Spare: 0
//                                                                 .... .0.. = Spare: 0
//                                                                 .... ..0. = Spare: 0
//                                                                 .... ...0 = UE's usage setting: Voice centric
//                                                             EPS NAS message container
//                                                                 Element ID: 0x70
//                                                                 Length: 21
//                                                                 Non-Access-Stratum (NAS)PDU
//                                                                     0001 .... = Security header type: Integrity protected (1)
//                                                                     .... 0111 = Protocol discriminator: EPS mobility management messages (0x7)
//                                                                     Message authentication code: 0x98f01cea
//                                                                     Sequence number: 5
//                                                                     0000 .... = Security header type: Plain NAS message, not security protected (0)
//                                                                     .... 0111 = Protocol discriminator: EPS mobility management messages (0x7)
//                                                                     NAS EPS Mobility Management Message Type: Tracking area update request (0x48)
//                                                                     1... .... = Type of security context flag (TSC): Mapped security context (for KSIsgsn or KSIamf)
//                                                                     .001 .... = NAS key set identifier:  (1) ASME
//                                                                     .... 0... = Active flag: No bearer establishment requested
//                                                                     .... .000 = EPS update type value: TA updating (0)
//                                                                     EPS mobile identity - Old GUTI
//                                                                         Length: 11
//                                                                         .... 0... = Odd/even indication: Even number of identity digits
//                                                                         .... .110 = Type of identity: GUTI (6)
//                                                                         Mobile Country Code (MCC): China (460)
//                                                                         Mobile Network Code (MNC): China Mobile (00)
//                                                                         MME Group ID: 866
//                                                                         MME Code: 212
//                                                                         M-TMSI: 3596444354 (0xd65d62c2)
//                                                             5GS update type
//                                                                 Element ID: 0x53
//                                                                 Length: 1
//                                                                 0... .... = Spare: 0
//                                                                 .0.. .... = Spare: 0
//                                                                 ..00 .... = EPS Preferred CIoT network behaviour (EPS-PNB-CIoT): no additional information (0)
//                                                                 .... 00.. = 5GS Preferred CIoT network behaviour (5GS PNB-CIoT): no additional information (0)
//                                                                 .... ..1. = NG-RAN Radio Capability Update (NG-RAN-RCU): Needed
//                                                                 .... ...0 = SMS over NAS transport requested (SMS requested): Not supported
//                         Item 2: id-UserLocationInformation
//                             ProtocolIE-Field
//                                 id: id-UserLocationInformation (121)
//                                 criticality: reject (0)
//                                 value
//                                     UserLocationInformation: userLocationInformationNR (1)
//                                         userLocationInformationNR
//                                             nR-CGI
//                                                 pLMNIdentity: 64f000
//                                                     Mobile Country Code (MCC): China (460)
//                                                     Mobile Network Code (MNC): China Mobile (00)
//                                                 0000 0000 0000 0101 0011 0100 0001 0100 1101 .... = nRCellIdentity: 0x00053414d
//                                             tAI
//                                                 pLMNIdentity: 64f000
//                                                     Mobile Country Code (MCC): China (460)
//                                                     Mobile Network Code (MNC): China Mobile (00)
//                                                 tAC: 81 (0x000051)
//                         Item 3: id-RRCEstablishmentCause
//                             ProtocolIE-Field
//                                 id: id-RRCEstablishmentCause (90)
//                                 criticality: ignore (1)
//                                 value
//                                     RRCEstablishmentCause: mo-Signalling (3)

func TestNgapInitialUEMessageDecodeEncode(t *testing.T) {
	input := []byte{0x0, 0xf, 0x40, 0x80, 0xcf, 0x0, 0x0, 0x4, 0x0, 0x55, 0x0, 0x2, 0x0, 0x3, 0x0, 0x26, 0x0, 0x80, 0xa9, 0x80, 0xa7, 0x7e, 0x1, 0xba, 0x30, 0x72,
		0x65, 0x4, 0x7e, 0x0, 0x41, 0x12, 0x0, 0xb, 0xf2, 0x64, 0xf0, 0x0, 0x3, 0x62, 0xd4, 0xd6, 0x5d, 0x62, 0xc2, 0x2e, 0x2, 0xf0, 0xf0, 0x2b, 0x1, 0x1, 0x77, 0x0,
		0xb, 0xf2, 0x64, 0xf0, 0x0, 0x9, 0x2, 0xaf, 0x78, 0x9c, 0xbd, 0x4f, 0x70, 0x0, 0x15, 0x17, 0x98, 0xf0, 0x1c, 0xea, 0x5, 0x7, 0x48, 0x90, 0xb, 0xf6, 0x64,
		0xf0, 0x0, 0x3, 0x62, 0xd4, 0xd6, 0x5d, 0x62, 0xc2, 0x71, 0x0, 0x5f, 0x7e, 0x0, 0x41, 0x12, 0x0, 0xb, 0xf2, 0x64, 0xf0, 0x0, 0x3, 0x62, 0xd4, 0xd6, 0x5d,
		0x62, 0xc2, 0x10, 0x1, 0x3, 0x2e, 0x2, 0xf0, 0xf0, 0x2f, 0x2, 0x1, 0x1, 0x52, 0x64, 0xf0, 0x0, 0x14, 0x11, 0xc3, 0x17, 0x7, 0xf0, 0xf0, 0xc0, 0xc0, 0x1, 0x80,
		0x30, 0x50, 0x2, 0x40, 0x0, 0x2b, 0x1, 0x1, 0x77, 0x0, 0xb, 0xf2, 0x64, 0xf0, 0x0, 0x9, 0x2, 0xaf, 0x78, 0x9c, 0xbd, 0x4f, 0x18, 0x1, 0x0, 0x70, 0x0, 0x15,
		0x17, 0x98, 0xf0, 0x1c, 0xea, 0x5, 0x7, 0x48, 0x90, 0xb, 0xf6, 0x64, 0xf0, 0x0, 0x3, 0x62, 0xd4, 0xd6, 0x5d, 0x62, 0xc2, 0x53, 0x1, 0x2, 0x0, 0x79, 0x0, 0xf,
		0x40, 0x64, 0xf0, 0x0, 0x0, 0x5, 0x34, 0x14, 0xd0, 0x64, 0xf0, 0x0, 0x0, 0x0, 0x51, 0x0, 0x5a, 0x40, 0x1, 0x18}

	// decode
	buf1 := goruntime.NewBitBufferFromBytes(input, goruntime.APER)
	var decoded ngap.NGAP_PDU
	require.NoError(t, decoded.Decode(buf1))
	require.Equal(t, ngap.ProcedureCode(ngap.ProcedureCode_id_InitialUEMessage), decoded.InitiatingMessage.ProcedureCode)
	require.Equal(t, ngap.CriticalityIgnore, decoded.InitiatingMessage.Criticality)
	require.Equal(t, ngap.InitiatingMessageValuePresentInitialUEMessage, decoded.InitiatingMessage.Value.Present)
	require.NotNil(t, decoded.InitiatingMessage.Value.InitialUEMessage)
	require.NotEmpty(t, decoded.InitiatingMessage.Value.InitialUEMessage.ProtocolIEs)

	expectedJson := `{
  "Present": 1,
  "InitiatingMessage": {
    "ProcedureCode": 15,
    "Criticality": 1,
    "Value": {
      "Present": 26,
      "InitialUEMessage": {
        "ProtocolIEs": [
          {
            "Id": 85,
            "Value": {
              "RAN_UE_NGAP_ID": 3
            }
          },
          {
            "Id": 38,
            "Value": {
              "Present": 1,
              "NAS_PDU": "fgG6MHJlBH4AQRIAC/Jk8AADYtTWXWLCLgLw8CsBAXcAC/Jk8AAJAq94nL1PcAAVF5jwHOoFB0iQC/Zk8AADYtTWXWLCcQBffgBBEgAL8mTwAANi1NZdYsIQAQMuAvDwLwIBAVJk8AAUEcMXB/DwwMABgDBQAkAAKwEBdwAL8mTwAAkCr3icvU8YAQBwABUXmPAc6gUHSJAL9mTwAANi1NZdYsJTAQI="
            }
          },
          {
            "Id": 121,
            "Value": {
              "Present": 2,
              "UserLocationInformation": {
                "Present": 2,
                "UserLocationInformationNR": {
                  "NR_CGI": {
                    "PLMNIdentity": "ZPAA",
                    "NRCellIdentity": {
                      "Data": "AAU0FNA=",
                      "BitLen": 36
                    }
                  },
                  "TAI": {
                    "PLMNIdentity": "ZPAA",
                    "TAC": "AABR"
                  }
                }
              }
            }
          },
          {
            "Id": 90,
            "Criticality": 1,
            "Value": {
              "Present": 3,
              "RRCEstablishmentCause": 3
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

// NG Application Protocol (InitialUEMessage)
//     NGAP-PDU: initiatingMessage (0)
//         initiatingMessage
//             procedureCode: id-InitialUEMessage (15)
//             criticality: ignore (1)
//             value
//                 InitialUEMessage
//                     protocolIEs: 6 items
//                         Item 0: id-RAN-UE-NGAP-ID
//                             ProtocolIE-Field
//                                 id: id-RAN-UE-NGAP-ID (85)
//                                 criticality: reject (0)
//                                 value
//                                     RAN-UE-NGAP-ID: 5
//                         Item 1: id-NAS-PDU
//                             ProtocolIE-Field
//                                 id: id-NAS-PDU (38)
//                                 criticality: reject (0)
//                                 value
//                                     NAS-PDU: 7e01f98cacbf067e004c140007f40041000104377100157e004c140007f40041000104374002400050026000
//                                         Non-Access-Stratum 5GS (NAS)PDU
//                                             Security protected NAS 5GS message
//                                                 Extended protocol discriminator: 5G mobility management messages (126)
//                                                 0000 .... = Spare Half Octet: 0
//                                                 .... 0001 = Security header type: Integrity protected (1)
//                                                 Message authentication code: 0xf98cacbf
//                                                 Sequence number: 6
//                                             Plain NAS 5GS Message
//                                                 Extended protocol discriminator: 5G mobility management messages (126)
//                                                 0000 .... = Spare Half Octet: 0
//                                                 .... 0000 = Security header type: Plain NAS message, not security protected (0)
//                                                 Message type: Service request (0x4c)
//                                                 NAS key set identifier
//                                                     .... 0... = Type of security context flag (TSC): Native security context (for KSIAMF)
//                                                     .... .100 = NAS key set identifier: 4
//                                                 Service type
//                                                     .001 .... = Service type: Data (1)
//                                                 5GS mobile identity
//                                                     Length: 7
//                                                     .... 0... = Odd/even indication: Even number of identity digits
//                                                     .... .100 = Type of identity: 5G-S-TMSI (4)
//                                                     0000 0000 01.. .... = AMF Set ID: 1
//                                                     ..00 0001 = AMF Pointer: 1
//                                                     5G-TMSI: 66615 (0x00010437)
//                                                 NAS message container
//                                                     Element ID: 0x71
//                                                     Length: 21
//                                                     Non-Access-Stratum 5GS (NAS)PDU
//                                                         Plain NAS 5GS Message
//                                                             Extended protocol discriminator: 5G mobility management messages (126)
//                                                             0000 .... = Spare Half Octet: 0
//                                                             .... 0000 = Security header type: Plain NAS message, not security protected (0)
//                                                             Message type: Service request (0x4c)
//                                                             NAS key set identifier
//                                                                 .... 0... = Type of security context flag (TSC): Native security context (for KSIAMF)
//                                                                 .... .100 = NAS key set identifier: 4
//                                                             Service type
//                                                                 .001 .... = Service type: Data (1)
//                                                             5GS mobile identity
//                                                                 Length: 7
//                                                                 .... 0... = Odd/even indication: Even number of identity digits
//                                                                 .... .100 = Type of identity: 5G-S-TMSI (4)
//                                                                 0000 0000 01.. .... = AMF Set ID: 1
//                                                                 ..00 0001 = AMF Pointer: 1
//                                                                 5G-TMSI: 66615 (0x00010437)
//                                                             Uplink data status
//                                                                 Element ID: 0x40
//                                                                 Length: 2
//                                                                 0... .... = PSI(7): no uplink data are pending
//                                                                 .1.. .... = PSI(6): uplink data are pending
//                                                                 ..0. .... = PSI(5): no uplink data are pending
//                                                                 ...0 .... = PSI(4): no uplink data are pending
//                                                                 .... 0... = PSI(3): no uplink data are pending
//                                                                 .... .0.. = PSI(2): no uplink data are pending
//                                                                 .... ..0. = PSI(1): no uplink data are pending
//                                                                 .... ...0 = Spare: False
//                                                                 0... .... = PSI(15): no uplink data are pending
//                                                                 .0.. .... = PSI(14): no uplink data are pending
//                                                                 ..0. .... = PSI(13): no uplink data are pending
//                                                                 ...0 .... = PSI(12): no uplink data are pending
//                                                                 .... 0... = PSI(11): no uplink data are pending
//                                                                 .... .0.. = PSI(10): no uplink data are pending
//                                                                 .... ..0. = PSI(9): no uplink data are pending
//                                                                 .... ...0 = PSI(8): no uplink data are pending
//                                                             PDU session status
//                                                                 Element ID: 0x50
//                                                                 Length: 2
//                                                                 0... .... = PSI(7): PDU SESSION INACTIVE
//                                                                 .1.. .... = PSI(6): Not PDU SESSION INACTIVE
//                                                                 ..1. .... = PSI(5): Not PDU SESSION INACTIVE
//                                                                 ...0 .... = PSI(4): PDU SESSION INACTIVE
//                                                                 .... 0... = PSI(3): PDU SESSION INACTIVE
//                                                                 .... .0.. = PSI(2): PDU SESSION INACTIVE
//                                                                 .... ..0. = PSI(1): PDU SESSION INACTIVE
//                                                                 .... ...0 = Spare: False
//                                                                 0... .... = PSI(15): PDU SESSION INACTIVE
//                                                                 .0.. .... = PSI(14): PDU SESSION INACTIVE
//                                                                 ..0. .... = PSI(13): PDU SESSION INACTIVE
//                                                                 ...0 .... = PSI(12): PDU SESSION INACTIVE
//                                                                 .... 0... = PSI(11): PDU SESSION INACTIVE
//                                                                 .... .0.. = PSI(10): PDU SESSION INACTIVE
//                                                                 .... ..0. = PSI(9): PDU SESSION INACTIVE
//                                                                 .... ...0 = PSI(8): PDU SESSION INACTIVE
//                         Item 2: id-UserLocationInformation
//                             ProtocolIE-Field
//                                 id: id-UserLocationInformation (121)
//                                 criticality: reject (0)
//                                 value
//                                     UserLocationInformation: userLocationInformationNR (1)
//                                         userLocationInformationNR
//                                             nR-CGI
//                                                 pLMNIdentity: 64f011
//                                                     Mobile Country Code (MCC): China (460)
//                                                     Mobile Network Code (MNC): Unknown (11)
//                                                 0000 0000 0000 0000 0000 0000 0000 1111 1111 .... = nRCellIdentity: 0x0000000ff
//                                             tAI
//                                                 pLMNIdentity: 64f011
//                                                     Mobile Country Code (MCC): China (460)
//                                                     Mobile Network Code (MNC): Unknown (11)
//                                                 tAC: 12594 (0x003132)
//                         Item 3: id-RRCEstablishmentCause
//                             ProtocolIE-Field
//                                 id: id-RRCEstablishmentCause (90)
//                                 criticality: ignore (1)
//                                 value
//                                     RRCEstablishmentCause: notAvailable (10)
//                         Item 4: id-FiveG-S-TMSI
//                             ProtocolIE-Field
//                                 id: id-FiveG-S-TMSI (26)
//                                 criticality: reject (0)
//                                 value
//                                     FiveG-S-TMSI
//                                         aMFSetID: 0040 [bit length 10, 6 LSB pad bits, 0000 0000  01.. .... decimal value 1]
//                                         aMFPointer: 00 [bit length 6, 2 LSB pad bits, 0000 00.. decimal value 0]
//                                         fiveG-TMSI: 66615 (0x00010437)
//                         Item 5: id-UEContextRequest
//                             ProtocolIE-Field
//                                 id: id-UEContextRequest (112)
//                                 criticality: ignore (1)
//                                 value
//                                     UEContextRequest: requested (0)

func TestNgapInitialUEMessageDecodeEncode2(t *testing.T) {
	input := []byte{0x0, 0xf, 0x40, 0x62, 0x0, 0x0, 0x6, 0x0, 0x55, 0x0, 0x2, 0x0, 0x5, 0x0, 0x26, 0x0, 0x2d, 0x2c, 0x7e, 0x1, 0xf9, 0x8c, 0xac, 0xbf,
		0x6, 0x7e, 0x0, 0x4c, 0x14, 0x0, 0x7, 0xf4, 0x0, 0x41, 0x0, 0x1, 0x4, 0x37, 0x71, 0x0, 0x15, 0x7e, 0x0, 0x4c, 0x14, 0x0, 0x7, 0xf4, 0x0, 0x41,
		0x0, 0x1, 0x4, 0x37, 0x40, 0x2, 0x40, 0x0, 0x50, 0x2, 0x60, 0x0, 0x0, 0x79, 0x0, 0xf, 0x40, 0x64, 0xf0, 0x11, 0x0, 0x0, 0x0, 0xf, 0xf0, 0x64,
		0xf0, 0x11, 0x0, 0x31, 0x32, 0x0, 0x5a, 0x40, 0x1, 0x80, 0x0, 0x1a, 0x0, 0x7, 0x0, 0x10, 0x0, 0x0, 0x1, 0x4, 0x37, 0x0, 0x70, 0x40, 0x1, 0x0}

	// decode
	buf1 := goruntime.NewBitBufferFromBytes(input, goruntime.APER)
	var decoded ngap.NGAP_PDU
	require.NoError(t, decoded.Decode(buf1))
	require.Equal(t, ngap.ProcedureCode(ngap.ProcedureCode_id_InitialUEMessage), decoded.InitiatingMessage.ProcedureCode)
	require.Equal(t, ngap.CriticalityIgnore, decoded.InitiatingMessage.Criticality)
	require.Equal(t, ngap.InitiatingMessageValuePresentInitialUEMessage, decoded.InitiatingMessage.Value.Present)
	require.NotNil(t, decoded.InitiatingMessage.Value.InitialUEMessage)
	require.NotEmpty(t, decoded.InitiatingMessage.Value.InitialUEMessage.ProtocolIEs)

	expectedJson := `{
  "Present": 1,
  "InitiatingMessage": {
    "ProcedureCode": 15,
    "Criticality": 1,
    "Value": {
      "Present": 26,
      "InitialUEMessage": {
        "ProtocolIEs": [
          {
            "Id": 85,
            "Value": {
              "RAN_UE_NGAP_ID": 5
            }
          },
          {
            "Id": 38,
            "Value": {
              "Present": 1,
              "NAS_PDU": "fgH5jKy/Bn4ATBQAB/QAQQABBDdxABV+AEwUAAf0AEEAAQQ3QAJAAFACYAA="
            }
          },
          {
            "Id": 121,
            "Value": {
              "Present": 2,
              "UserLocationInformation": {
                "Present": 2,
                "UserLocationInformationNR": {
                  "NR_CGI": {
                    "PLMNIdentity": "ZPAR",
                    "NRCellIdentity": {
                      "Data": "AAAAD/A=",
                      "BitLen": 36
                    }
                  },
                  "TAI": {
                    "PLMNIdentity": "ZPAR",
                    "TAC": "ADEy"
                  }
                }
              }
            }
          },
          {
            "Id": 90,
            "Criticality": 1,
            "Value": {
              "Present": 3,
              "RRCEstablishmentCause": 10
            }
          },
          {
            "Id": 26,
            "Value": {
              "Present": 4,
              "FiveG_S_TMSI": {
                "AMFSetID": {
                  "Data": "AEA=",
                  "BitLen": 10
                },
                "AMFPointer": {
                  "Data": "AA==",
                  "BitLen": 6
                },
                "FiveG_TMSI": "AAEENw=="
              }
            }
          },
          {
            "Id": 112,
            "Criticality": 1,
            "Value": {
              "Present": 6,
              "UEContextRequest": 0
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
