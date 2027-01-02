package ngaputils

import (
	"testing"

	"codeup.aliyun.com/radionxt/Asn1Codec/gen/go/ngap"
	"codeup.aliyun.com/radionxt/Asn1Codec/utils/go/ngaputils/models"
	"github.com/stretchr/testify/require"
)

func TestPlmnIdToNgap(t *testing.T) {
	tests := []struct {
		name string
		mcc  string
		mnc  string
		want []byte
	}{
		{name: "2_digit_mnc_00", mcc: "460", mnc: "00", want: []byte{0x64, 0xf0, 0x00}},
		{name: "2_digit_mnc_11", mcc: "460", mnc: "11", want: []byte{0x64, 0xf0, 0x11}},
		{name: "3_digit_mnc_011", mcc: "460", mnc: "011", want: []byte{0x64, 0x00, 0x11}},
		{name: "3_digit_mnc_150", mcc: "310", mnc: "150", want: []byte{0x13, 0x10, 0x05}},
		{name: "2_digit_mnc_01", mcc: "001", mnc: "01", want: []byte{0x00, 0xf1, 0x10}},
		{name: "2_digit_mnc_15", mcc: "310", mnc: "15", want: []byte{0x13, 0xf0, 0x51}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := NgapConv.PlmnIdToNgap(models.PlmnId{Mcc: tc.mcc, Mnc: tc.mnc})
			require.Equal(t, ngap.PLMNIdentity(tc.want), got)
		})
	}
}

func TestPlmnIdToNgapInvalid(t *testing.T) {
	tests := []struct {
		name string
		mcc  string
		mnc  string
	}{
		{name: "mcc_too_short", mcc: "46", mnc: "00"},
		{name: "mnc_too_long", mcc: "460", mnc: "0001"},
		{name: "mnc_too_short", mcc: "460", mnc: "0"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := NgapConv.PlmnIdToNgap(models.PlmnId{Mcc: tc.mcc, Mnc: tc.mnc})
			require.Nil(t, got)
		})
	}
}

func TestPlmnIdToModels(t *testing.T) {
	tests := []struct {
		name    string
		plmn    []byte
		wantMcc string
		wantMnc string
	}{
		{name: "mnc_00", plmn: []byte{0x64, 0xf0, 0x00}, wantMcc: "460", wantMnc: "00"},
		{name: "mnc_11", plmn: []byte{0x64, 0xf0, 0x11}, wantMcc: "460", wantMnc: "11"},
		{name: "mnc_011", plmn: []byte{0x64, 0x00, 0x11}, wantMcc: "460", wantMnc: "011"},
		{name: "mnc_105", plmn: []byte{0x31, 0x10, 0x50}, wantMcc: "130", wantMnc: "105"},
		{name: "mnc_10", plmn: []byte{0x00, 0xf0, 0x01}, wantMcc: "000", wantMnc: "10"},
		{name: "mnc_51", plmn: []byte{0x31, 0xf0, 0x15}, wantMcc: "130", wantMnc: "51"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := NgapConv.PlmnIdToModels(ngap.PLMNIdentity(tc.plmn))
			require.Equal(t, tc.wantMcc, got.Mcc)
			require.Equal(t, tc.wantMnc, got.Mnc)
		})
	}
}

func TestPlmnIdToModelsInvalid(t *testing.T) {
	got := NgapConv.PlmnIdToModels(ngap.PLMNIdentity{0x64, 0xf0})
	require.Equal(t, models.PlmnId{}, got)
}

func TestPlmnIdRoundTrip(t *testing.T) {
	for _, m := range []models.PlmnId{
		{Mcc: "460", Mnc: "00"},
		{Mcc: "460", Mnc: "11"},
		{Mcc: "460", Mnc: "011"},
		{Mcc: "310", Mnc: "150"},
	} {
		plmn := NgapConv.PlmnIdToNgap(m)
		require.Equal(t, 3, len(plmn))
		back := NgapConv.PlmnIdToModels(plmn)
		require.Equal(t, m, back)
	}
}
