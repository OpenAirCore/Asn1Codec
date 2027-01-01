package ngaputils

import (
	"testing"

	"codeup.aliyun.com/radionxt/Asn1Codec/gen/go/ngap"
	"github.com/stretchr/testify/require"
)

// 期望值全部来自参考实现 ngapConvert 的 oracle 输出。

func TestPortNumberToNgap(t *testing.T) {
	tests := []struct {
		port int32
		want []byte
	}{
		{port: 0, want: []byte{0x00, 0x00}},
		{port: 22, want: []byte{0x00, 0x16}},
		{port: 3800, want: []byte{0x0e, 0xd8}},
		{port: 65535, want: []byte{0xff, 0xff}},
	}
	for _, tc := range tests {
		got := NgapConv.PortNumberToNgap(tc.port)
		require.Equal(t, ngap.PortNumber(tc.want), got)
	}
}

func TestPortNumberToInt(t *testing.T) {
	tests := []struct {
		port []byte
		want int32
	}{
		{port: []byte{0x00, 0x00}, want: 0},
		{port: []byte{0x00, 0x16}, want: 22},
		{port: []byte{0x0e, 0xd8}, want: 3800},
		{port: []byte{0xff, 0xff}, want: 65535},
	}
	for _, tc := range tests {
		got := NgapConv.PortNumberToInt(ngap.PortNumber(tc.port))
		require.Equal(t, tc.want, got)
	}
}

func TestPortNumberToIntInvalid(t *testing.T) {
	// 长度不为 2 时返回 0, 不 panic
	require.Zero(t, NgapConv.PortNumberToInt(ngap.PortNumber{0x00}))
}

func TestPortNumberRoundTrip(t *testing.T) {
	for _, p := range []int32{0, 22, 3800, 65535} {
		require.Equal(t, p, NgapConv.PortNumberToInt(NgapConv.PortNumberToNgap(p)))
	}
}
