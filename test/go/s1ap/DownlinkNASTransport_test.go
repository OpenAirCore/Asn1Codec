package ngap

import (
	"encoding/json"
	"testing"

	s1ap "codeup.aliyun.com/radionxt/Asn1Codec/gen/go/s1ap"
	"codeup.aliyun.com/radionxt/Asn1Codec/runtime/goruntime"

	"github.com/stretchr/testify/require"
)

// Captured from s1ap.pcap frame 40 (28 octets, APER).
//     SACK (Ack=27, Arwnd=106496) , DownlinkNASTransport, Tracking area update reject (Implicitly detached)
//
// S1 Application Protocol
//     S1AP-PDU: initiatingMessage (0)
//         initiatingMessage
//             procedureCode: id-downlinkNASTransport (11)
//             criticality: ignore (1)
//             value
//                 DownlinkNASTransport
//                     protocolIEs: 3 items
//                         Item 0: id-MME-UE-S1AP-ID
//                             ProtocolIE-Field
//                                 id: id-MME-UE-S1AP-ID (0)
//                                 criticality: reject (0)
//                                 value
//                                     MME-UE-S1AP-ID: 11280
//                         Item 1: id-eNB-UE-S1AP-ID
//                             ProtocolIE-Field
//                                 id: id-eNB-UE-S1AP-ID (8)
//                                 criticality: reject (0)
//                                 value
//                                     ENB-UE-S1AP-ID: 1
//                         Item 2: id-NAS-PDU
//                             ProtocolIE-Field
//                                 id: id-NAS-PDU (26)
//                                 criticality: reject (0)
//                                 value
//                                     NAS-PDU: 074b0a
//                                     Non-Access-Stratum (NAS)PDU
//                                         0000 .... = Security header type: Plain NAS message, not security protected (0)
//                                         .... 0111 = Protocol discriminator: EPS mobility management messages (0x7)
//                                         NAS EPS Mobility Management Message Type: Tracking area update reject (0x4b)
//                                         EMM cause
//                                             Cause: Implicitly detached (10)

func TestS1apDownlinkNASTransportDecodeEncode(t *testing.T) {
	input := []byte{
		0x0, 0xb, 0x40, 0x18, 0x0, 0x0, 0x3, 0x0, 0x0, 0x0, 0x3, 0x40,
		0x2c, 0x10, 0x0, 0x8, 0x0, 0x2, 0x0, 0x1, 0x0, 0x1a, 0x0, 0x4,
		0x3, 0x7, 0x4b, 0xa}

	// decode
	buf1 := goruntime.NewBitBufferFromBytes(input, goruntime.APER)
	var decoded s1ap.S1AP_PDU
	require.NoError(t, decoded.Decode(buf1))
	require.Equal(t, s1ap.ProcedureCode(s1ap.ProcedureCode_id_downlinkNASTransport), decoded.InitiatingMessage.ProcedureCode)
	require.Equal(t, s1ap.CriticalityIgnore, decoded.InitiatingMessage.Criticality)
	require.Equal(t, s1ap.InitiatingMessageValuePresentDownlinkNASTransport, decoded.InitiatingMessage.Value.Present)
	require.NotNil(t, decoded.InitiatingMessage.Value.DownlinkNASTransport)
	require.NotEmpty(t, decoded.InitiatingMessage.Value.DownlinkNASTransport.ProtocolIEs)

	expectedJson := `{
  "Present": 1,
  "InitiatingMessage": {
    "ProcedureCode": 11,
    "Criticality": 1,
    "Value": {
      "Present": 12,
      "DownlinkNASTransport": {
        "ProtocolIEs": [
          {
            "Value": {
              "MME_UE_S1AP_ID": 11280
            }
          },
          {
            "Id": 8,
            "Value": {
              "Present": 1,
              "ENB_UE_S1AP_ID": 1
            }
          },
          {
            "Id": 26,
            "Value": {
              "Present": 2,
              "NAS_PDU": "B0sK"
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
