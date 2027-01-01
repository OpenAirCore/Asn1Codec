package ngap

import (
	ngap "codeup.aliyun.com/radionxt/Asn1Codec/gen/go/ngap"
	"codeup.aliyun.com/radionxt/Asn1Codec/runtime/goruntime"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
)

// NG Application Protocol (HandoverNotify)
//     NGAP-PDU: initiatingMessage (0)
//         initiatingMessage
//             procedureCode: id-HandoverNotification (11)
//             criticality: ignore (1)
//             value
//                 HandoverNotify
//                     protocolIEs: 3 items
//                         Item 0: id-AMF-UE-NGAP-ID
//                             ProtocolIE-Field
//                                 id: id-AMF-UE-NGAP-ID (10)
//                                 criticality: reject (0)
//                                 value
//                                     AMF-UE-NGAP-ID: 29072
//                         Item 1: id-RAN-UE-NGAP-ID
//                             ProtocolIE-Field
//                                 id: id-RAN-UE-NGAP-ID (85)
//                                 criticality: reject (0)
//                                 value
//                                     RAN-UE-NGAP-ID: 362
//                         Item 2: id-UserLocationInformation
//                             ProtocolIE-Field
//                                 id: id-UserLocationInformation (121)
//                                 criticality: ignore (1)
//                                 value
//                                     UserLocationInformation: userLocationInformationNR (1)
//                                         userLocationInformationNR
//                                             nR-CGI
//                                                 pLMNIdentity: 64f002
//                                                     Mobile Country Code (MCC): China (460)
//                                                     Mobile Network Code (MNC): Unknown (20)
//                                                 0000 0000 0000 0001 1011 0000 0000 0000 0001 .... = nRCellIdentity: 0x0001b0001
//                                             tAI
//                                                 pLMNIdentity: 64f002
//                                                     Mobile Country Code (MCC): China (460)
//                                                     Mobile Network Code (MNC): Unknown (20)
//                                                 tAC: 82 (0x000052)

func TestNgapHandoverNotifyDecodeEncode(t *testing.T) {
	input := []byte{0x0, 0xb, 0x40, 0x24, 0x0, 0x0, 0x3, 0x0, 0xa, 0x0, 0x3, 0x20, 0x71, 0x90, 0x0, 0x55, 0x0, 0x3, 0x40, 0x1, 0x6a, 0x0, 0x79, 0x40, 0xf, 0x40, 0x64,
		0xf0, 0x2, 0x0, 0x1, 0xb0, 0x0, 0x10, 0x64, 0xf0, 0x2, 0x0, 0x0, 0x52}
	// decode
	buf1 := goruntime.NewBitBufferFromBytes(input, goruntime.APER)
	var decoded ngap.NGAP_PDU
	require.NoError(t, decoded.Decode(buf1))
	require.Equal(t, ngap.ProcedureCode(ngap.ProcedureCode_id_HandoverNotification), decoded.InitiatingMessage.ProcedureCode)
	require.Equal(t, ngap.CriticalityIgnore, decoded.InitiatingMessage.Criticality)
	require.Equal(t, ngap.InitiatingMessageValuePresentHandoverNotify, decoded.InitiatingMessage.Value.Present)
	require.NotNil(t, decoded.InitiatingMessage.Value.HandoverNotify)
	require.NotEmpty(t, decoded.InitiatingMessage.Value.HandoverNotify.ProtocolIEs)

	expectedJson := `{
  "Present": 1,
  "InitiatingMessage": {
    "ProcedureCode": 11,
    "Criticality": 1,
    "Value": {
      "Present": 21,
      "HandoverNotify": {
        "ProtocolIEs": [
          {
            "Id": 10,
            "Value": {
              "AMF_UE_NGAP_ID": 29072
            }
          },
          {
            "Id": 85,
            "Value": {
              "Present": 1,
              "RAN_UE_NGAP_ID": 362
            }
          },
          {
            "Id": 121,
            "Criticality": 1,
            "Value": {
              "Present": 2,
              "UserLocationInformation": {
                "Present": 2,
                "UserLocationInformationNR": {
                  "NR_CGI": {
                    "PLMNIdentity": "ZPAC",
                    "NRCellIdentity": {
                      "Data": "AAGwABA=",
                      "BitLen": 36
                    }
                  },
                  "TAI": {
                    "PLMNIdentity": "ZPAC",
                    "TAC": "AABS"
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
