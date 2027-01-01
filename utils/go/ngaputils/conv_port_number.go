package ngaputils

import (
	"encoding/binary"

	"codeup.aliyun.com/radionxt/Asn1Codec/gen/go/ngap"
	"codeup.aliyun.com/radionxt/Asn1Codec/runtime/goruntime"
)

// PortNumberToInt 将 NGAP PortNumber(2 字节大端)转换为 int32。
func (ngapConv) PortNumberToInt(port ngap.PortNumber) (portInt32 int32) {
	if len(port) != 2 {
		goruntime.Log.Warnf("PortNumberToInt: port length %d is not 2", len(port))
		return 0
	}
	portInt32 = int32(binary.BigEndian.Uint16(port))
	return
}

// PortNumberToNgap 将 int32 端口号编码为 NGAP PortNumber(2 字节大端)。
func (ngapConv) PortNumberToNgap(portInt32 int32) (port ngap.PortNumber) {
	port = make(ngap.PortNumber, 2)
	binary.BigEndian.PutUint16(port, uint16(portInt32))
	return
}
