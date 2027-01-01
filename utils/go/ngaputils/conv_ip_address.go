package ngaputils

import (
	"net"

	"codeup.aliyun.com/radionxt/Asn1Codec/gen/go/ngap"
	"codeup.aliyun.com/radionxt/Asn1Codec/runtime/goruntime"
)

// IPAddressToString 将 NGAP TransportLayerAddress 拆分为 ipv4/ipv6 地址字符串。
// 按 TS 38.414 的约定: 32 比特为 ipv4, 128 比特为 ipv6,
// 160 比特时前 32 比特为 ipv4、后 128 比特为 ipv6。
func (ngapConv) IPAddressToString(ipAddr ngap.TransportLayerAddress) (ipv4Addr, ipv6Addr string) {
	switch ipAddr.BitLen {
	case 32: // ipv4
		if len(ipAddr.Data) < 4 {
			goruntime.Log.Warnf("IPAddressToString: ipv4 bit string data too short")
			return
		}
		netIP := net.IPv4(ipAddr.Data[0], ipAddr.Data[1], ipAddr.Data[2], ipAddr.Data[3])
		ipv4Addr = netIP.String()
	case 128: // ipv6
		if len(ipAddr.Data) < 16 {
			goruntime.Log.Warnf("IPAddressToString: ipv6 bit string data too short")
			return
		}
		netIP := net.IP(ipAddr.Data[:16])
		ipv6Addr = netIP.String()
	case 160: // ipv4 + ipv6, ipv4 在前 32 比特
		if len(ipAddr.Data) < 20 {
			goruntime.Log.Warnf("IPAddressToString: combined bit string data too short")
			return
		}
		netIPv4 := net.IPv4(ipAddr.Data[0], ipAddr.Data[1], ipAddr.Data[2], ipAddr.Data[3])
		netIPv6 := net.IP(ipAddr.Data[4:20])
		ipv4Addr = netIPv4.String()
		ipv6Addr = netIPv6.String()
	}
	return
}

// IPAddressToNgap 将 ipv4/ipv6 地址字符串编码为 NGAP TransportLayerAddress:
// 只有 ipv4 → 32 比特; 只有 ipv6 → 128 比特; 两者都有 → 160 比特(ipv4 在前)。
func (ngapConv) IPAddressToNgap(ipv4Addr, ipv6Addr string) ngap.TransportLayerAddress {
	var ipAddr ngap.TransportLayerAddress

	if ipv4Addr == "" && ipv6Addr == "" {
		goruntime.Log.Warnf("IPAddressToNgap: both ipv4 & ipv6 are empty strings")
		return ipAddr
	}

	if ipv4Addr != "" && ipv6Addr != "" { // ipv4 + ipv6
		ipv4NetIP := net.ParseIP(ipv4Addr).To4()
		ipv6NetIP := net.ParseIP(ipv6Addr).To16()
		if ipv4NetIP == nil || ipv6NetIP == nil {
			goruntime.Log.Warnf("IPAddressToNgap: invalid ipv4 %q or ipv6 %q", ipv4Addr, ipv6Addr)
			return ipAddr
		}

		ipBytes := []byte{ipv4NetIP[0], ipv4NetIP[1], ipv4NetIP[2], ipv4NetIP[3]}
		ipBytes = append(ipBytes, ipv6NetIP...)

		ipAddr = ngap.TransportLayerAddress(goruntime.BitString{
			Data:   ipBytes,
			BitLen: 160,
		})
	} else if ipv4Addr != "" { // ipv4
		ipv4NetIP := net.ParseIP(ipv4Addr).To4()
		if ipv4NetIP == nil {
			goruntime.Log.Warnf("IPAddressToNgap: invalid ipv4 %q", ipv4Addr)
			return ipAddr
		}

		ipBytes := []byte{ipv4NetIP[0], ipv4NetIP[1], ipv4NetIP[2], ipv4NetIP[3]}

		ipAddr = ngap.TransportLayerAddress(goruntime.BitString{
			Data:   ipBytes,
			BitLen: 32,
		})
	} else { // ipv6
		ipv6NetIP := net.ParseIP(ipv6Addr).To16()
		if ipv6NetIP == nil {
			goruntime.Log.Warnf("IPAddressToNgap: invalid ipv6 %q", ipv6Addr)
			return ipAddr
		}

		ipAddr = ngap.TransportLayerAddress(goruntime.BitString{
			Data:   ipv6NetIP,
			BitLen: 128,
		})
	}

	return ipAddr
}
