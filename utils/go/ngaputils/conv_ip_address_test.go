package ngaputils

import (
	"encoding/hex"
	"testing"

	"codeup.aliyun.com/radionxt/Asn1Codec/gen/go/ngap"
	"codeup.aliyun.com/radionxt/Asn1Codec/runtime/goruntime"
	"github.com/stretchr/testify/require"
)

// 期望值全部来自参考实现 ngapConvert 的 oracle 输出(160 位 toString 除外,
// 参考实现在该分支会越界 panic, 本实现按 TS 38.414 语义正确拆分)。

func TestIPAddressToNgapIPv4(t *testing.T) {
	got := NgapConv.IPAddressToNgap("127.0.0.1", "")
	require.Equal(t, int64(32), got.BitLen)
	require.Equal(t, []byte{0x7f, 0x00, 0x00, 0x01}, got.Data)
}

func TestIPAddressToNgapIPv6(t *testing.T) {
	got := NgapConv.IPAddressToNgap("", "2001:db8::1")
	require.Equal(t, int64(128), got.BitLen)
	want, _ := hex.DecodeString("20010db8000000000000000000000001")
	require.Equal(t, want, got.Data)
}

func TestIPAddressToNgapCombined(t *testing.T) {
	got := NgapConv.IPAddressToNgap("1.2.3.4", "2001:db8:0:1:0:0:0:1")
	require.Equal(t, int64(160), got.BitLen)
	want, _ := hex.DecodeString("0102030420010db8000000010000000000000001")
	require.Equal(t, want, got.Data)
}

func TestIPAddressToNgapEmpty(t *testing.T) {
	got := NgapConv.IPAddressToNgap("", "")
	require.Equal(t, int64(0), got.BitLen)
}

func TestIPAddressToNgapInvalid(t *testing.T) {
	got := NgapConv.IPAddressToNgap("999.1.1.1", "")
	require.Equal(t, int64(0), got.BitLen)
}

func TestIPAddressToString(t *testing.T) {
	tests := []struct {
		name   string
		data   string
		bitLen int64
		wantV4 string
		wantV6 string
	}{
		{name: "ipv4", data: "7f000001", bitLen: 32, wantV4: "127.0.0.1"},
		{name: "ipv4_b", data: "c0a80164", bitLen: 32, wantV4: "192.168.1.100"},
		{name: "ipv6", data: "20010db8000000000000000000000001", bitLen: 128, wantV6: "2001:db8::1"},
		{name: "ipv6_loopback", data: "00000000000000000000000000000001", bitLen: 128, wantV6: "::1"},
		{name: "combined", data: "0102030420010db8000000010000000000000001", bitLen: 160, wantV4: "1.2.3.4", wantV6: "2001:db8:0:1::1"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			data, err := hex.DecodeString(tc.data)
			require.NoError(t, err)
			addr := ngap.TransportLayerAddress(goruntime.BitString{Data: data, BitLen: tc.bitLen})
			v4, v6 := NgapConv.IPAddressToString(addr)
			require.Equal(t, tc.wantV4, v4)
			require.Equal(t, tc.wantV6, v6)
		})
	}
}

func TestIPAddressRoundTrip(t *testing.T) {
	tests := []struct {
		v4 string
		v6 string
	}{
		{v4: "127.0.0.1"},
		{v6: "2001:db8::1"},
		{v4: "1.2.3.4", v6: "2001:db8:0:1::1"},
	}
	for _, tc := range tests {
		addr := NgapConv.IPAddressToNgap(tc.v4, tc.v6)
		v4, v6 := NgapConv.IPAddressToString(addr)
		require.Equal(t, tc.v4, v4)
		require.Equal(t, tc.v6, v6)
	}
}
