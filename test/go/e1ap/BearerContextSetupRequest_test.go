package e1ap

import (
	"encoding/json"
	"testing"

	e1ap "codeup.aliyun.com/radionxt/Asn1Codec/gen/go/e1ap"
	"codeup.aliyun.com/radionxt/Asn1Codec/runtime/goruntime"

	"github.com/stretchr/testify/require"
)

// Vector from srsRAN tests/unittests/asn1/asn1_e1ap_test.cpp
// (BearerContextSetupRequest, 109 octets, APER).
func TestE1apBearerContextSetupRequestDecodeEncode(t *testing.T) {
	input := []byte{
		0x00, 0x08, 0x00, 0x69, 0x00, 0x00, 0x07, 0x00, 0x02, 0x00, 0x02, 0x00, 0x09, 0x00, 0x0d, 0x00,
		0x13, 0x00, 0x00, 0x10, 0xa6, 0xae, 0x39, 0xef, 0xbe, 0x0d, 0x42, 0x4c, 0xd8, 0x5f, 0x4a, 0x9c,
		0x3a, 0xee, 0x04, 0x14, 0x00, 0x0e, 0x00, 0x05, 0x30, 0x3b, 0x9a, 0xca, 0x00, 0x00, 0x3a, 0x40,
		0x03, 0x02, 0xf8, 0x99, 0x00, 0x17, 0x00, 0x01, 0x40, 0x00, 0x0f, 0x00, 0x2a, 0x40, 0x00, 0x01,
		0x00, 0x2a, 0x00, 0x23, 0x00, 0x40, 0x01, 0x00, 0x02, 0x12, 0x30, 0x05, 0xf5, 0xe1, 0x00, 0x01,
		0xf0, 0xac, 0x15, 0x04, 0x86, 0x00, 0x00, 0x00, 0x36, 0x00, 0x03, 0x01, 0x30, 0x0a, 0x20, 0xef,
		0x00, 0x00, 0x00, 0x80, 0x00, 0x09, 0x7a, 0x00, 0x4d, 0x40, 0x02, 0x00, 0x00,
	}

	buf := goruntime.NewBitBufferFromBytes(input, goruntime.APER)
	var decoded e1ap.E1AP_PDU
	require.NoError(t, decoded.Decode(buf))
	require.Equal(t, e1ap.E1AP_PDUPresentInitiatingMessage, decoded.Present)
	require.Equal(t, e1ap.ProcedureCode(e1ap.ProcedureCode_id_bearerContextSetup), decoded.InitiatingMessage.ProcedureCode)
	require.Equal(t, e1ap.CriticalityReject, decoded.InitiatingMessage.Criticality)
	require.Equal(t, e1ap.InitiatingMessageValuePresentBearerContextSetupRequest, decoded.InitiatingMessage.Value.Present)
	require.NotNil(t, decoded.InitiatingMessage.Value.BearerContextSetupRequest)
	require.NoError(t, decoded.InitiatingMessage.Value.BearerContextSetupRequest.Validate())

	expectedJson := `{
  "Present": 1,
  "InitiatingMessage": {
    "ProcedureCode": 8,
    "Value": {
      "Present": 8,
      "BearerContextSetupRequest": {
        "ProtocolIEs": [
          {
            "Id": 2,
            "Value": {
              "GNB_CU_CP_UE_E1AP_ID": 9
            }
          },
          {
            "Id": 13,
            "Value": {
              "Present": 1,
              "SecurityInformation": {
                "SecurityAlgorithm": {},
                "UPSecuritykey": {
                  "EncryptionKey": "pq45774NQkzYX0qcOu4EFA=="
                }
              }
            }
          },
          {
            "Id": 14,
            "Value": {
              "Present": 2,
              "BitRate": 1000000000
            }
          },
          {
            "Id": 58,
            "Criticality": 1,
            "Value": {
              "Present": 3,
              "PLMN_Identity": "AviZ"
            }
          },
          {
            "Id": 23,
            "Value": {
              "Present": 4,
              "ActivityNotificationLevel": 2
            }
          },
          {
            "Id": 15,
            "Value": {
              "Present": 7,
              "System_BearerContextSetupRequest": {
                "Present": 2,
                "NG_RAN_BearerContextSetupRequest": [
                  {
                    "Id": 42,
                    "Value": {
                      "PDU_Session_Resource_To_Setup_List": [
                        {
                          "PDU_Session_ID": 1,
                          "SNSSAI": {
                            "SST": "AQ=="
                          },
                          "SecurityIndication": {
                            "IntegrityProtectionIndication": 2,
                            "ConfidentialityProtectionIndication": 2,
                            "MaximumIPdatarate": {}
                          },
                          "PDU_Session_Resource_DL_AMBRPresent": true,
                          "PDU_Session_Resource_DL_AMBR": 100000000,
                          "NG_UL_UP_TNL_Information": {
                            "Present": 1,
                            "GTPTunnel": {
                              "TransportLayerAddress": {
                                "Data": "rBUEhg==",
                                "BitLen": 32
                              },
                              "GTP_TEID": "AAAANg=="
                            }
                          },
                          "PDU_Session_Data_Forwarding_Information_Request": {},
                          "Existing_Allocated_NG_DL_UP_TNL_Info": {},
                          "DRB_To_Setup_List_NG_RAN": [
                            {
                              "DRB_ID": 4,
                              "SDAP_Configuration": {
                                "SDAP_Header_DL": 1
                              },
                              "PDCP_Configuration": {
                                "PDCP_SN_Size_UL": 1,
                                "PDCP_SN_Size_DL": 1,
                                "RLC_Mode": 1,
                                "ROHC_Parameters": {},
                                "T_ReorderingTimerPresent": true,
                                "T_ReorderingTimer": {
                                  "T_Reordering": 14
                                },
                                "DiscardTimerPresent": true,
                                "DiscardTimer": 15
                              },
                              "Cell_Group_Information": [
                                {}
                              ],
                              "Qos_flow_Information_To_Be_Setup": [
                                {
                                  "QoS_Flow_Identifier": 1,
                                  "QoSFlowLevelQoSParameters": {
                                    "QoS_Characteristics": {
                                      "Present": 1,
                                      "Non_Dynamic_5QI": {
                                        "FiveQI": 9
                                      }
                                    },
                                    "NGRANallocationRetentionPriority": {
                                      "PriorityLevel": 15,
                                      "Pre_emptionVulnerability": 1
                                    },
                                    "GBR_QoS_Flow_Information": {}
                                  }
                                }
                              ],
                              "DRB_Data_Forwarding_Information_Request": {},
                              "PDCP_SN_Status_Information": {
                                "PdcpStatusTransfer_UL": {
                                  "CountValue": {}
                                },
                                "PdcpStatusTransfer_DL": {}
                              }
                            }
                          ]
                        }
                      ]
                    }
                  }
                ]
              }
            }
          },
          {
            "Id": 77,
            "Criticality": 1,
            "Value": {
              "Present": 9,
              "GNB_DU_ID": 0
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
