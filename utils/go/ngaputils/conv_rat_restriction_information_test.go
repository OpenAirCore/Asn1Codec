package ngaputils

import (
	"testing"

	"codeup.aliyun.com/radionxt/Asn1Codec/gen/go/ngap"
	"codeup.aliyun.com/radionxt/Asn1Codec/runtime/goruntime"
	"codeup.aliyun.com/radionxt/Asn1Codec/utils/go/ngaputils/models"
	"github.com/stretchr/testify/require"
)

// 期望值全部来自参考实现 ngapConvert 的 oracle 输出。

func TestRATRestrictionInformationToNgap(t *testing.T) {
	tests := []struct {
		ratType  models.RatType
		wantData []byte
		wantLen  int64
	}{
		{ratType: models.RatType_EUTRA, wantData: []byte{0x80}, wantLen: 8},
		{ratType: models.RatType_NR, wantData: []byte{0x40}, wantLen: 8},
		// 不支持的类型返回空比特串
		{ratType: models.RatType_WLAN, wantLen: 0},
	}
	for _, tc := range tests {
		got := NgapConv.RATRestrictionInformationToNgap(tc.ratType)
		want := ngap.RATRestrictionInformation(goruntime.BitString{Data: tc.wantData, BitLen: tc.wantLen})
		require.Equal(t, want, got)
	}
}
