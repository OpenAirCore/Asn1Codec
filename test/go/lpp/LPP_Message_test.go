package lpp

import (
	"encoding/json"
	"testing"

	lpp "codeup.aliyun.com/radionxt/Asn1Codec/gen/go/lpp"
	"codeup.aliyun.com/radionxt/Asn1Codec/runtime/goruntime"

	"github.com/stretchr/testify/require"
)

func TestLppMessageDecodeEncode(t *testing.T) {
	input := []byte{0xc0, 0x0f, 0x03}

	buf := goruntime.NewBitBufferFromBytes(input, goruntime.UPER)
	var decoded lpp.LPP_Message
	require.NoError(t, decoded.Decode(buf))
	require.True(t, decoded.TransactionIDPresent)
	require.Equal(t, lpp.InitiatorLocationServer, decoded.TransactionID.Initiator)
	require.Equal(t, lpp.TransactionNumber(7), decoded.TransactionID.TransactionNumber)
	require.True(t, decoded.EndTransaction)
	require.True(t, decoded.SequenceNumberPresent)
	require.Equal(t, lpp.SequenceNumber(3), decoded.SequenceNumber)

	expectedJson := `{
  "TransactionIDPresent": true,
  "TransactionID": {
    "TransactionNumber": 7
  },
  "EndTransaction": true,
  "SequenceNumberPresent": true,
  "SequenceNumber": 3,
  "Acknowledgement": {},
  "Lpp_MessageBody": {}
}`

	jsonStr, err := json.MarshalIndent(decoded, "", "  ")
	require.NoError(t, err)
	t.Logf("Decoded JSON: %s", string(jsonStr))
	require.Equal(t, expectedJson, string(jsonStr))

	out := goruntime.NewBitBuffer(goruntime.UPER)
	require.NoError(t, decoded.Encode(out))
	require.Equal(t, input, out.Bytes())
}
