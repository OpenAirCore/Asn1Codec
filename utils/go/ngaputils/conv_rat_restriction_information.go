package ngaputils

import (
	"codeup.aliyun.com/radionxt/Asn1Codec/gen/go/ngap"
	"codeup.aliyun.com/radionxt/Asn1Codec/runtime/goruntime"
	"codeup.aliyun.com/radionxt/Asn1Codec/utils/go/ngaputils/models"
)

// RATRestrictionInformationToNgap 将模型 RatType 编码为 NGAP RATRestrictionInformation
// (TS 38.413 9.3.1.85)。目前仅支持 EUTRA 与 NR(对应比特 8 与比特 7)。
func (ngapConv) RATRestrictionInformationToNgap(ratType models.RatType) (ratResInfo ngap.RATRestrictionInformation) {
	switch ratType {
	case models.RatType_EUTRA:
		ratResInfo = ngap.RATRestrictionInformation(goruntime.BitString{
			Data:   []byte{0x80},
			BitLen: 8,
		})
	case models.RatType_NR:
		ratResInfo = ngap.RATRestrictionInformation(goruntime.BitString{
			Data:   []byte{0x40},
			BitLen: 8,
		})
	}
	return
}
