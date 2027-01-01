package ngap

import (
	ngap "codeup.aliyun.com/radionxt/Asn1Codec/gen/go/ngap"
	"codeup.aliyun.com/radionxt/Asn1Codec/runtime/goruntime"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
)

// NG Application Protocol (DownlinkNASTransport)
//     NGAP-PDU: initiatingMessage (0)
//         initiatingMessage
//             procedureCode: id-DownlinkNASTransport (4)
//             criticality: ignore (1)
//             value
//                 DownlinkNASTransport
//                     protocolIEs: 3 items
//                         Item 0: id-AMF-UE-NGAP-ID
//                             ProtocolIE-Field
//                                 id: id-AMF-UE-NGAP-ID (10)
//                                 criticality: reject (0)
//                                 value
//                                     AMF-UE-NGAP-ID: 37002
//                         Item 1: id-RAN-UE-NGAP-ID
//                             ProtocolIE-Field
//                                 id: id-RAN-UE-NGAP-ID (85)
//                                 criticality: reject (0)
//                                 value
//                                     RAN-UE-NGAP-ID: 4
//                         Item 2: id-NAS-PDU
//                             ProtocolIE-Field
//                                 id: id-NAS-PDU (38)
//                                 criticality: reject (0)
//                                 value
//                                     NAS-PDU: 7e005b01
//                                         Non-Access-Stratum 5GS (NAS)PDU
//                                             Plain NAS 5GS Message
//                                                 Extended protocol discriminator: 5G mobility management messages (126)
//                                                 0000 .... = Spare Half Octet: 0
//                                                 .... 0000 = Security header type: Plain NAS message, not security protected (0)
//                                                 Message type: Identity request (0x5b)
//                                                 0000 .... = Spare Half Octet: 0
//                                                 5GS identity type
//                                                     .... .001 = Type of identity: SUCI (1)

func TestNgapDownlinkNASTransportDecodeEncode(t *testing.T) {
	input := []byte{0x0, 0x4, 0x40, 0x19, 0x0, 0x0, 0x3, 0x0, 0xa, 0x0, 0x3, 0x20, 0x90, 0x8a, 0x0, 0x55, 0x0, 0x2, 0x0, 0x4, 0x0, 0x26, 0x0, 0x5, 0x4, 0x7e, 0x0, 0x5b, 0x1}

	// decode
	buf1 := goruntime.NewBitBufferFromBytes(input, goruntime.APER)
	var decoded ngap.NGAP_PDU
	require.NoError(t, decoded.Decode(buf1))
	require.Equal(t, ngap.ProcedureCode(ngap.ProcedureCode_id_DownlinkNASTransport), decoded.InitiatingMessage.ProcedureCode)
	require.Equal(t, ngap.CriticalityIgnore, decoded.InitiatingMessage.Criticality)
	require.Equal(t, ngap.InitiatingMessageValuePresentDownlinkNASTransport, decoded.InitiatingMessage.Value.Present)
	require.NotNil(t, decoded.InitiatingMessage.Value.DownlinkNASTransport)
	require.NotEmpty(t, decoded.InitiatingMessage.Value.DownlinkNASTransport.ProtocolIEs)

	expectedJson := `{
  "Present": 1,
  "InitiatingMessage": {
    "ProcedureCode": 4,
    "Criticality": 1,
    "Value": {
      "Present": 13,
      "DownlinkNASTransport": {
        "ProtocolIEs": [
          {
            "Id": 10,
            "Value": {
              "AMF_UE_NGAP_ID": 37002
            }
          },
          {
            "Id": 85,
            "Value": {
              "Present": 1,
              "RAN_UE_NGAP_ID": 4
            }
          },
          {
            "Id": 38,
            "Value": {
              "Present": 4,
              "NAS_PDU": "fgBbAQ=="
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
