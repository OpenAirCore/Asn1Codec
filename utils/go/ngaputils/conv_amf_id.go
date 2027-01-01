package ngaputils

import (
	"encoding/hex"

	"codeup.aliyun.com/radionxt/Asn1Codec/runtime/goruntime"
)

// AmfIdToNgap 将 AMF ID 的十六进制字符串形式(6 个 hex 字符, 共 24 比特,
// 依次为 Region 8 比特 / Set 10 比特 / Pointer 6 比特)拆分为三个比特串。
func (ngapConv) AmfIdToNgap(amfId string) (regionId, setId, ptrId goruntime.BitString) {
	if len(amfId) < 5 {
		goruntime.Log.Warnf("AmfIdToNgap: amfId %q length %d is too short", amfId, len(amfId))
		return
	}
	regionId = NgapConv.HexToBitString(amfId[:2], 8)
	setId = NgapConv.HexToBitString(amfId[2:5], 10)
	tmpByte, err := hex.DecodeString(amfId[4:])
	if err != nil {
		goruntime.Log.Warnf("AmfIdToNgap: decode amfId %q failed: %+v", amfId, err)
		return
	}
	ptrId.Data = getBitString(tmpByte, 2, 6)
	ptrId.BitLen = 6
	return
}

// AmfIdToModels 将 Region/Set/Pointer 三个比特串拼接回 AMF ID 的
// 十六进制字符串形式(Region 2 字符 + Set 3 字符 + Pointer 1 字符)。
func (ngapConv) AmfIdToModels(regionId, setId, ptrId goruntime.BitString) (amfId string) {
	if len(regionId.Data) < 1 || len(setId.Data) < 2 || len(ptrId.Data) < 1 {
		goruntime.Log.Warnf("AmfIdToModels: region/set/pointer bit strings are too short")
		return
	}
	regionHex := NgapConv.BitStringToHex(&regionId)
	// setId 的第 10 个比特与 ptrId 的第 1 个比特同处一个字节:
	// set 占用其高 2 位, pointer(6 比特, 左对齐)右移 2 位后占用低 6 位。
	tmpByte := []byte{setId.Data[0], (setId.Data[1] & 0xc0) | (ptrId.Data[0] >> 2)}
	restHex := hex.EncodeToString(tmpByte)
	amfId = regionHex + restHex
	return
}

// getBitString 从 data 的 startBit 位(bit0 为最高位)开始连续取出 bitLen 个比特,
// 结果重新左对齐到字节最高位, 语义与 aper.GetBitString 一致。
func getBitString(data []byte, startBit, bitLen int64) []byte {
	byteLen := (bitLen + 7) / 8
	out := make([]byte, byteLen)
	for i := int64(0); i < bitLen; i++ {
		if ((data[(startBit+i)/8] >> uint(7-(startBit+i)%8)) & 1) == 1 {
			out[i/8] |= 1 << uint(7-i%8)
		}
	}
	return out
}
