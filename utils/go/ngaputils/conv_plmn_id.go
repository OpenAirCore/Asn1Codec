package ngaputils

import (
	"encoding/hex"
	"strings"

	"codeup.aliyun.com/radionxt/Asn1Codec/gen/go/ngap"
	"codeup.aliyun.com/radionxt/Asn1Codec/runtime/goruntime"
	"codeup.aliyun.com/radionxt/Asn1Codec/utils/go/ngaputils/models"
)

// PlmnIdToModels 将 NGAP PLMNIdentity(3 字节 BCD 编码)转换为模型 PlmnId。
// BCD 编码规则: 字节内低半字节在前; MNC 为 2 位时第三个半字节为 0xF。
func (ngapConv) PlmnIdToModels(ngapPlmnId ngap.PLMNIdentity) (modelsPlmnid models.PlmnId) {
	if len(ngapPlmnId) != 3 {
		goruntime.Log.Warnf("PlmnIdToModels: plmn identity length %d is not 3", len(ngapPlmnId))
		return
	}
	hexString := strings.Split(hex.EncodeToString(ngapPlmnId), "")
	modelsPlmnid.Mcc = hexString[1] + hexString[0] + hexString[3]
	if hexString[2] == "f" {
		modelsPlmnid.Mnc = hexString[5] + hexString[4]
	} else {
		modelsPlmnid.Mnc = hexString[2] + hexString[5] + hexString[4]
	}
	return
}

// PlmnIdToNgap 将模型 PlmnId 编码为 NGAP PLMNIdentity(3 字节 BCD)。
func (ngapConv) PlmnIdToNgap(modelsPlmnid models.PlmnId) ngap.PLMNIdentity {
	mcc := strings.Split(modelsPlmnid.Mcc, "")
	mnc := strings.Split(modelsPlmnid.Mnc, "")
	if len(mcc) != 3 || (len(mnc) != 2 && len(mnc) != 3) {
		goruntime.Log.Warnf("PlmnIdToNgap: invalid mcc/mnc %q/%q", modelsPlmnid.Mcc, modelsPlmnid.Mnc)
		return nil
	}

	var hexString string
	if len(modelsPlmnid.Mnc) == 2 {
		hexString = mcc[1] + mcc[0] + "f" + mcc[2] + mnc[1] + mnc[0]
	} else {
		hexString = mcc[1] + mcc[0] + mnc[0] + mcc[2] + mnc[2] + mnc[1]
	}

	if plmnId, err := hex.DecodeString(hexString); err != nil {
		goruntime.Log.Warnf("decode plmn %q failed: %+v", hexString, err)
	} else {
		return plmnId
	}
	return nil
}
