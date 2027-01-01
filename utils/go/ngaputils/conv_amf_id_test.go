package ngaputils

import (
	"encoding/hex"
	"testing"

	"github.com/stretchr/testify/require"
)

// 期望值全部来自参考实现 ngapConvert 的 oracle 输出。

func TestAmfIdToNgap(t *testing.T) {
	tests := []struct {
		name       string
		amfId      string
		wantRegion string
		wantSet    string
		wantPtr    string
	}{
		{name: "141234", amfId: "141234", wantRegion: "14", wantSet: "1200", wantPtr: "d0"},
		{name: "010203", amfId: "010203", wantRegion: "01", wantSet: "0200", wantPtr: "0c"},
		{name: "a1b2c3", amfId: "a1b2c3", wantRegion: "a1", wantSet: "b2c0", wantPtr: "0c"},
		{name: "2f1100", amfId: "2f1100", wantRegion: "2f", wantSet: "1100", wantPtr: "00"},
		{name: "deadbe", amfId: "deadbe", wantRegion: "de", wantSet: "ad80", wantPtr: "f8"},
		{name: "000000", amfId: "000000", wantRegion: "00", wantSet: "0000", wantPtr: "00"},
		{name: "8a30b1", amfId: "8a30b1", wantRegion: "8a", wantSet: "3080", wantPtr: "c4"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			region, set, ptr := NgapConv.AmfIdToNgap(tc.amfId)

			require.Equal(t, int64(8), region.BitLen)
			require.Equal(t, hexString(tc.wantRegion), region.Data)
			require.Equal(t, int64(10), set.BitLen)
			require.Equal(t, hexString(tc.wantSet), set.Data)
			require.Equal(t, int64(6), ptr.BitLen)
			require.Equal(t, hexString(tc.wantPtr), ptr.Data)
		})
	}
}

func TestAmfIdToNgapTooShort(t *testing.T) {
	region, set, ptr := NgapConv.AmfIdToNgap("1234")
	require.Empty(t, region.Data)
	require.Empty(t, set.Data)
	require.Empty(t, ptr.Data)
}

func TestAmfIdRoundTrip(t *testing.T) {
	for _, s := range []string{"141234", "010203", "a1b2c3", "2f1100", "deadbe", "000000", "8a30b1"} {
		region, set, ptr := NgapConv.AmfIdToNgap(s)
		back := NgapConv.AmfIdToModels(region, set, ptr)
		require.Equal(t, s, back)
	}
}

func hexString(s string) []byte {
	b, err := hex.DecodeString(s)
	if err != nil {
		panic(err)
	}
	return b
}
