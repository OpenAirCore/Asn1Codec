package ngaputils

import (
	"codeup.aliyun.com/radionxt/Asn1Codec/gen/go/ngap"
	"codeup.aliyun.com/radionxt/Asn1Codec/runtime/goruntime"
	"codeup.aliyun.com/radionxt/Asn1Codec/utils/go/ngaputils/models"
)

// AllowedNssaiToNgap 将模型 AllowedSnssai 列表转换为 NGAP AllowedNSSAI。
func (ngapConv) AllowedNssaiToNgap(allowedNssaiModels []models.AllowedSnssai) (allowedNssaiNgap ngap.AllowedNSSAI) {
	for i := range allowedNssaiModels {
		if allowedNssaiModels[i].AllowedSnssai == nil {
			goruntime.Log.Warnf("AllowedNssaiToNgap: skip nil AllowedSnssai at index %d", i)
			continue
		}
		item := ngap.AllowedNSSAI_Item{
			S_NSSAI: NgapConv.SNssaiToNgap(*allowedNssaiModels[i].AllowedSnssai),
		}
		allowedNssaiNgap = append(allowedNssaiNgap, item)
	}
	return
}

// AllowedNssaiToModels 将 NGAP AllowedNSSAI 转换为模型 AllowedSnssai 列表。
func (ngapConv) AllowedNssaiToModels(allowedNssaiNgap ngap.AllowedNSSAI) (allowedNssaiModels []models.AllowedSnssai) {
	for i := range allowedNssaiNgap {
		snssai := NgapConv.SNssaiToModels(allowedNssaiNgap[i].S_NSSAI)
		allowedSnssai := models.AllowedSnssai{
			AllowedSnssai: &snssai,
		}
		allowedNssaiModels = append(allowedNssaiModels, allowedSnssai)
	}
	return
}
