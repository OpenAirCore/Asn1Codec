package ngaputils

import (
	"codeup.aliyun.com/radionxt/Asn1Codec/gen/go/ngap"
	"codeup.aliyun.com/radionxt/Asn1Codec/runtime/goruntime"
	"codeup.aliyun.com/radionxt/Asn1Codec/utils/go/ngaputils/models"
)

// RanIdToModels 将 NGAP GlobalRANNodeID 转换为模型 GlobalRanNodeId,
// 支持 GlobalGNB_ID / GlobalNgENB_ID / GlobalN3IWF_ID 三种 CHOICE。
func (ngapConv) RanIdToModels(ranNodeId ngap.GlobalRANNodeID) (ranId models.GlobalRanNodeId) {
	switch ranNodeId.Present {
	case ngap.GlobalRANNodeIDPresentGlobalGNB_ID:
		ranId.GNbId = new(models.GNbId)
		gnbId := ranId.GNbId
		ngapGnbId := ranNodeId.GlobalGNB_ID
		if ngapGnbId == nil {
			goruntime.Log.Warnf("RanIdToModels: GlobalGNB_ID choice is nil")
			return
		}
		plmnid := NgapConv.PlmnIdToModels(ngapGnbId.PLMNIdentity)
		ranId.PlmnId = &plmnid
		if ngapGnbId.GNB_ID.Present == ngap.GNB_IDPresentGNB_ID {
			choiceGnbId := ngapGnbId.GNB_ID.GNB_ID
			if choiceGnbId != nil {
				gnbId.BitLength = int32(choiceGnbId.BitLen)
				gnbId.GNBValue = NgapConv.GnbIDBitStringToHex(choiceGnbId)
			}
		}
	case ngap.GlobalRANNodeIDPresentGlobalNgENB_ID:
		ngapNgENBID := ranNodeId.GlobalNgENB_ID
		if ngapNgENBID == nil {
			goruntime.Log.Warnf("RanIdToModels: GlobalNgENB_ID choice is nil")
			return
		}
		plmnid := NgapConv.PlmnIdToModels(ngapNgENBID.PLMNIdentity)
		ranId.PlmnId = &plmnid
		if ngapNgENBID.NgENB_ID.Present == ngap.NgENB_IDPresentMacroNgENB_ID {
			macroNgENBID := ngapNgENBID.NgENB_ID.MacroNgENB_ID
			if macroNgENBID != nil {
				ranId.NgeNbId = "MacroNGeNB-" + NgapConv.BitStringToHex(macroNgENBID)
			}
		} else if ngapNgENBID.NgENB_ID.Present == ngap.NgENB_IDPresentShortMacroNgENB_ID {
			shortMacroNgENBID := ngapNgENBID.NgENB_ID.ShortMacroNgENB_ID
			if shortMacroNgENBID != nil {
				ranId.NgeNbId = "SMacroNGeNB-" + NgapConv.BitStringToHex(shortMacroNgENBID)
			}
		} else if ngapNgENBID.NgENB_ID.Present == ngap.NgENB_IDPresentLongMacroNgENB_ID {
			longMacroNgENBID := ngapNgENBID.NgENB_ID.LongMacroNgENB_ID
			if longMacroNgENBID != nil {
				ranId.NgeNbId = "LMacroNGeNB-" + NgapConv.BitStringToHex(longMacroNgENBID)
			}
		}

	case ngap.GlobalRANNodeIDPresentGlobalN3IWF_ID:
		ngapN3IWFID := ranNodeId.GlobalN3IWF_ID
		if ngapN3IWFID == nil {
			goruntime.Log.Warnf("RanIdToModels: GlobalN3IWF_ID choice is nil")
			return
		}
		plmnid := NgapConv.PlmnIdToModels(ngapN3IWFID.PLMNIdentity)
		ranId.PlmnId = &plmnid
		if ngapN3IWFID.N3IWF_ID.Present == ngap.N3IWF_IDPresentN3IWF_ID {
			choiceN3IWFID := ngapN3IWFID.N3IWF_ID.N3IWF_ID
			if choiceN3IWFID != nil {
				ranId.N3IwfId = NgapConv.BitStringToHex(choiceN3IWFID)
			}
		}
	}

	return
}

// RanIDToNgap 将模型 GlobalRanNodeId 编码为 NGAP GlobalRANNodeID,
// 根据模型里填充的字段自动选择 gNB / ng-eNB / N3IWF 分支。
func (ngapConv) RanIDToNgap(modelsRanNodeId models.GlobalRanNodeId) ngap.GlobalRANNodeID {
	var ngapRanNodeId ngap.GlobalRANNodeID

	if modelsRanNodeId.GNbId != nil && modelsRanNodeId.GNbId.BitLength != 0 {
		if modelsRanNodeId.PlmnId == nil {
			goruntime.Log.Warnf("RanIDToNgap: PlmnId is nil for gNB")
			return ngapRanNodeId
		}
		ngapRanNodeId.Present = ngap.GlobalRANNodeIDPresentGlobalGNB_ID
		ngapRanNodeId.GlobalGNB_ID = new(ngap.GlobalGNB_ID)
		globalGNBID := ngapRanNodeId.GlobalGNB_ID

		globalGNBID.PLMNIdentity = NgapConv.PlmnIdToNgap(*modelsRanNodeId.PlmnId)
		globalGNBID.GNB_ID.Present = ngap.GNB_IDPresentGNB_ID
		gnbIDBitString := NgapConv.HexToBitString(modelsRanNodeId.GNbId.GNBValue, int(modelsRanNodeId.GNbId.BitLength))
		globalGNBID.GNB_ID.GNB_ID = &gnbIDBitString

	} else if modelsRanNodeId.NgeNbId != "" {
		if modelsRanNodeId.PlmnId == nil {
			goruntime.Log.Warnf("RanIDToNgap: PlmnId is nil for ng-eNB")
			return ngapRanNodeId
		}
		ngapRanNodeId.Present = ngap.GlobalRANNodeIDPresentGlobalNgENB_ID
		ngapRanNodeId.GlobalNgENB_ID = new(ngap.GlobalNgENB_ID)
		globalNgENBID := ngapRanNodeId.GlobalNgENB_ID

		globalNgENBID.PLMNIdentity = NgapConv.PlmnIdToNgap(*modelsRanNodeId.PlmnId)
		ngENBID := &globalNgENBID.NgENB_ID
		if len(modelsRanNodeId.NgeNbId) >= 11 && modelsRanNodeId.NgeNbId[:11] == "MacroNGeNB-" {
			ngENBID.Present = ngap.NgENB_IDPresentMacroNgENB_ID
			macroNgENBID := NgapConv.HexToBitString(modelsRanNodeId.NgeNbId[11:], 18)
			ngENBID.MacroNgENB_ID = &macroNgENBID
		} else if len(modelsRanNodeId.NgeNbId) >= 12 && modelsRanNodeId.NgeNbId[:12] == "SMacroNGeNB-" {
			ngENBID.Present = ngap.NgENB_IDPresentShortMacroNgENB_ID
			shortMacroNgENBID := NgapConv.HexToBitString(modelsRanNodeId.NgeNbId[12:], 20)
			ngENBID.ShortMacroNgENB_ID = &shortMacroNgENBID
		} else if len(modelsRanNodeId.NgeNbId) >= 12 && modelsRanNodeId.NgeNbId[:12] == "LMacroNGeNB-" {
			ngENBID.Present = ngap.NgENB_IDPresentLongMacroNgENB_ID
			longMacroNgENBID := NgapConv.HexToBitString(modelsRanNodeId.NgeNbId[12:], 21)
			ngENBID.LongMacroNgENB_ID = &longMacroNgENBID
		}
	} else if modelsRanNodeId.N3IwfId != "" {
		if modelsRanNodeId.PlmnId == nil {
			goruntime.Log.Warnf("RanIDToNgap: PlmnId is nil for N3IWF")
			return ngapRanNodeId
		}
		ngapRanNodeId.Present = ngap.GlobalRANNodeIDPresentGlobalN3IWF_ID
		ngapRanNodeId.GlobalN3IWF_ID = new(ngap.GlobalN3IWF_ID)
		globalN3IWFID := ngapRanNodeId.GlobalN3IWF_ID

		globalN3IWFID.PLMNIdentity = NgapConv.PlmnIdToNgap(*modelsRanNodeId.PlmnId)
		globalN3IWFID.N3IWF_ID.Present = ngap.N3IWF_IDPresentN3IWF_ID
		n3iwfIDBitString := NgapConv.HexToBitString(modelsRanNodeId.N3IwfId, len(modelsRanNodeId.N3IwfId)*4)
		globalN3IWFID.N3IWF_ID.N3IWF_ID = &n3iwfIDBitString
	}

	return ngapRanNodeId
}
