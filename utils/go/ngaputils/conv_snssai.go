package ngaputils

import (
	"encoding/hex"

	"codeup.aliyun.com/radionxt/Asn1Codec/gen/go/ngap"
	"codeup.aliyun.com/radionxt/Asn1Codec/runtime/goruntime"
	"codeup.aliyun.com/radionxt/Asn1Codec/utils/go/ngaputils/models"
)

// SNssaiToModels 将 NGAP S-NSSAI 转换为模型 Snssai(SST 取 1 字节十进制值, SD 为 hex 字符串)。
func (ngapConv) SNssaiToModels(ngapSnssai ngap.S_NSSAI) (modelsSnssai models.Snssai) {
	if len(ngapSnssai.SST) > 0 {
		modelsSnssai.Sst = int32(ngapSnssai.SST[0])
	}
	if ngapSnssai.SDPresent {
		modelsSnssai.Sd = hex.EncodeToString(ngapSnssai.SD)
	}
	return
}

// SNssaiToNgap 将模型 Snssai 编码为 NGAP S-NSSAI; Sd 为空时 SD 字段不出现。
func (ngapConv) SNssaiToNgap(modelsSnssai models.Snssai) ngap.S_NSSAI {
	var ngapSnssai ngap.S_NSSAI
	ngapSnssai.SST = ngap.SST{byte(modelsSnssai.Sst)}

	if modelsSnssai.Sd != "" {
		if sdTmp, err := hex.DecodeString(modelsSnssai.Sd); err != nil {
			goruntime.Log.Warnf("decode snssai.sd %q failed: %+v", modelsSnssai.Sd, err)
		} else {
			ngapSnssai.SD = sdTmp
			ngapSnssai.SDPresent = true
		}
	}
	return ngapSnssai
}
