package lpp

import (
	"testing"

	lpp "codeup.aliyun.com/radionxt/Asn1Codec/gen/go/lpp"
	"codeup.aliyun.com/radionxt/Asn1Codec/runtime/goruntime"

	"github.com/stretchr/testify/require"
)

func TestLppUsefulTypesRoundTrip(t *testing.T) {
	utc := &lpp.UTC_Time_r15{UtcTime_r15: []byte("250101000000Z"), UtcTime_ms_r15: 123}
	buf := goruntime.NewBitBuffer(goruntime.UPER)
	require.NoError(t, utc.Encode(buf))
	var decodedUTC lpp.UTC_Time_r15
	require.NoError(t, decodedUTC.Decode(goruntime.NewBitBufferFromBytes(buf.Bytes(), goruntime.UPER)))
	require.Equal(t, []byte("250101000000Z"), decodedUTC.UtcTime_r15)
	require.Equal(t, int64(123), decodedUTC.UtcTime_ms_r15)

	antenna := &lpp.AntennaDescription_r15{AntennaDescriptor_r15: []byte("antenna-1")}
	buf = goruntime.NewBitBuffer(goruntime.UPER)
	require.NoError(t, antenna.Encode(buf))
	var decodedAntenna lpp.AntennaDescription_r15
	require.NoError(t, decodedAntenna.Decode(goruntime.NewBitBufferFromBytes(buf.Bytes(), goruntime.UPER)))
	require.Equal(t, []byte("antenna-1"), decodedAntenna.AntennaDescriptor_r15)
}
