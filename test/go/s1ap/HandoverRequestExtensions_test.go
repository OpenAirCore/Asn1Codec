package ngap

import (
	"encoding/hex"
	"testing"

	s1ap "codeup.aliyun.com/radionxt/Asn1Codec/gen/go/s1ap"
	"codeup.aliyun.com/radionxt/Asn1Codec/runtime/goruntime"
	"github.com/stretchr/testify/require"
)

func TestS1apHandoverRequestTypedExtensions(t *testing.T) {
	// Independently verified with the legacy APER decoder: E-RAB 5, QCI 9,
	// IPv4 192.0.2.1, and Data-Forwarding-Not-Possible.
	encoded, err := hex.DecodeString("4a1fc0000201000000000009040000008f400100")
	require.NoError(t, err)
	// The suffix belongs to the surrounding message and must remain unread.
	buf := goruntime.NewBitBufferFromBytes(append(encoded, 0xab), goruntime.APER)
	var item s1ap.E_RABToBeSetupItemHOReq
	require.NoError(t, item.Decode(buf))
	require.Len(t, item.IE_Extensions, 1)
	extension := item.IE_Extensions[0]
	require.Equal(t, s1ap.ProtocolExtensionID(s1ap.ProtocolIEID_id_Data_Forwarding_Not_Possible), extension.Id)
	require.NotNil(t, extension.Extension.Data_Forwarding_Not_Possible)
	require.Equal(t, s1ap.Data_Forwarding_Not_PossibleData_Forwarding_not_Possible, *extension.Extension.Data_Forwarding_Not_Possible)
	require.Equal(t, len(encoded)*8, buf.BitLen())
	output := goruntime.NewBitBuffer(goruntime.APER)
	require.NoError(t, item.Encode(output))
	require.Equal(t, encoded, output.Bytes())
}

func TestS1apParameterizedHandoverListWire(t *testing.T) {
	// Full item list independently accepted by the legacy S1AP decoder. The
	// list uses SIZE(1..256), then IE 27 and its open-type payload (no CHOICE index).
	encoded, err := hex.DecodeString("00001b00144a1fc0000201000000000009040000008f400100")
	require.NoError(t, err)
	buf := goruntime.NewBitBufferFromBytes(append(encoded, 0xab), goruntime.APER)
	var list s1ap.E_RABToBeSetupListHOReq
	require.NoError(t, list.Decode(buf))
	require.Len(t, list, 1)
	require.Equal(t, s1ap.ProtocolIE_ID(s1ap.ProtocolIEID_id_E_RABToBeSetupItemHOReq), list[0].Id)
	item := list[0].Value.E_RABToBeSetupItemHOReq
	require.NotNil(t, item)
	require.Equal(t, s1ap.E_RAB_ID(5), item.E_RAB_ID)
	require.Equal(t, s1ap.QCI(9), item.E_RABlevelQosParameters.QCI)
	require.Equal(t, []byte{192, 0, 2, 1}, goruntime.BitString(item.TransportLayerAddress).Data)
	require.Len(t, item.IE_Extensions, 1)
	require.Equal(t, len(encoded)*8, buf.BitLen())
	output := goruntime.NewBitBuffer(goruntime.APER)
	require.NoError(t, list.Encode(output))
	require.Equal(t, encoded, output.Bytes())
}
