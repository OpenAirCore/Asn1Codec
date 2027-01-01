package goruntime

import (
	"fmt"
	"log/slog"
	"testing"
)

func BenchmarkLogging(b *testing.B) {
	for _, enabled := range []bool{true, false} {
		b.Run(fmt.Sprintf("defaultWarn=%v", enabled), func(b *testing.B) {
			if enabled {
				SetLogLevel(slog.LevelWarn)
			} else {
				SetLogger(DiscardLogger())
			}
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				buf := NewBitBuffer(APER)
				_ = buf.EncodeConstrainedInt(42, 0, 255)
			}
		})
	}
}

func BenchmarkFragmentedBits(b *testing.B) {
	SetLogger(DiscardLogger())
	for _, n := range []int{65536, 1048576, 4194304} {
		buf := NewBitBuffer(UPER)
		_ = buf.EncodeBitString(make([]byte, n/8), int64(n), 0, -1)
		data := buf.Bytes()
		b.Run(fmt.Sprint(n), func(b *testing.B) {
			b.ReportAllocs()
			b.SetBytes(int64(n / 8))
			for i := 0; i < b.N; i++ {
				_, _, e := NewBitBufferFromBytes(data, UPER).DecodeBitString(0, -1)
				if e != nil {
					b.Fatal(e)
				}
			}
		})
	}
}

func BenchmarkOctetString(b *testing.B) {
	SetLogger(DiscardLogger())
	for _, c := range []Codec{UPER, APER} {
		buf := NewBitBuffer(c)
		_ = buf.EncodeOctetString(make([]byte, 65536), 0, -1)
		data := buf.Bytes()
		b.Run(c.Name(), func(b *testing.B) {
			b.ReportAllocs()
			b.SetBytes(65536)
			for i := 0; i < b.N; i++ {
				_, e := NewBitBufferFromBytes(data, c).DecodeOctetString(0, -1)
				if e != nil {
					b.Fatal(e)
				}
			}
		})
	}
}
