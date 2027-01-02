package ngaputils

import (
	"testing"

	"codeup.aliyun.com/radionxt/Asn1Codec/gen/go/ngap"
	"codeup.aliyun.com/radionxt/Asn1Codec/utils/go/ngaputils/models"
	"github.com/stretchr/testify/require"
)

func TestSNssaiToNgap(t *testing.T) {
	tests := []struct {
		name          string
		sst           int32
		sd            string
		wantSST       []byte
		wantSDPresent bool
		wantSD        []byte
	}{
		{name: "no_sd", sst: 1, sd: "", wantSST: []byte{0x01}},
		{name: "with_sd", sst: 1, sd: "010203", wantSST: []byte{0x01}, wantSDPresent: true, wantSD: []byte{0x01, 0x02, 0x03}},
		{name: "max_sst", sst: 222, sd: "ffffff", wantSST: []byte{0xde}, wantSDPresent: true, wantSD: []byte{0xff, 0xff, 0xff}},
		{name: "zero_sst", sst: 0, sd: "abcdef", wantSST: []byte{0x00}, wantSDPresent: true, wantSD: []byte{0xab, 0xcd, 0xef}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := NgapConv.SNssaiToNgap(models.Snssai{Sst: tc.sst, Sd: tc.sd})
			require.Equal(t, ngap.SST(tc.wantSST), got.SST)
			require.Equal(t, tc.wantSDPresent, got.SDPresent)
			require.Equal(t, ngap.SD(tc.wantSD), got.SD)
		})
	}
}

func TestSNssaiToNgapInvalidSD(t *testing.T) {
	// SD 不是合法 hex 时应保持 SD 缺省并告警(不 panic)
	got := NgapConv.SNssaiToNgap(models.Snssai{Sst: 1, Sd: "xyz"})
	require.Equal(t, ngap.SST{0x01}, got.SST)
	require.False(t, got.SDPresent)
}

func TestSNssaiToModels(t *testing.T) {
	tests := []struct {
		name    string
		sst     []byte
		sd      []byte
		sdPres  bool
		wantSst int32
		wantSd  string
	}{
		{name: "no_sd", sst: []byte{1}, wantSst: 1},
		{name: "with_sd", sst: []byte{222}, sd: []byte{0xff, 0xff, 0xff}, sdPres: true, wantSst: 222, wantSd: "ffffff"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			snssai := ngap.S_NSSAI{SST: ngap.SST(tc.sst), SDPresent: tc.sdPres, SD: ngap.SD(tc.sd)}
			got := NgapConv.SNssaiToModels(snssai)
			require.Equal(t, tc.wantSst, got.Sst)
			require.Equal(t, tc.wantSd, got.Sd)
		})
	}
}

func TestSNssaiRoundTrip(t *testing.T) {
	for _, m := range []models.Snssai{
		{Sst: 1},
		{Sst: 1, Sd: "010203"},
		{Sst: 222, Sd: "ffffff"},
	} {
		snssai := NgapConv.SNssaiToNgap(m)
		back := NgapConv.SNssaiToModels(snssai)
		require.Equal(t, m, back)
	}
}

func TestAllowedNssaiToNgap(t *testing.T) {
	a1 := models.Snssai{Sst: 1}
	a2 := models.Snssai{Sst: 2, Sd: "ffffff"}
	got := NgapConv.AllowedNssaiToNgap([]models.AllowedSnssai{
		{AllowedSnssai: &a1},
		{AllowedSnssai: &a2},
	})
	require.Equal(t, 2, len(got))
	require.Equal(t, ngap.SST{0x01}, got[0].S_NSSAI.SST)
	require.False(t, got[0].S_NSSAI.SDPresent)
	require.Equal(t, ngap.SST{0x02}, got[1].S_NSSAI.SST)
	require.True(t, got[1].S_NSSAI.SDPresent)
	require.Equal(t, ngap.SD{0xff, 0xff, 0xff}, got[1].S_NSSAI.SD)
}

func TestAllowedNssaiToNgapNilItem(t *testing.T) {
	// 列表中允许出现 nil 项: 跳过并告警, 不 panic
	got := NgapConv.AllowedNssaiToNgap([]models.AllowedSnssai{{AllowedSnssai: nil}})
	require.Empty(t, got)
}

func TestAllowedNssaiRoundTrip(t *testing.T) {
	a1 := models.Snssai{Sst: 1}
	a2 := models.Snssai{Sst: 2, Sd: "ffffff"}
	in := []models.AllowedSnssai{{AllowedSnssai: &a1}, {AllowedSnssai: &a2}}
	back := NgapConv.AllowedNssaiToModels(NgapConv.AllowedNssaiToNgap(in))
	require.Equal(t, 2, len(back))
	for i := range in {
		require.Equal(t, *in[i].AllowedSnssai, *back[i].AllowedSnssai)
	}
}
