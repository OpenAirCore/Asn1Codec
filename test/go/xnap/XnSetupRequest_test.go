package xnap

import (
	"encoding/json"
	"testing"

	xnap "codeup.aliyun.com/radionxt/Asn1Codec/gen/go/xnap"
	"codeup.aliyun.com/radionxt/Asn1Codec/runtime/goruntime"

	"github.com/stretchr/testify/require"
)

func TestXnapXnSetupRequestDecodeEncode(t *testing.T) {
	input := []byte{
		0x00, 0x11, 0x00, 0x29, 0x00, 0x00, 0x03, 0x00, 0x0e, 0x00, 0x08, 0x00, 0x02, 0xf8, 0x99, 0x10,
		0x00, 0x00, 0x01, 0x00, 0x4b, 0x00, 0x0d, 0x00, 0x00, 0x00, 0x00, 0x01, 0x00, 0x02, 0xf8, 0x99,
		0x00, 0x00, 0x00, 0x20, 0x00, 0x04, 0x00, 0x05, 0x00, 0x02, 0xf8, 0x99, 0x01,
	}

	buf := goruntime.NewBitBufferFromBytes(input, goruntime.APER)
	var decoded xnap.XnAP_PDU
	require.NoError(t, decoded.Decode(buf))
	require.Equal(t, xnap.ProcedureCode(xnap.ProcedureCode_id_xnSetup), decoded.InitiatingMessage.ProcedureCode)
	require.Equal(t, xnap.CriticalityReject, decoded.InitiatingMessage.Criticality)
	require.Equal(t, xnap.InitiatingMessageValuePresentXnSetupRequest, decoded.InitiatingMessage.Value.Present)
	require.NotNil(t, decoded.InitiatingMessage.Value.XnSetupRequest)
	require.Len(t, decoded.InitiatingMessage.Value.XnSetupRequest.ProtocolIEs, 3)
	require.NoError(t, decoded.InitiatingMessage.Value.XnSetupRequest.Validate())

	expectedJson := `{
  "Present": 1,
  "InitiatingMessage": {
    "ProcedureCode": 17,
    "Value": {
      "Present": 18,
      "XnSetupRequest": {
        "ProtocolIEs": [
          {
            "Id": 14,
            "Value": {
              "GlobalNG_RANNode_ID": {
                "Present": 1,
                "GNB": {
                  "Plmn_id": "AviZ",
                  "Gnb_id": {
                    "Present": 1,
                    "Gnb_ID": {
                      "Data": "AAAB",
                      "BitLen": 24
                    }
                  }
                }
              }
            }
          },
          {
            "Id": 75,
            "Value": {
              "Present": 1,
              "TAISupport_List": [
                {
                  "Tac": "AAAB",
                  "BroadcastPLMNs": [
                    {
                      "Plmn_id": "AviZ",
                      "TAISliceSupport_List": [
                        {
                          "Sst": "AQ=="
                        }
                      ]
                    }
                  ]
                }
              ]
            }
          },
          {
            "Id": 4,
            "Value": {
              "Present": 2,
              "AMF_Region_Information": [
                {
                  "Plmn_ID": "AviZ",
                  "Amf_region_id": {
                    "Data": "AQ==",
                    "BitLen": 8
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

	jsonStr, err := json.MarshalIndent(decoded, "", "  ")
	require.NoError(t, err)
	t.Logf("Decoded JSON: %s", string(jsonStr))
	require.Equal(t, expectedJson, string(jsonStr))

	out := goruntime.NewBitBuffer(goruntime.APER)
	require.NoError(t, decoded.Encode(out))
	require.Equal(t, input, out.Bytes())
}
