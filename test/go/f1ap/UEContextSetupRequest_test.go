package f1ap

import (
	"encoding/json"
	"testing"

	f1ap "codeup.aliyun.com/radionxt/Asn1Codec/gen/go/f1ap"
	"codeup.aliyun.com/radionxt/Asn1Codec/runtime/goruntime"

	"github.com/stretchr/testify/require"
)

// Vector from srsRAN tests/unittests/f1ap/du/f1ap_du_ue_context_setup_procedure_test.cpp
// (precanned UEContextSetupRequest, 72 octets, APER).
func TestF1apUEContextSetupRequestDecodeEncode(t *testing.T) {
	input := []byte{
		0x00, 0x05, 0x00, 0x44, 0x00, 0x00, 0x08, 0x00, 0x28, 0x00, 0x02, 0x00, 0x16, 0x00, 0x29, 0x40,
		0x03, 0x40, 0xa1, 0x27, 0x00, 0x3f, 0x00, 0x09, 0x00, 0x02, 0xf8, 0x99, 0x00, 0x0b, 0xc6, 0x14,
		0xe0, 0x00, 0x6b, 0x00, 0x01, 0x00, 0x00, 0x09, 0x00, 0x01, 0x00, 0x00, 0x4a, 0x00, 0x06, 0x00,
		0x00, 0x49, 0x00, 0x01, 0x08, 0x00, 0x32, 0x40, 0x0a, 0x09, 0x00, 0x03, 0x20, 0x08, 0x08, 0x95,
		0x75, 0x5b, 0x0c, 0x00, 0xb8, 0x40, 0x01, 0x00,
	}

	buf := goruntime.NewBitBufferFromBytes(input, goruntime.APER)
	var decoded f1ap.F1AP_PDU
	require.NoError(t, decoded.Decode(buf))
	require.Equal(t, f1ap.ProcedureCode(f1ap.ProcedureCode_id_UEContextSetup), decoded.InitiatingMessage.ProcedureCode)
	require.Equal(t, f1ap.CriticalityReject, decoded.InitiatingMessage.Criticality)
	require.Equal(t, f1ap.InitiatingMessageValuePresentUEContextSetupRequest, decoded.InitiatingMessage.Value.Present)
	require.NotNil(t, decoded.InitiatingMessage.Value.UEContextSetupRequest)
	require.NotEmpty(t, decoded.InitiatingMessage.Value.UEContextSetupRequest.ProtocolIEs)

	expectedJson := `{
  "Present": 1,
  "InitiatingMessage": {
    "ProcedureCode": 5,
    "Value": {
      "Present": 5,
      "UEContextSetupRequest": {
        "ProtocolIEs": [
          {
            "Id": 40,
            "Value": {
              "GNB_CU_UE_F1AP_ID": 22
            }
          },
          {
            "Id": 41,
            "Criticality": 1,
            "Value": {
              "Present": 1,
              "GNB_DU_UE_F1AP_ID": 41255
            }
          },
          {
            "Id": 63,
            "Value": {
              "Present": 2,
              "NRCGI": {
                "PLMN_Identity": "AviZ",
                "NRCellIdentity": {
                  "Data": "AAvGFOA=",
                  "BitLen": 36
                }
              }
            }
          },
          {
            "Id": 107,
            "Value": {
              "Present": 3,
              "ServCellIndex": 0
            }
          },
          {
            "Id": 9,
            "Value": {
              "Present": 5,
              "CUtoDURRCInformation": {}
            }
          },
          {
            "Id": 74,
            "Value": {
              "Present": 10,
              "SRBs_ToBeSetup_List": [
                {
                  "Id": 73,
                  "Value": {
                    "SRBs_ToBeSetup_Item": {
                      "SRBID": 2
                    }
                  }
                }
              ]
            }
          },
          {
            "Id": 50,
            "Criticality": 1,
            "Value": {
              "Present": 14,
              "RRCContainer": "AAMgCAiVdVsM"
            }
          },
          {
            "Id": 184,
            "Criticality": 1,
            "Value": {
              "Present": 18,
              "RRCDeliveryStatusRequest": 0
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
