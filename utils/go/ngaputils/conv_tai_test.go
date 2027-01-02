package ngaputils

import (
	"testing"

	"codeup.aliyun.com/radionxt/Asn1Codec/gen/go/ngap"
	"codeup.aliyun.com/radionxt/Asn1Codec/utils/go/ngaputils/models"
	"github.com/stretchr/testify/require"
)

func TestTaiToNgap(t *testing.T) {
	tai := models.Tai{PlmnId: &models.PlmnId{Mcc: "460", Mnc: "00"}, Tac: "a1b2c3"}
	got := NgapConv.TaiToNgap(tai)

	require.Equal(t, ngap.PLMNIdentity{0x64, 0xf0, 0x00}, got.PLMNIdentity)
	require.Equal(t, ngap.TAC{0xa1, 0xb2, 0xc3}, got.TAC)
}

func TestTaiToModels(t *testing.T) {
	tai := ngap.TAI{
		PLMNIdentity: ngap.PLMNIdentity{0x64, 0xf0, 0x00},
		TAC:          ngap.TAC{0xa1, 0xb2, 0xc3},
	}
	got := NgapConv.TaiToModels(tai)

	require.NotNil(t, got.PlmnId)
	require.Equal(t, "460", got.PlmnId.Mcc)
	require.Equal(t, "00", got.PlmnId.Mnc)
	require.Equal(t, "a1b2c3", got.Tac)
}

func TestTaiRoundTrip(t *testing.T) {
	tai := models.Tai{PlmnId: &models.PlmnId{Mcc: "460", Mnc: "00"}, Tac: "a1b2c3"}
	ngapTai := NgapConv.TaiToNgap(tai)
	back := NgapConv.TaiToModels(ngapTai)
	require.Equal(t, tai, back)
}

func TestTaiToNgapNilPlmn(t *testing.T) {
	// PlmnId 为空时保持 PLMNIdentity 缺省, 不 panic
	got := NgapConv.TaiToNgap(models.Tai{Tac: "a1b2c3"})
	require.Nil(t, got.PLMNIdentity)
	require.Equal(t, ngap.TAC{0xa1, 0xb2, 0xc3}, got.TAC)
}
