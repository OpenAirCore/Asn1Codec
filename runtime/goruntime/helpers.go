package goruntime

import "math/bits"

// byteLenForValue returns the minimum number of bytes needed to represent v.
func byteLenForValue(v uint64) int {
	if v == 0 {
		return 1
	}
	return (bits.Len64(v) + 7) / 8
}

