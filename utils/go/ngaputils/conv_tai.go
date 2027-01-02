package ngaputils

import (
	"encoding/hex"

	"github.com/OpenAirCore/Asn1Codec/gen/go/ngap"
	"github.com/OpenAirCore/Asn1Codec/runtime/goruntime"
	"github.com/OpenAirCore/Asn1Codec/utils/go/ngaputils/models"
)

// TaiToModels 将 NGAP TAI 转换为模型 Tai。
func (ngapConv) TaiToModels(tai ngap.TAI) (modelsTai models.Tai) {
	plmnID := NgapConv.PlmnIdToModels(tai.PLMNIdentity)
	modelsTai.PlmnId = &plmnID
	modelsTai.Tac = hex.EncodeToString(tai.TAC)
	return
}

// TaiToNgap 将模型 Tai 编码为 NGAP TAI。
func (ngapConv) TaiToNgap(tai models.Tai) (ngapTai ngap.TAI) {
	if tai.PlmnId != nil {
		ngapTai.PLMNIdentity = NgapConv.PlmnIdToNgap(*tai.PlmnId)
	}
	if tac, err := hex.DecodeString(tai.Tac); err != nil {
		goruntime.Log.Warnf("decode TAC %q failed: %+v", tai.Tac, err)
	} else {
		ngapTai.TAC = tac
	}
	return
}
