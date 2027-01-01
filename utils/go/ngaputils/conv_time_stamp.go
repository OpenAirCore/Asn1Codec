package ngaputils

import (
	"encoding/binary"

	"codeup.aliyun.com/radionxt/Asn1Codec/gen/go/ngap"
	"codeup.aliyun.com/radionxt/Asn1Codec/runtime/goruntime"
)

// TimeStampToInt32 将 NGAP TimeStamp(4 字节大端无符号整数)转换为 int32。
func (ngapConv) TimeStampToInt32(timeStampNgap ngap.TimeStamp) (timeStamp int32) {
	if len(timeStampNgap) != 4 {
		goruntime.Log.Warnf("TimeStampToInt32: the size of octet string is %d, want 4", len(timeStampNgap))
		return 0
	}
	timeStamp = int32(binary.BigEndian.Uint32(timeStampNgap))
	return
}

// TimeStampToNgap 将 int32 时间戳转换为 NGAP TimeStamp(4 字节大端)。
func (ngapConv) TimeStampToNgap(timeStamp int32) (timeStampNgap ngap.TimeStamp) {
	timeStampNgap = make(ngap.TimeStamp, 4)
	binary.BigEndian.PutUint32(timeStampNgap, uint32(timeStamp))
	return
}
