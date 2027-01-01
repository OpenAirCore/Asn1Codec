package rrc

import (
	rrc "codeup.aliyun.com/radionxt/Asn1Codec/gen/go/rrc_5g"
	"codeup.aliyun.com/radionxt/Asn1Codec/runtime/goruntime"
	"encoding/json"
	"os"
	"testing"

	"github.com/stretchr/testify/require"
)

// NR Radio Resource Control (RRC) protocol
//     UL-DCCH-Message
//         message: c1 (0)
//             c1: rrcReconfigurationComplete (1)
//                 rrcReconfigurationComplete
//                     rrc-TransactionIdentifier: 0
//                     criticalExtensions: rrcReconfigurationComplete (0)
//                         rrcReconfigurationComplete

func TestRrcReconfigurationCompleteDecodeEncode(t *testing.T) {
	goruntime.SetLogWriter(os.Stderr)
	input := []byte{0x8, 0x0}

	// decode
	buf1 := goruntime.NewBitBufferFromBytes(input, goruntime.UPER)
	var decoded rrc.UL_DCCH_Message
	require.NoError(t, decoded.Decode(buf1))
	// require.Equal(t, ngap.ProcedureCode(ngap.ProcedureCode_id_DownlinkNASTransport), decoded.InitiatingMessage.ProcedureCode)
	// require.Equal(t, ngap.CriticalityIgnore, decoded.InitiatingMessage.Criticality)
	// require.Equal(t, ngap.NGAP_ELEMENTARY_PROCEDURE_InitiatingMessageValuePresentDownlinkNASTransport, decoded.InitiatingMessage.Value.Present)
	// require.NotNil(t, decoded.InitiatingMessage.Value.DownlinkNASTransport)
	// require.NotEmpty(t, decoded.InitiatingMessage.Value.DownlinkNASTransport.ProtocolIEs)

	jsonStr, _ := json.MarshalIndent(decoded, "", "  ")
	t.Logf("Decoded JSON: %s", string(jsonStr))

	// encode
	buf2 := goruntime.NewBitBuffer(goruntime.UPER)
	require.NoError(t, decoded.Encode(buf2))

	require.Equal(t, input, buf2.Bytes())
}
