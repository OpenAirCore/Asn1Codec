package ngaputils

import (
	"testing"

	ngap "codeup.aliyun.com/radionxt/Asn1Codec/gen/go/ngap"
	"github.com/stretchr/testify/require"
)

func TestContainingRawRoundTrip(t *testing.T) {
	var item ngap.PDUSessionResourceSetupItemSUReq
	raw := []byte{0x01, 0x02, 0x03}
	require.NoError(t, SetContainingRaw(&item, raw))

	got, err := GetContainingRaw(&item)
	require.NoError(t, err)
	require.Equal(t, raw, got)
}

func TestContainingRawInvalid(t *testing.T) {
	require.Error(t, SetContainingRaw(nil, []byte{1}))
	require.Error(t, SetContainingRaw(ngap.PDUSessionResourceSetupItemSUReq{}, []byte{1}))
	_, err := GetContainingRaw((*ngap.PDUSessionResourceSetupItemSUReq)(nil))
	require.Error(t, err)
}
