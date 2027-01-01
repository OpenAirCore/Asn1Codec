package ngaputils

import (
	"encoding/hex"
	"fmt"

	"codeup.aliyun.com/radionxt/Asn1Codec/runtime/goruntime"
)

// BitStringToHex 将比特串转换为十六进制字符串, 只保留有效比特位对应的字符,
// 末尾因字节对齐引入的 padding 比特不参与显示。
func (ngapConv) BitStringToHex(bitString *goruntime.BitString) (hexString string) {
	hexString = hex.EncodeToString(bitString.Data)
	hexLen := (bitString.BitLen + 3) / 4
	hexString = hexString[:hexLen]
	return
}

// GnbIDBitStringToHex 将 GNB ID 比特串转换为十六进制字符串。
// GNB ID 的比特长度不一定是 4 的整数倍(22..32), 显示时去掉字节对齐带来的
// 高位 padding 比特, 与 ngapConvert.GnbIDBitStringToHex 行为保持一致。
func (ngapConv) GnbIDBitStringToHex(bitString *goruntime.BitString) (hexString string) {
	padLen := (8 - (bitString.BitLen % 8)) % 8
	var num uint64 = 0
	for i := 0; i < len(bitString.Data); i++ {
		num = num << 8
		num |= uint64(bitString.Data[i])
	}
	num = num >> padLen
	hexString = fmt.Sprintf("%016x", num)
	hexLen := (bitString.BitLen + 3) / 4
	hexString = hexString[(16 - hexLen):]
	return
}

// HexToBitString 将十六进制字符串解析为指定比特长度的比特串。
// 解析结果按字节最高位对齐, 超出 bitLength 的低位 padding 比特会被清零。
func (ngapConv) HexToBitString(hexString string, bitLength int) (bitString goruntime.BitString) {
	hexLen := len(hexString)
	if hexLen != (bitLength+3)/4 {
		goruntime.Log.Warnf("hexLen[%d] doesn't match bitLength[%d]", hexLen, bitLength)
		return
	}
	if hexLen%2 == 1 {
		hexString += "0"
	}
	if byteTmp, err := hex.DecodeString(hexString); err != nil {
		goruntime.Log.Warnf("decode byteString %q failed: %+v", hexString, err)
	} else {
		bitString.Data = byteTmp
	}
	bitString.BitLen = int64(bitLength)
	mask := byte(0xff)
	mask = mask << uint(8-bitLength%8)
	if mask != 0 && len(bitString.Data) > 0 {
		bitString.Data[len(bitString.Data)-1] &= mask
	}
	return
}

// ByteToBitString 将字节数组按指定比特长度包装为比特串。
func (ngapConv) ByteToBitString(byteArray []byte, bitLength int) (bitString goruntime.BitString) {
	byteLen := (bitLength + 7) / 8
	if byteLen > len(byteArray) {
		goruntime.Log.Warnf("bitLength[%d] is beyond byteArray size[%d]", bitLength, len(byteArray))
		return
	}
	bitString.Data = byteArray
	bitString.BitLen = int64(bitLength)
	return
}
