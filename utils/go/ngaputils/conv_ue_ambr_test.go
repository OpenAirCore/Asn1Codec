package ngaputils

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// 期望值全部来自参考实现 ngapConvert 的 oracle 输出。

func TestUEAmbrToInt64(t *testing.T) {
	tests := []struct {
		ambr string
		want int64
	}{
		{ambr: "100 Mbps", want: 100000000},
		{ambr: "1 Gbps", want: 1000000000},
		{ambr: "2 Kbps", want: 2000},
		{ambr: "123 bps", want: 123},
		{ambr: "0.5 Mbps", want: 500000},
		{ambr: "10 Kbps", want: 10000},
		{ambr: "1 Tbps", want: 1000000000000},
		{ambr: "5 bps", want: 5},
	}
	for _, tc := range tests {
		require.Equal(t, tc.want, NgapConv.UEAmbrToInt64(tc.ambr), "input %q", tc.ambr)
	}
}

func TestUEAmbrToInt64Invalid(t *testing.T) {
	// 数值无法解析或缺少单位时返回 0, 不 panic
	require.Zero(t, NgapConv.UEAmbrToInt64("abc Mbps"))
	require.Zero(t, NgapConv.UEAmbrToInt64("100"))
	require.Zero(t, NgapConv.UEAmbrToInt64(""))
}

func TestUEAmbrToInt64UnknownUnit(t *testing.T) {
	// 未知单位按 1.0 处理(与参考实现一致)
	require.Equal(t, int64(100), NgapConv.UEAmbrToInt64("100 XXX"))
}
