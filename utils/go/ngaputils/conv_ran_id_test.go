package ngaputils

import (
	"encoding/hex"
	"testing"

	"codeup.aliyun.com/radionxt/Asn1Codec/gen/go/ngap"
	"codeup.aliyun.com/radionxt/Asn1Codec/runtime/goruntime"
	"codeup.aliyun.com/radionxt/Asn1Codec/utils/go/ngaputils/models"
	"github.com/stretchr/testify/require"
)

// 期望值全部来自参考实现 ngapConvert 的 oracle 输出。

func TestRanIDToNgapGNB(t *testing.T) {
	tests := []struct {
		name      string
		bitLength int32
		gNBValue  string
		wantData  string
		wantBits  int64
	}{
		{name: "32_bits", bitLength: 32, gNBValue: "a1b2c3d4", wantData: "a1b2c3d4", wantBits: 32},
		{name: "24_bits", bitLength: 24, gNBValue: "a1b2c3", wantData: "a1b2c3", wantBits: 24},
		{name: "22_bits", bitLength: 22, gNBValue: "123456", wantData: "123454", wantBits: 22},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := NgapConv.RanIDToNgap(models.GlobalRanNodeId{
				PlmnId: &models.PlmnId{Mcc: "460", Mnc: "11"},
				GNbId:  &models.GNbId{BitLength: tc.bitLength, GNBValue: tc.gNBValue},
			})

			require.Equal(t, ngap.GlobalRANNodeIDPresentGlobalGNB_ID, got.Present)
			require.NotNil(t, got.GlobalGNB_ID)
			require.Equal(t, ngap.PLMNIdentity{0x64, 0xf0, 0x11}, got.GlobalGNB_ID.PLMNIdentity)
			require.Equal(t, ngap.GNB_IDPresentGNB_ID, got.GlobalGNB_ID.GNB_ID.Present)
			require.NotNil(t, got.GlobalGNB_ID.GNB_ID.GNB_ID)
			data, err := hex.DecodeString(tc.wantData)
			require.NoError(t, err)
			require.Equal(t, data, got.GlobalGNB_ID.GNB_ID.GNB_ID.Data)
			require.Equal(t, tc.wantBits, got.GlobalGNB_ID.GNB_ID.GNB_ID.BitLen)
		})
	}
}

func TestRanIDToNgapNgENB(t *testing.T) {
	tests := []struct {
		name          string
		ngeNbId       string
		wantPresent   ngap.NgENB_IDPresent
		wantFieldData string
		wantBits      int64
	}{
		{name: "macro", ngeNbId: "MacroNGeNB-0A1B2",
			wantPresent: ngap.NgENB_IDPresentMacroNgENB_ID, wantFieldData: "0a1b00", wantBits: 18},
		{name: "short_macro", ngeNbId: "SMacroNGeNB-0A1B2",
			wantPresent: ngap.NgENB_IDPresentShortMacroNgENB_ID, wantFieldData: "0a1b20", wantBits: 20},
		{name: "long_macro", ngeNbId: "LMacroNGeNB-0A1B21",
			wantPresent: ngap.NgENB_IDPresentLongMacroNgENB_ID, wantFieldData: "0a1b20", wantBits: 21},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			// GNbId 为 nil 时应正常工作(参考实现需要非 nil 占位, 本实现做了防护)
			got := NgapConv.RanIDToNgap(models.GlobalRanNodeId{
				PlmnId:  &models.PlmnId{Mcc: "460", Mnc: "11"},
				NgeNbId: tc.ngeNbId,
			})

			require.Equal(t, ngap.GlobalRANNodeIDPresentGlobalNgENB_ID, got.Present)
			require.NotNil(t, got.GlobalNgENB_ID)
			require.Equal(t, ngap.PLMNIdentity{0x64, 0xf0, 0x11}, got.GlobalNgENB_ID.PLMNIdentity)
			require.Equal(t, tc.wantPresent, got.GlobalNgENB_ID.NgENB_ID.Present)

			var bs *goruntime.BitString
			switch tc.wantPresent {
			case ngap.NgENB_IDPresentMacroNgENB_ID:
				bs = got.GlobalNgENB_ID.NgENB_ID.MacroNgENB_ID
			case ngap.NgENB_IDPresentShortMacroNgENB_ID:
				bs = got.GlobalNgENB_ID.NgENB_ID.ShortMacroNgENB_ID
			case ngap.NgENB_IDPresentLongMacroNgENB_ID:
				bs = got.GlobalNgENB_ID.NgENB_ID.LongMacroNgENB_ID
			}
			require.NotNil(t, bs)
			data, err := hex.DecodeString(tc.wantFieldData)
			require.NoError(t, err)
			require.Equal(t, data, bs.Data)
			require.Equal(t, tc.wantBits, bs.BitLen)
		})
	}
}

func TestRanIDToNgapN3IWF(t *testing.T) {
	got := NgapConv.RanIDToNgap(models.GlobalRanNodeId{
		PlmnId:  &models.PlmnId{Mcc: "460", Mnc: "11"},
		N3IwfId: "abcd",
	})

	require.Equal(t, ngap.GlobalRANNodeIDPresentGlobalN3IWF_ID, got.Present)
	require.NotNil(t, got.GlobalN3IWF_ID)
	require.Equal(t, ngap.PLMNIdentity{0x64, 0xf0, 0x11}, got.GlobalN3IWF_ID.PLMNIdentity)
	require.Equal(t, ngap.N3IWF_IDPresentN3IWF_ID, got.GlobalN3IWF_ID.N3IWF_ID.Present)
	require.NotNil(t, got.GlobalN3IWF_ID.N3IWF_ID.N3IWF_ID)
	require.Equal(t, []byte{0xab, 0xcd}, got.GlobalN3IWF_ID.N3IWF_ID.N3IWF_ID.Data)
	require.Equal(t, int64(16), got.GlobalN3IWF_ID.N3IWF_ID.N3IWF_ID.BitLen)
}

func TestRanIDToNgapNothing(t *testing.T) {
	got := NgapConv.RanIDToNgap(models.GlobalRanNodeId{})
	require.Equal(t, ngap.GlobalRANNodeIDPresentNothing, got.Present)
}

func TestRanIdToModelsGNB(t *testing.T) {
	tests := []struct {
		name      string
		data      string
		bitLen    int64
		wantBits  int32
		wantValue string
	}{
		{name: "24_bits", data: "a1b2c3", bitLen: 24, wantBits: 24, wantValue: "a1b2c3"},
		{name: "32_bits", data: "a1b2c3d4", bitLen: 32, wantBits: 32, wantValue: "a1b2c3d4"},
		// 22 比特的显示值含字节对齐的右移处理, 与参考实现行为一致
		{name: "22_bits", data: "123454", bitLen: 22, wantBits: 22, wantValue: "048d15"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			data, err := hex.DecodeString(tc.data)
			require.NoError(t, err)
			bs := goruntime.BitString{Data: data, BitLen: tc.bitLen}
			got := NgapConv.RanIdToModels(ngap.GlobalRANNodeID{
				Present: ngap.GlobalRANNodeIDPresentGlobalGNB_ID,
				GlobalGNB_ID: &ngap.GlobalGNB_ID{
					PLMNIdentity: ngap.PLMNIdentity{0x64, 0xf0, 0x11},
					GNB_ID: ngap.GNB_ID{
						Present: ngap.GNB_IDPresentGNB_ID,
						GNB_ID:  &bs,
					},
				},
			})

			require.NotNil(t, got.GNbId)
			require.Equal(t, tc.wantBits, got.GNbId.BitLength)
			require.Equal(t, tc.wantValue, got.GNbId.GNBValue)
			require.NotNil(t, got.PlmnId)
			require.Equal(t, "460", got.PlmnId.Mcc)
			require.Equal(t, "11", got.PlmnId.Mnc)
		})
	}
}

func TestRanIdToModelsNgENB(t *testing.T) {
	// 18 比特 macro: 显示为 5 个 hex 字符, 末字符低 2 位为对齐填充(参考实现行为)
	bs := goruntime.BitString{Data: []byte{0x0a, 0x1b, 0x00}, BitLen: 18}
	got := NgapConv.RanIdToModels(ngap.GlobalRANNodeID{
		Present: ngap.GlobalRANNodeIDPresentGlobalNgENB_ID,
		GlobalNgENB_ID: &ngap.GlobalNgENB_ID{
			PLMNIdentity: ngap.PLMNIdentity{0x64, 0xf0, 0x11},
			NgENB_ID: ngap.NgENB_ID{
				Present:       ngap.NgENB_IDPresentMacroNgENB_ID,
				MacroNgENB_ID: &bs,
			},
		},
	})

	require.Equal(t, "MacroNGeNB-0a1b0", got.NgeNbId)
	require.Equal(t, "460", got.PlmnId.Mcc)
	require.Equal(t, "11", got.PlmnId.Mnc)
}

func TestRanIdToModelsN3IWF(t *testing.T) {
	bs := goruntime.BitString{Data: []byte{0xab, 0xcd}, BitLen: 16}
	got := NgapConv.RanIdToModels(ngap.GlobalRANNodeID{
		Present: ngap.GlobalRANNodeIDPresentGlobalN3IWF_ID,
		GlobalN3IWF_ID: &ngap.GlobalN3IWF_ID{
			PLMNIdentity: ngap.PLMNIdentity{0x64, 0xf0, 0x11},
			N3IWF_ID: ngap.N3IWF_ID{
				Present:  ngap.N3IWF_IDPresentN3IWF_ID,
				N3IWF_ID: &bs,
			},
		},
	})

	require.Equal(t, "abcd", got.N3IwfId)
	require.Equal(t, "460", got.PlmnId.Mcc)
	require.Equal(t, "11", got.PlmnId.Mnc)
}

func TestRanIdRoundTripStable(t *testing.T) {
	// 24/32 比特 gNB 与 N3IWF/ng-eNB(低位对齐场景)在往返中保持稳定
	tests := []models.GlobalRanNodeId{
		{PlmnId: &models.PlmnId{Mcc: "460", Mnc: "11"}, GNbId: &models.GNbId{BitLength: 32, GNBValue: "a1b2c3d4"}},
		{PlmnId: &models.PlmnId{Mcc: "460", Mnc: "11"}, GNbId: &models.GNbId{BitLength: 24, GNBValue: "a1b2c3"}},
		{PlmnId: &models.PlmnId{Mcc: "460", Mnc: "11"}, N3IwfId: "abcd"},
	}
	for _, m := range tests {
		got := NgapConv.RanIdToModels(NgapConv.RanIDToNgap(m))
		require.Equal(t, m.PlmnId.Mcc, got.PlmnId.Mcc)
		require.Equal(t, m.PlmnId.Mnc, got.PlmnId.Mnc)
		if m.GNbId != nil {
			require.NotNil(t, got.GNbId)
			require.Equal(t, m.GNbId.BitLength, got.GNbId.BitLength)
			require.Equal(t, m.GNbId.GNBValue, got.GNbId.GNBValue)
		} else {
			require.Equal(t, m.NgeNbId, got.NgeNbId)
			require.Equal(t, m.N3IwfId, got.N3IwfId)
		}
	}
}
