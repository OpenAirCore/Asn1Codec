package ngaputils

import (
	"encoding/hex"
	"strings"

	"codeup.aliyun.com/radionxt/Asn1Codec/gen/go/ngap"
	"codeup.aliyun.com/radionxt/Asn1Codec/runtime/goruntime"
	"codeup.aliyun.com/radionxt/Asn1Codec/utils/go/ngaputils/models"
)

// TraceDataToNgap 将模型 TraceData 与 Trace Recording Session Reference(trsr,
// 4 个 hex 字符)编码为 NGAP TraceActivation。
//
// NG-RAN Trace ID(8 字节) = Trace Reference(6 字节, 左起为 3 字节 PLMN + 3 字节
// Trace ID) + Trace Recording Session Reference(2 字节)。
// TraceRef 模型格式为 "MCCMNC-<traceId hex>", 例如 "46000-001122"。
func (ngapConv) TraceDataToNgap(traceData models.TraceData, trsr string) ngap.TraceActivation {
	var traceActivation ngap.TraceActivation

	if len(trsr) != 4 {
		goruntime.Log.Warnf("Trace Recording Session Reference %q should be 2 octets", trsr)
		return traceActivation
	}

	// NG-RAN Trace ID(左 6 字节 Trace Reference + 后 2 字节 Trace Recording Session Reference)
	subStringSlice := strings.Split(traceData.TraceRef, "-")
	if len(subStringSlice) != 2 {
		goruntime.Log.Warnf("TraceRef %q format is not correct", traceData.TraceRef)
		return traceActivation
	}
	if len(subStringSlice[0]) < 5 || len(subStringSlice[0]) > 6 {
		goruntime.Log.Warnf("TraceRef %q: mcc+mnc part length is not 5 or 6", traceData.TraceRef)
		return traceActivation
	}

	plmnID := models.PlmnId{}
	plmnID.Mcc = subStringSlice[0][:3]
	plmnID.Mnc = subStringSlice[0][3:]
	var traceID []byte
	if traceIDTmp, err := hex.DecodeString(subStringSlice[1]); err != nil {
		goruntime.Log.Warnf("decode trace id %q failed: %+v", subStringSlice[1], err)
	} else {
		traceID = traceIDTmp
	}

	tmp := NgapConv.PlmnIdToNgap(plmnID)
	traceReference := append([]byte(tmp), traceID...)
	var trsrNgap []byte
	if trsrNgapTmp, err := hex.DecodeString(trsr); err != nil {
		goruntime.Log.Warnf("decode trsr %q failed: %+v", trsr, err)
	} else {
		trsrNgap = trsrNgapTmp
	}

	nGRANTraceID := append(traceReference, trsrNgap...)
	traceActivation.NGRANTraceID = ngap.NGRANTraceID(nGRANTraceID)

	// Interfaces To Trace
	var interfacesToTrace []byte
	if interfacesToTraceTmp, err := hex.DecodeString(traceData.InterfaceList); err != nil {
		goruntime.Log.Warnf("decode interface list %q failed: %+v", traceData.InterfaceList, err)
	} else {
		interfacesToTrace = interfacesToTraceTmp
	}
	traceActivation.InterfacesToTrace = ngap.InterfacesToTrace(goruntime.BitString{
		Data:   interfacesToTrace,
		BitLen: 8,
	})

	// Trace Collection Entity IP Address
	traceActivation.TraceCollectionEntityIPAddress = NgapConv.IPAddressToNgap(
		traceData.CollectionEntityIpv4Addr, traceData.CollectionEntityIpv6Addr)

	// Trace Depth
	switch traceData.TraceDepth {
	case models.TraceDepth_MINIMUM:
		traceActivation.TraceDepth = ngap.TraceDepthMinimum
	case models.TraceDepth_MEDIUM:
		traceActivation.TraceDepth = ngap.TraceDepthMedium
	case models.TraceDepth_MAXIMUM:
		traceActivation.TraceDepth = ngap.TraceDepthMaximum
	case models.TraceDepth_MINIMUM_WO_VENDOR_EXTENSION:
		traceActivation.TraceDepth = ngap.TraceDepthMinimumWithoutVendorSpecificExtension
	case models.TraceDepth_MEDIUM_WO_VENDOR_EXTENSION:
		traceActivation.TraceDepth = ngap.TraceDepthMediumWithoutVendorSpecificExtension
	case models.TraceDepth_MAXIMUM_WO_VENDOR_EXTENSION:
		traceActivation.TraceDepth = ngap.TraceDepthMaximumWithoutVendorSpecificExtension
	}

	return traceActivation
}

// TraceDataToModels 将 NGAP TraceActivation 转换回模型 TraceData(不含 trsr,
// 因为模型中没有对应字段; TraceRecordingSessionReference 由调用方另行携带)。
func (ngapConv) TraceDataToModels(traceActivation ngap.TraceActivation) (traceData models.TraceData) {
	// NG-RAN Trace ID: 3 字节 PLMN + 3 字节 Trace ID + 2 字节 TRSR
	if len(traceActivation.NGRANTraceID) >= 6 {
		plmnID := NgapConv.PlmnIdToModels(ngap.PLMNIdentity(traceActivation.NGRANTraceID[:3]))
		traceID := hex.EncodeToString(traceActivation.NGRANTraceID[3:6])
		traceData.TraceRef = plmnID.Mcc + plmnID.Mnc + "-" + traceID
	}

	if traceActivation.InterfacesToTrace.BitLen >= 8 && len(traceActivation.InterfacesToTrace.Data) > 0 {
		traceData.InterfaceList = hex.EncodeToString(traceActivation.InterfacesToTrace.Data[:1])
	}

	traceData.CollectionEntityIpv4Addr, traceData.CollectionEntityIpv6Addr =
		NgapConv.IPAddressToString(traceActivation.TraceCollectionEntityIPAddress)

	switch traceActivation.TraceDepth {
	case ngap.TraceDepthMinimum:
		traceData.TraceDepth = models.TraceDepth_MINIMUM
	case ngap.TraceDepthMedium:
		traceData.TraceDepth = models.TraceDepth_MEDIUM
	case ngap.TraceDepthMaximum:
		traceData.TraceDepth = models.TraceDepth_MAXIMUM
	case ngap.TraceDepthMinimumWithoutVendorSpecificExtension:
		traceData.TraceDepth = models.TraceDepth_MINIMUM_WO_VENDOR_EXTENSION
	case ngap.TraceDepthMediumWithoutVendorSpecificExtension:
		traceData.TraceDepth = models.TraceDepth_MEDIUM_WO_VENDOR_EXTENSION
	case ngap.TraceDepthMaximumWithoutVendorSpecificExtension:
		traceData.TraceDepth = models.TraceDepth_MAXIMUM_WO_VENDOR_EXTENSION
	}

	return
}
