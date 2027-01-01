package ngap

import (
	"encoding/json"
	"testing"

	s1ap "codeup.aliyun.com/radionxt/Asn1Codec/gen/go/s1ap"
	"codeup.aliyun.com/radionxt/Asn1Codec/runtime/goruntime"

	"github.com/stretchr/testify/require"
)

// Captured from s1ap.pcap frame 43 (64 octets, APER).
//     SACK (Ack=12, Arwnd=81920) , UplinkNASTransport, Identity response
//
// S1 Application Protocol
//     S1AP-PDU: initiatingMessage (0)
//         initiatingMessage
//             procedureCode: id-uplinkNASTransport (13)
//             criticality: ignore (1)
//             value
//                 UplinkNASTransport
//                     protocolIEs: 5 items
//                         Item 0: id-MME-UE-S1AP-ID
//                             ProtocolIE-Field
//                                 id: id-MME-UE-S1AP-ID (0)
//                                 criticality: reject (0)
//                                 value
//                                     MME-UE-S1AP-ID: 11281
//                         Item 1: id-eNB-UE-S1AP-ID
//                             ProtocolIE-Field
//                                 id: id-eNB-UE-S1AP-ID (8)
//                                 criticality: reject (0)
//                                 value
//                                     ENB-UE-S1AP-ID: 5
//                         Item 2: id-NAS-PDU
//                             ProtocolIE-Field
//                                 id: id-NAS-PDU (26)
//                                 criticality: reject (0)
//                                 value
//                                     NAS-PDU: 17d6ff14e9050756084906113025944385
//                                     Non-Access-Stratum (NAS)PDU
//                                         0001 .... = Security header type: Integrity protected (1)
//                                         .... 0111 = Protocol discriminator: EPS mobility management messages (0x7)
//                                         Message authentication code: 0xd6ff14e9
//                                         Sequence number: 5
//                                         0000 .... = Security header type: Plain NAS message, not security protected (0)
//                                         .... 0111 = Protocol discriminator: EPS mobility management messages (0x7)
//                                         NAS EPS Mobility Management Message Type: Identity response (0x56)
//                                         Mobile identity - IMSI (460110352493458)
//                                             Length: 8
//                                             0100 .... = Identity Digit 1: 4
//                                             .... 1... = Odd/even indication: Odd number of identity digits
//                                             .... .001 = Mobile Identity Type: IMSI (1)
//                                             IMSI: 460110352493458
//                                             [Association IMSI: 460110352493458]
//                                                 Mobile Country Code (MCC): China (460)
//                                                 Mobile Network Code (MNC): Unknown (110)
//                         Item 3: id-EUTRAN-CGI
//                             ProtocolIE-Field
//                                 id: id-EUTRAN-CGI (100)
//                                 criticality: ignore (1)
//                                 value
//                                     EUTRAN-CGI
//                                         pLMNidentity: 64f011
//                                         Mobile Country Code (MCC): China (460)
//                                         Mobile Network Code (MNC): Unknown (11)
//                                         0000 0000 0000 0000 0001 0000 0001 .... = cell-ID: 0x0000101
//                         Item 4: id-TAI
//                             ProtocolIE-Field
//                                 id: id-TAI (67)
//                                 criticality: ignore (1)
//                                 value
//                                     TAI
//                                         pLMNidentity: 64f011
//                                         Mobile Country Code (MCC): China (460)
//                                         Mobile Network Code (MNC): Unknown (11)
//                                         tAC: 82 (0x0052)

func TestS1apUplinkNASTransportDecodeEncode(t *testing.T) {
	input := []byte{
		0x0, 0xd, 0x40, 0x3c, 0x0, 0x0, 0x5, 0x0, 0x0, 0x0, 0x3, 0x40,
		0x2c, 0x11, 0x0, 0x8, 0x0, 0x2, 0x0, 0x5, 0x0, 0x1a, 0x0, 0x12,
		0x11, 0x17, 0xd6, 0xff, 0x14, 0xe9, 0x5, 0x7, 0x56, 0x8, 0x49, 0x6,
		0x11, 0x30, 0x25, 0x94, 0x43, 0x85, 0x0, 0x64, 0x40, 0x8, 0x0, 0x64,
		0xf0, 0x11, 0x0, 0x0, 0x10, 0x10, 0x0, 0x43, 0x40, 0x6, 0x0, 0x64,
		0xf0, 0x11, 0x0, 0x52}

	// decode
	buf1 := goruntime.NewBitBufferFromBytes(input, goruntime.APER)
	var decoded s1ap.S1AP_PDU
	require.NoError(t, decoded.Decode(buf1))
	require.Equal(t, s1ap.ProcedureCode(s1ap.ProcedureCode_id_uplinkNASTransport), decoded.InitiatingMessage.ProcedureCode)
	require.Equal(t, s1ap.CriticalityIgnore, decoded.InitiatingMessage.Criticality)
	require.Equal(t, s1ap.InitiatingMessageValuePresentUplinkNASTransport, decoded.InitiatingMessage.Value.Present)
	require.NotNil(t, decoded.InitiatingMessage.Value.UplinkNASTransport)
	require.NotEmpty(t, decoded.InitiatingMessage.Value.UplinkNASTransport.ProtocolIEs)

	expectedJson := `{
  "Present": 1,
  "InitiatingMessage": {
    "ProcedureCode": 13,
    "Criticality": 1,
    "Value": {
      "Present": 14,
      "UplinkNASTransport": {
        "ProtocolIEs": [
          {
            "Value": {
              "MME_UE_S1AP_ID": 11281
            }
          },
          {
            "Id": 8,
            "Value": {
              "Present": 1,
              "ENB_UE_S1AP_ID": 5
            }
          },
          {
            "Id": 26,
            "Value": {
              "Present": 2,
              "NAS_PDU": "F9b/FOkFB1YISQYRMCWUQ4U="
            }
          },
          {
            "Id": 100,
            "Criticality": 1,
            "Value": {
              "Present": 3,
              "EUTRAN_CGI": {
                "PLMNidentity": "ZPAR",
                "Cell_ID": {
                  "Data": "AAAQEA==",
                  "BitLen": 28
                }
              }
            }
          },
          {
            "Id": 67,
            "Criticality": 1,
            "Value": {
              "Present": 4,
              "TAI": {
                "PLMNidentity": "ZPAR",
                "TAC": "AFI="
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
