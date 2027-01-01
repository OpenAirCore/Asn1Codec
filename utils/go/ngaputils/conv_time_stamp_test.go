package ngaputils

import (
	"testing"

	"codeup.aliyun.com/radionxt/Asn1Codec/gen/go/ngap"
	"github.com/stretchr/testify/require"
)

// 期望值全部来自参考实现 ngapConvert 的 oracle 输出。
// TimeStampToNgap 在参考实现中是未完成的 TODO stub, 本实现按
// 4 字节大端无符号整数补齐(与 TimeStampToInt32 互为逆操作)。

func TestTimeStampToInt32(t *testing.T) {
	tests := []struct {
		data []byte
		want int32
	}{
		{data: []byte{0x00, 0x00, 0x00, 0x00}, want: 0},
		{data: []byte{0x49, 0x96, 0x02, 0xd2}, want: 1234567890},
	}
	for _, tc := range tests {
		got := NgapConv.TimeStampToInt32(ngap.TimeStamp(tc.data))
		require.Equal(t, tc.want, got)
	}
}

func TestTimeStampToInt32InvalidLen(t *testing.T) {
	// 长度不为 4 时返回 0 并告警, 不 panic
	require.Zero(t, NgapConv.TimeStampToInt32(ngap.TimeStamp{0x00, 0x00, 0x01}))
}

func TestTimeStampToNgap(t *testing.T) {
	tests := []struct {
		stamp int32
		want  []byte
	}{
		{stamp: 0, want: []byte{0x00, 0x00, 0x00, 0x00}},
		{stamp: 1234567890, want: []byte{0x49, 0x96, 0x02, 0xd2}},
		{stamp: -1, want: []byte{0xff, 0xff, 0xff, 0xff}},
	}
	for _, tc := range tests {
		got := NgapConv.TimeStampToNgap(tc.stamp)
		require.Equal(t, ngap.TimeStamp(tc.want), got)
	}
}

func TestTimeStampRoundTrip(t *testing.T) {
	for _, s := range []int32{0, 1, 1234567890, -1, 2147483647} {
		require.Equal(t, s, NgapConv.TimeStampToInt32(NgapConv.TimeStampToNgap(s)))
	}
}
