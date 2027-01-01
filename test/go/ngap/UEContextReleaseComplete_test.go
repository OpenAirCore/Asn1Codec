package ngap

import (
	ngap "codeup.aliyun.com/radionxt/Asn1Codec/gen/go/ngap"
	"codeup.aliyun.com/radionxt/Asn1Codec/runtime/goruntime"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
)

// NG Application Protocol (UEContextReleaseComplete)
//     NGAP-PDU: successfulOutcome (1)
//         successfulOutcome
//             procedureCode: id-UEContextRelease (41)
//             criticality: reject (0)
//             value
//                 UEContextReleaseComplete
//                     protocolIEs: 4 items
//                         Item 0: id-AMF-UE-NGAP-ID
//                             ProtocolIE-Field
//                                 id: id-AMF-UE-NGAP-ID (10)
//                                 criticality: ignore (1)
//                                 value
//                                     AMF-UE-NGAP-ID: 29075
//                         Item 1: id-RAN-UE-NGAP-ID
//                             ProtocolIE-Field
//                                 id: id-RAN-UE-NGAP-ID (85)
//                                 criticality: ignore (1)
//                                 value
//                                     RAN-UE-NGAP-ID: 452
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
//                                                 0000 0000 0000 0001 1010 0000 0000 0000 0001 .... = nRCellIdentity: 0x0001a0001
//                                             tAI
//                                                 pLMNIdentity: 64f002
//                                                     Mobile Country Code (MCC): China (460)
//                                                     Mobile Network Code (MNC): Unknown (20)
//                                                 tAC: 82 (0x000052)
//                         Item 3: id-PDUSessionResourceListCxtRelCpl
//                             ProtocolIE-Field
//                                 id: id-PDUSessionResourceListCxtRelCpl (60)
//                                 criticality: reject (0)
//                                 value
//                                     PDUSessionResourceListCxtRelCpl: 1 item
//                                         Item 0
//                                             PDUSessionResourceItemCxtRelCpl
//                                                 pDUSessionID: 1

func TestNgapUEContextReleaseCompleteDecodeEncode(t *testing.T) {
	input := []byte{0x20, 0x29, 0x0, 0x2b, 0x0, 0x0, 0x4, 0x0, 0xa, 0x40, 0x3, 0x20, 0x71, 0x93, 0x0, 0x55, 0x40, 0x3, 0x40, 0x1, 0xc4, 0x0, 0x79, 0x40, 0xf, 0x40, 0x64,
		0xf0, 0x2, 0x0, 0x1, 0xa0, 0x0, 0x10, 0x64, 0xf0, 0x2, 0x0, 0x0, 0x52, 0x0, 0x3c, 0x0, 0x3, 0x0, 0x0, 0x1}
	// decode
	buf1 := goruntime.NewBitBufferFromBytes(input, goruntime.APER)
	var decoded ngap.NGAP_PDU
	require.NoError(t, decoded.Decode(buf1))
	require.Equal(t, ngap.ProcedureCode(ngap.ProcedureCode_id_UEContextRelease), decoded.SuccessfulOutcome.ProcedureCode)
	require.Equal(t, ngap.CriticalityReject, decoded.SuccessfulOutcome.Criticality)
	require.Equal(t, ngap.SuccessfulOutcomeValuePresentUEContextReleaseComplete, decoded.SuccessfulOutcome.Value.Present)
	require.NotNil(t, decoded.SuccessfulOutcome.Value.UEContextReleaseComplete)
	require.NotEmpty(t, decoded.SuccessfulOutcome.Value.UEContextReleaseComplete.ProtocolIEs)

	expectedJson := `{
  "Present": 2,
  "SuccessfulOutcome": {
    "ProcedureCode": 41,
    "Value": {
      "Present": 24,
      "UEContextReleaseComplete": {
        "ProtocolIEs": [
          {
            "Id": 10,
            "Criticality": 1,
            "Value": {
              "AMF_UE_NGAP_ID": 29075
            }
          },
          {
            "Id": 85,
            "Criticality": 1,
            "Value": {
              "Present": 1,
              "RAN_UE_NGAP_ID": 452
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
                      "Data": "AAGgABA=",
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
          },
          {
            "Id": 60,
            "Value": {
              "Present": 4,
              "PDUSessionResourceListCxtRelCpl": [
                {
                  "PDUSessionID": 1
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
