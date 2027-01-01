package ngap

import (
	ngap "codeup.aliyun.com/radionxt/Asn1Codec/gen/go/ngap"
	"codeup.aliyun.com/radionxt/Asn1Codec/runtime/goruntime"
	"encoding/json"
	"log/slog"
	"testing"

	"github.com/stretchr/testify/require"
)

// NG Application Protocol (UEContextReleaseCommand)
//     NGAP-PDU: initiatingMessage (0)
//         initiatingMessage
//             procedureCode: id-UEContextRelease (41)
//             criticality: reject (0)
//             value
//                 UEContextReleaseCommand
//                     protocolIEs: 2 items
//                         Item 0: id-UE-NGAP-IDs
//                             ProtocolIE-Field
//                                 id: id-UE-NGAP-IDs (114)
//                                 criticality: reject (0)
//                                 value
//                                     UE-NGAP-IDs: uE-NGAP-ID-pair (0)
//                                         uE-NGAP-ID-pair
//                                             aMF-UE-NGAP-ID: 37001
//                                             rAN-UE-NGAP-ID: 3
//                         Item 1: id-Cause
//                             ProtocolIE-Field
//                                 id: id-Cause (15)
//                                 criticality: ignore (1)
//                                 value
//                                     Cause: radioNetwork (0)
//                                         radioNetwork: unspecified (0)

func TestNgapUEContextReleaseCommandDecodeEncode(t *testing.T) {
	goruntime.SetLogLevel(slog.LevelDebug)
	// t.Skip("")
	input := []byte{0x0, 0x29, 0x0, 0x12, 0x0, 0x0, 0x2, 0x0, 0x72, 0x0, 0x5, 0x2, 0x90, 0x89, 0x0, 0x3, 0x0, 0xf, 0x40, 0x2, 0x0, 0x0}

	// decode
	buf1 := goruntime.NewBitBufferFromBytes(input, goruntime.APER)
	var decoded ngap.NGAP_PDU
	require.NoError(t, decoded.Decode(buf1))
	require.Equal(t, ngap.ProcedureCode(ngap.ProcedureCode_id_UEContextRelease), decoded.InitiatingMessage.ProcedureCode)
	require.Equal(t, ngap.CriticalityReject, decoded.InitiatingMessage.Criticality)
	require.Equal(t, ngap.InitiatingMessageValuePresentUEContextReleaseCommand, decoded.InitiatingMessage.Value.Present)
	require.NotNil(t, decoded.InitiatingMessage.Value.UEContextReleaseCommand)
	require.NotEmpty(t, decoded.InitiatingMessage.Value.UEContextReleaseCommand.ProtocolIEs)

	expectedJson := `{
  "Present": 1,
  "InitiatingMessage": {
    "ProcedureCode": 41,
    "Value": {
      "Present": 59,
      "UEContextReleaseCommand": {
        "ProtocolIEs": [
          {
            "Id": 114,
            "Value": {
              "UE_NGAP_IDs": {
                "Present": 1,
                "UE_NGAP_ID_pair": {
                  "AMF_UE_NGAP_ID": 37001,
                  "RAN_UE_NGAP_ID": 3
                }
              }
            }
          },
          {
            "Id": 15,
            "Criticality": 1,
            "Value": {
              "Present": 1,
              "Cause": {
                "Present": 1,
                "RadioNetwork": 0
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
