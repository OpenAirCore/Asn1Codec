package ngap

import (
	ngap "codeup.aliyun.com/radionxt/Asn1Codec/gen/go/ngap"
	"codeup.aliyun.com/radionxt/Asn1Codec/runtime/goruntime"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
)

// NG Application Protocol (UplinkNASTransport)
//     NGAP-PDU: initiatingMessage (0)
//         initiatingMessage
//             procedureCode: id-UplinkNASTransport (46)
//             criticality: ignore (1)
//             value
//                 UplinkNASTransport
//                     protocolIEs: 4 items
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
//                                     NAS-PDU: 7e0183f26c02067e005c000d0164f000f0ff00004111730890
//                                         Non-Access-Stratum 5GS (NAS)PDU
//                                             Security protected NAS 5GS message
//                                                 Extended protocol discriminator: 5G mobility management messages (126)
//                                                 0000 .... = Spare Half Octet: 0
//                                                 .... 0001 = Security header type: Integrity protected (1)
//                                                 Message authentication code: 0x83f26c02
//                                                 Sequence number: 6
//                                             Plain NAS 5GS Message
//                                                 Extended protocol discriminator: 5G mobility management messages (126)
//                                                 0000 .... = Spare Half Octet: 0
//                                                 .... 0000 = Security header type: Plain NAS message, not security protected (0)
//                                                 Message type: Identity response (0x5c)
//                                                 5GS mobile identity
//                                                     Length: 13
//                                                     0... .... = Spare: 0
//                                                     .000 .... = SUPI format: IMSI (0)
//                                                     .... 0... = Spare: 0
//                                                     .... .001 = Type of identity: SUCI (1)
//                                                     Mobile Country Code (MCC): China (460)
//                                                     Mobile Network Code (MNC): China Mobile (00)
//                                                     Routing indicator: 0
//                                                     .... 0000 = Protection scheme Id: NULL scheme (0)
//                                                     Home network public key identifier: 0
//                                                     MSIN: 1411378009
//                         Item 3: id-UserLocationInformation
//                             ProtocolIE-Field
//                                 id: id-UserLocationInformation (121)
//                                 criticality: ignore (1)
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

func TestNgapUplinkNASTransportDecodeEncode(t *testing.T) {
	input := []byte{0x0, 0x2e, 0x40, 0x41, 0x0, 0x0, 0x4, 0x0, 0xa, 0x0, 0x3, 0x20, 0x90, 0x8a, 0x0, 0x55, 0x0, 0x2, 0x0, 0x4, 0x0, 0x26, 0x0, 0x1a, 0x19, 0x7e, 0x1, 0x83, 0xf2,
		0x6c, 0x2, 0x6, 0x7e, 0x0, 0x5c, 0x0, 0xd, 0x1, 0x64, 0xf0, 0x0, 0xf0, 0xff, 0x0, 0x0, 0x41, 0x11, 0x73, 0x8, 0x90, 0x0, 0x79, 0x40, 0xf, 0x40, 0x64, 0xf0, 0x0, 0x0, 0x5,
		0x34, 0x14, 0xd0, 0x64, 0xf0, 0x0, 0x0, 0x0, 0x51}

	// decode
	buf1 := goruntime.NewBitBufferFromBytes(input, goruntime.APER)
	var decoded ngap.NGAP_PDU
	require.NoError(t, decoded.Decode(buf1))
	require.Equal(t, ngap.ProcedureCode(ngap.ProcedureCode_id_UplinkNASTransport), decoded.InitiatingMessage.ProcedureCode)
	require.Equal(t, ngap.CriticalityIgnore, decoded.InitiatingMessage.Criticality)
	require.Equal(t, ngap.InitiatingMessageValuePresentUplinkNASTransport, decoded.InitiatingMessage.Value.Present)
	require.NotNil(t, decoded.InitiatingMessage.Value.UplinkNASTransport)
	require.NotEmpty(t, decoded.InitiatingMessage.Value.UplinkNASTransport.ProtocolIEs)

	expectedJson := `{
  "Present": 1,
  "InitiatingMessage": {
    "ProcedureCode": 46,
    "Criticality": 1,
    "Value": {
      "Present": 68,
      "UplinkNASTransport": {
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
              "Present": 2,
              "NAS_PDU": "fgGD8mwCBn4AXAANAWTwAPD/AABBEXMIkA=="
            }
          },
          {
            "Id": 121,
            "Criticality": 1,
            "Value": {
              "Present": 3,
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
