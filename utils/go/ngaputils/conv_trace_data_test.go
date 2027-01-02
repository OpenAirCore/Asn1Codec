package ngaputils

import (
	"encoding/hex"
	"testing"

	"codeup.aliyun.com/radionxt/Asn1Codec/gen/go/ngap"
	"codeup.aliyun.com/radionxt/Asn1Codec/runtime/goruntime"
	"codeup.aliyun.com/radionxt/Asn1Codec/utils/go/ngaputils/models"
	"github.com/stretchr/testify/require"
)

// ipv4BitString 构造测试用比特串(hex 解码, 供期望值比对)。
func ipv4BitString(hexStr string, bitLen int64) goruntime.BitString {
	data, err := hex.DecodeString(hexStr)
	if err != nil {
		panic(err)
	}
	return goruntime.BitString{Data: data, BitLen: bitLen}
}

// TraceDataToNgap 的期望值全部来自参考实现 ngapConvert 的 oracle 输出;
// TraceDataToModels 在参考实现中是未完成的 TODO stub, 本实现补齐为其逆过程。

func TestTraceDataToNgap(t *testing.T) {
	tests := []struct {
		name           string
		traceData      models.TraceData
		wantTraceID    []byte
		wantIfacesData []byte
		wantDepth      ngap.TraceDepth
	}{
		{
			name:           "medium",
			traceData:      models.TraceData{TraceRef: "46011-001122", TraceDepth: models.TraceDepth_MEDIUM, InterfaceList: "04", CollectionEntityIpv4Addr: "10.11.12.13"},
			wantTraceID:    []byte{0x64, 0xf0, 0x11, 0x00, 0x11, 0x22, 0xbe, 0xef},
			wantIfacesData: []byte{0x04},
			wantDepth:      ngap.TraceDepthMedium,
		},
		{
			name:           "max_wo_vendor_ext",
			traceData:      models.TraceData{TraceRef: "46000-0a0b0c", TraceDepth: models.TraceDepth_MAXIMUM_WO_VENDOR_EXTENSION, InterfaceList: "ff", CollectionEntityIpv4Addr: "10.11.12.13"},
			wantTraceID:    []byte{0x64, 0xf0, 0x00, 0x0a, 0x0b, 0x0c, 0xbe, 0xef},
			wantIfacesData: []byte{0xff},
			wantDepth:      ngap.TraceDepthMaximumWithoutVendorSpecificExtension,
		},
		{
			name:           "minimum_3digit_mnc",
			traceData:      models.TraceData{TraceRef: "310150-123456", TraceDepth: models.TraceDepth_MINIMUM, InterfaceList: "10", CollectionEntityIpv4Addr: "10.11.12.13"},
			wantTraceID:    []byte{0x13, 0x10, 0x05, 0x12, 0x34, 0x56, 0xbe, 0xef},
			wantIfacesData: []byte{0x10},
			wantDepth:      ngap.TraceDepthMinimum,
		},
		{
			name:           "medium_wo_vendor_ext_no_iface",
			traceData:      models.TraceData{TraceRef: "00101-000001", TraceDepth: models.TraceDepth_MEDIUM_WO_VENDOR_EXTENSION, InterfaceList: "", CollectionEntityIpv4Addr: "10.11.12.13"},
			wantTraceID:    []byte{0x00, 0xf1, 0x10, 0x00, 0x00, 0x01, 0xbe, 0xef},
			wantIfacesData: []byte{},
			wantDepth:      ngap.TraceDepthMediumWithoutVendorSpecificExtension,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := NgapConv.TraceDataToNgap(tc.traceData, "beef")

			require.Equal(t, ngap.NGRANTraceID(tc.wantTraceID), got.NGRANTraceID)
			require.Equal(t, int64(8), got.InterfacesToTrace.BitLen)
			require.Equal(t, tc.wantIfacesData, got.InterfacesToTrace.Data)
			require.Equal(t, ngap.TransportLayerAddress(ipv4BitString("0a0b0c0d", 32)), got.TraceCollectionEntityIPAddress)
			require.Equal(t, tc.wantDepth, got.TraceDepth)
		})
	}
}

func TestTraceDataToNgapInvalid(t *testing.T) {
	// trsr 长度不为 4 个 hex 字符 / TraceRef 格式非法时返回空 TraceActivation
	require.Equal(t, ngap.TraceActivation{}, NgapConv.TraceDataToNgap(models.TraceData{TraceRef: "46011-001122"}, "beef0"))
	require.Equal(t, ngap.TraceActivation{}, NgapConv.TraceDataToNgap(models.TraceData{TraceRef: "46011_001122"}, "beef"))
}

func TestTraceDataToNgapInvalidTraceRefShort(t *testing.T) {
	// mcc+mnc 部分不足 5 位时返回空 TraceActivation, 不 panic
	require.Equal(t, ngap.TraceActivation{},
		NgapConv.TraceDataToNgap(models.TraceData{TraceRef: "460-001122"}, "beef"))
}

func TestTraceDataToModels(t *testing.T) {
	tests := []struct {
		name       string
		activation ngap.TraceActivation
		want       models.TraceData
	}{
		{
			name: "medium",
			activation: ngap.TraceActivation{
				NGRANTraceID:                   ngap.NGRANTraceID{0x64, 0xf0, 0x11, 0x00, 0x11, 0x22, 0xbe, 0xef},
				InterfacesToTrace:              ngap.InterfacesToTrace(ipv4BitString("04", 8)),
				TraceDepth:                     ngap.TraceDepthMedium,
				TraceCollectionEntityIPAddress: ngap.TransportLayerAddress(ipv4BitString("0a0b0c0d", 32)),
			},
			want: models.TraceData{
				TraceRef:                 "46011-001122",
				InterfaceList:            "04",
				TraceDepth:               models.TraceDepth_MEDIUM,
				CollectionEntityIpv4Addr: "10.11.12.13",
			},
		},
		{
			name: "max_wo_vendor_ext",
			activation: ngap.TraceActivation{
				NGRANTraceID:                   ngap.NGRANTraceID{0x64, 0xf0, 0x00, 0x0a, 0x0b, 0x0c, 0xbe, 0xef},
				InterfacesToTrace:              ngap.InterfacesToTrace(ipv4BitString("ff", 8)),
				TraceDepth:                     ngap.TraceDepthMaximumWithoutVendorSpecificExtension,
				TraceCollectionEntityIPAddress: ngap.TransportLayerAddress(ipv4BitString("0a0b0c0d", 32)),
			},
			want: models.TraceData{
				TraceRef:                 "46000-0a0b0c",
				InterfaceList:            "ff",
				TraceDepth:               models.TraceDepth_MAXIMUM_WO_VENDOR_EXTENSION,
				CollectionEntityIpv4Addr: "10.11.12.13",
			},
		},
		{
			name: "3digit_mnc",
			activation: ngap.TraceActivation{
				NGRANTraceID:                   ngap.NGRANTraceID{0x13, 0x10, 0x05, 0x12, 0x34, 0x56, 0xbe, 0xef},
				InterfacesToTrace:              ngap.InterfacesToTrace(ipv4BitString("10", 8)),
				TraceDepth:                     ngap.TraceDepthMinimum,
				TraceCollectionEntityIPAddress: ngap.TransportLayerAddress(ipv4BitString("0a0b0c0d", 32)),
			},
			want: models.TraceData{
				TraceRef:                 "310150-123456",
				InterfaceList:            "10",
				TraceDepth:               models.TraceDepth_MINIMUM,
				CollectionEntityIpv4Addr: "10.11.12.13",
			},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := NgapConv.TraceDataToModels(tc.activation)
			require.Equal(t, tc.want, got)
		})
	}
}

func TestTraceDataRoundTrip(t *testing.T) {
	depths := []models.TraceDepth{
		models.TraceDepth_MINIMUM,
		models.TraceDepth_MEDIUM,
		models.TraceDepth_MAXIMUM,
		models.TraceDepth_MINIMUM_WO_VENDOR_EXTENSION,
		models.TraceDepth_MEDIUM_WO_VENDOR_EXTENSION,
		models.TraceDepth_MAXIMUM_WO_VENDOR_EXTENSION,
	}
	refs := []string{"46011-001122", "46000-0a0b0c", "310150-123456", "00101-000001"}
	for _, depth := range depths {
		for _, ref := range refs {
			in := models.TraceData{
				TraceRef:                 ref,
				TraceDepth:               depth,
				InterfaceList:            "04",
				CollectionEntityIpv4Addr: "10.11.12.13",
			}
			activation := NgapConv.TraceDataToNgap(in, "beef")
			require.Equal(t, 8, len(activation.NGRANTraceID))
			back := NgapConv.TraceDataToModels(activation)
			require.Equal(t, in, back)
		}
	}
}

func TestTraceDataCombinedIP(t *testing.T) {
	in := models.TraceData{
		TraceRef:                 "46011-001122",
		TraceDepth:               models.TraceDepth_MINIMUM,
		InterfaceList:            "04",
		CollectionEntityIpv4Addr: "1.2.3.4",
		CollectionEntityIpv6Addr: "2001:db8:0:1:0:0:0:1",
	}
	activation := NgapConv.TraceDataToNgap(in, "beef")
	require.Equal(t, int64(160), activation.TraceCollectionEntityIPAddress.BitLen)
	back := NgapConv.TraceDataToModels(activation)
	require.Equal(t, in.TraceRef, back.TraceRef)
	require.Equal(t, in.TraceDepth, back.TraceDepth)
	require.Equal(t, "1.2.3.4", back.CollectionEntityIpv4Addr)
	require.Equal(t, "2001:db8:0:1::1", back.CollectionEntityIpv6Addr)
}
