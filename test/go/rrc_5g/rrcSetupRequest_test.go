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
//     UL-CCCH-Message
//         message: c1 (0)
//             c1: rrcSetupRequest (0)
//                 rrcSetupRequest
//                     rrcSetupRequest
//                         ue-Identity: randomValue (1)
//                             randomValue: c5a6302d2c [bit length 39, 1 LSB pad bits, 1100 0101  1010 0110  0011 0000  0010 1101  0010 110. decimal value 424448366230]
//                         establishmentCause: mo-Signalling (3)
//                         spare: 00 [bit length 1, 7 LSB pad bits, 0... .... decimal value 0]

func TestRrcSetupRequestDecodeEncode(t *testing.T) {
	goruntime.SetLogWriter(os.Stderr)
	input := []byte{0x1c, 0x5a, 0x63, 0x2, 0xd2, 0xc6}

	// decode
	buf1 := goruntime.NewBitBufferFromBytes(input, goruntime.UPER)
	var decoded rrc.UL_CCCH_Message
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
