package ngaputils

import (
	"encoding/hex"
	"testing"

	"codeup.aliyun.com/radionxt/Asn1Codec/runtime/goruntime"
	"github.com/stretchr/testify/require"
)

// 期望值全部来自参考实现 ngapConvert 的 oracle 输出。

func TestHexToBitString(t *testing.T) {
	tests := []struct {
		name       string
		hexString  string
		bitLength  int
		wantData   string
		wantBitLen int64
	}{
		{name: "24_bits", hexString: "a1b2c3", bitLength: 24, wantData: "a1b2c3", wantBitLen: 24},
		{name: "32_bits", hexString: "a1b2c3d4", bitLength: 32, wantData: "a1b2c3d4", wantBitLen: 32},
		{name: "22_bits_mask", hexString: "123456", bitLength: 22, wantData: "123454", wantBitLen: 22},
		{name: "28_bits_mask", hexString: "fffffff", bitLength: 28, wantData: "fffffff0", wantBitLen: 28},
		{name: "18_bits_odd_hex", hexString: "a1b2c", bitLength: 18, wantData: "a1b2c0", wantBitLen: 18},
		{name: "18_bits_odd_hex_zero", hexString: "0A1B2", bitLength: 18, wantData: "0a1b00", wantBitLen: 18},
		{name: "20_bits_odd_hex", hexString: "0A1B2", bitLength: 20, wantData: "0a1b20", wantBitLen: 20},
		{name: "21_bits", hexString: "a1b2c3", bitLength: 21, wantData: "a1b2c0", wantBitLen: 21},
		{name: "16_bits", hexString: "abcd", bitLength: 16, wantData: "abcd", wantBitLen: 16},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := NgapConv.HexToBitString(tc.hexString, tc.bitLength)
			data, err := hex.DecodeString(tc.wantData)
			require.NoError(t, err)
			require.Equal(t, data, got.Data)
			require.Equal(t, tc.wantBitLen, got.BitLen)
		})
	}
}

func TestHexToBitStringLengthMismatch(t *testing.T) {
	// hex 长度与 bitLength 不匹配时返回空比特串
	got := NgapConv.HexToBitString("a1b2", 24)
	require.Empty(t, got.Data)
	require.Zero(t, got.BitLen)
}

func TestBitStringToHex(t *testing.T) {
	tests := []struct {
		name    string
		data    string
		bitLen  int64
		wantHex string
	}{
		{name: "24_bits", data: "a1b2c3", bitLen: 24, wantHex: "a1b2c3"},
		{name: "22_bits", data: "123454", bitLen: 22, wantHex: "123454"},
		{name: "18_bits", data: "a1b2c0", bitLen: 18, wantHex: "a1b2c"},
		{name: "18_bits_zero", data: "0a1b00", bitLen: 18, wantHex: "0a1b0"},
		{name: "20_bits", data: "0a1b20", bitLen: 20, wantHex: "0a1b2"},
		{name: "21_bits", data: "a1b2c0", bitLen: 21, wantHex: "a1b2c0"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			data, err := hex.DecodeString(tc.data)
			require.NoError(t, err)
			bs := &goruntime.BitString{Data: data, BitLen: tc.bitLen}
			require.Equal(t, tc.wantHex, NgapConv.BitStringToHex(bs))
		})
	}
}

func TestGnbIDBitStringToHex(t *testing.T) {
	tests := []struct {
		name    string
		data    string
		bitLen  int64
		wantHex string
	}{
		{name: "32_bits", data: "a1b2c3d4", bitLen: 32, wantHex: "a1b2c3d4"},
		{name: "24_bits", data: "a1b2c3", bitLen: 24, wantHex: "a1b2c3"},
		{name: "24_bits_zero", data: "001122", bitLen: 24, wantHex: "001122"},
		{name: "22_bits", data: "123454", bitLen: 22, wantHex: "048d15"},
		{name: "22_bits_b", data: "1a2b3c", bitLen: 22, wantHex: "068acf"},
		{name: "18_bits", data: "a1b2c0", bitLen: 18, wantHex: "286cb"},
		{name: "18_bits_zero", data: "0a1b00", bitLen: 18, wantHex: "0286c"},
		{name: "20_bits", data: "0a1b20", bitLen: 20, wantHex: "0a1b2"},
		{name: "21_bits", data: "a1b2c0", bitLen: 21, wantHex: "143658"},
		{name: "16_bits", data: "abcd", bitLen: 16, wantHex: "abcd"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			data, err := hex.DecodeString(tc.data)
			require.NoError(t, err)
			bs := &goruntime.BitString{Data: data, BitLen: tc.bitLen}
			require.Equal(t, tc.wantHex, NgapConv.GnbIDBitStringToHex(bs))
		})
	}
}

func TestByteToBitString(t *testing.T) {
	got := NgapConv.ByteToBitString([]byte{0xa1, 0xb2, 0xc3}, 24)
	require.Equal(t, []byte{0xa1, 0xb2, 0xc3}, got.Data)
	require.Equal(t, int64(24), got.BitLen)
	require.Equal(t, "a1b2c3", NgapConv.BitStringToHex(&got))
	require.Equal(t, "a1b2c3", NgapConv.GnbIDBitStringToHex(&got))
}

func TestByteToBitStringTooShort(t *testing.T) {
	// bitLength 超出字节数组大小时返回空比特串
	got := NgapConv.ByteToBitString([]byte{0xa1, 0xb2}, 32)
	require.Empty(t, got.Data)
	require.Zero(t, got.BitLen)
}
