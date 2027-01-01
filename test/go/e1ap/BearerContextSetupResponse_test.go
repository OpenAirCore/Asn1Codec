package e1ap

import (
	"encoding/json"
	"testing"

	e1ap "codeup.aliyun.com/radionxt/Asn1Codec/gen/go/e1ap"
	"codeup.aliyun.com/radionxt/Asn1Codec/runtime/goruntime"

	"github.com/stretchr/testify/require"
)

// Vector from srsRAN tests/unittests/asn1/asn1_e1ap_test.cpp
// (BearerContextSetupResponse, 59 octets, APER).
func TestE1apBearerContextSetupResponseDecodeEncode(t *testing.T) {
	input := []byte{
		0x20, 0x08, 0x00, 0x37, 0x00, 0x00, 0x03, 0x00, 0x02, 0x00, 0x02, 0x00, 0x09, 0x00, 0x03, 0x00,
		0x03, 0x40, 0x02, 0x80, 0x00, 0x10, 0x40, 0x23, 0x40, 0x00, 0x01, 0x00, 0x2e, 0x40, 0x1c, 0x00,
		0x00, 0x01, 0x01, 0xf0, 0xac, 0x15, 0x06, 0x09, 0x00, 0x00, 0x02, 0x83, 0x00, 0x06, 0x00, 0x1f,
		0xac, 0x15, 0x06, 0x09, 0x80, 0x00, 0x02, 0x83, 0x00, 0x00, 0x80,
	}

	buf := goruntime.NewBitBufferFromBytes(input, goruntime.APER)
	var decoded e1ap.E1AP_PDU
	require.NoError(t, decoded.Decode(buf))
	require.Equal(t, e1ap.E1AP_PDUPresentSuccessfulOutcome, decoded.Present)
	require.Equal(t, e1ap.ProcedureCode(e1ap.ProcedureCode_id_bearerContextSetup), decoded.SuccessfulOutcome.ProcedureCode)
	require.Equal(t, e1ap.CriticalityReject, decoded.SuccessfulOutcome.Criticality)
	require.Equal(t, e1ap.SuccessfulOutcomeValuePresentBearerContextSetupResponse, decoded.SuccessfulOutcome.Value.Present)
	require.NotNil(t, decoded.SuccessfulOutcome.Value.BearerContextSetupResponse)
	require.NoError(t, decoded.SuccessfulOutcome.Value.BearerContextSetupResponse.Validate())

	expectedJson := `{
  "Present": 2,
  "SuccessfulOutcome": {
    "ProcedureCode": 8,
    "Value": {
      "Present": 7,
      "BearerContextSetupResponse": {
        "ProtocolIEs": [
          {
            "Id": 2,
            "Value": {
              "GNB_CU_CP_UE_E1AP_ID": 9
            }
          },
          {
            "Id": 3,
            "Value": {
              "Present": 1,
              "GNB_CU_UP_UE_E1AP_ID": 640
            }
          },
          {
            "Id": 16,
            "Criticality": 1,
            "Value": {
              "Present": 2,
              "System_BearerContextSetupResponse": {
                "Present": 2,
                "NG_RAN_BearerContextSetupResponse": [
                  {
                    "Id": 46,
                    "Criticality": 1,
                    "Value": {
                      "PDU_Session_Resource_Setup_List": [
                        {
                          "PDU_Session_ID": 1,
                          "SecurityResult": {},
                          "NG_DL_UP_TNL_Information": {
                            "Present": 1,
                            "GTPTunnel": {
                              "TransportLayerAddress": {
                                "Data": "rBUGCQ==",
                                "BitLen": 32
                              },
                              "GTP_TEID": "AAACgw=="
                            }
                          },
                          "PDU_Session_Data_Forwarding_Information_Response": {
                            "UL_Data_Forwarding": {},
                            "DL_Data_Forwarding": {}
                          },
                          "DRB_Setup_List_NG_RAN": [
                            {
                              "DRB_ID": 4,
                              "DRB_data_Forwarding_Information_Response": {
                                "UL_Data_Forwarding": {},
                                "DL_Data_Forwarding": {}
                              },
                              "UL_UP_Transport_Parameters": [
                                {
                                  "UP_TNL_Information": {
                                    "Present": 1,
                                    "GTPTunnel": {
                                      "TransportLayerAddress": {
                                        "Data": "rBUGCQ==",
                                        "BitLen": 32
                                      },
                                      "GTP_TEID": "gAACgw=="
                                    }
                                  }
                                }
                              ],
                              "Flow_Setup_List": [
                                {
                                  "QoS_Flow_Identifier": 1
                                }
                              ]
                            }
                          ]
                        }
                      ]
                    }
                  }
                ]
              }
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
