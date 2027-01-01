package ngaputils

import (
	"strconv"
	"strings"

	"codeup.aliyun.com/radionxt/Asn1Codec/runtime/goruntime"
)

// UEAmbrToInt64 将 UE-AMBR 的字符串形式(如 "1 Gbps")转换为 int64 比特率(bps)。
// 无法解析时返回 0 并记录告警。
func (ngapConv) UEAmbrToInt64(modelAmbr string) int64 {
	tok := strings.Split(modelAmbr, " ")
	if len(tok) != 2 {
		goruntime.Log.Warnf("parse AMBR %q failed: want format like \"100 Mbps\"", modelAmbr)
		return 0
	}
	ambr, err := strconv.ParseFloat(tok[0], 64)
	if err != nil {
		goruntime.Log.Warnf("parse AMBR %q failed %+v", modelAmbr, err)
		return 0
	}
	return int64(ambr * getBitRateUnit(tok[1]))
}

// getBitRateUnit 返回速率单位对应的乘数, 未知单位按 1.0 处理。
func getBitRateUnit(unit string) float64 {
	switch unit {
	case "bps":
		return 1.0
	case "Kbps":
		return 1000.0
	case "Mbps":
		return 1000000.0
	case "Gbps":
		return 1000000000.0
	case "Tbps":
		return 1000000000000.0
	}
	return 1.0
}
