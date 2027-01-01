package goruntime

// WriteBytes copies bytes into the bit stream; unaligned buffers retain PER order.
func (b *BitBuffer) WriteBytes(data []byte) {
	if b.bitPos%8 != 0 {
		for _, v := range data {
			b.WriteBits(uint64(v), 8)
		}
		return
	}
	start := b.bitPos / 8
	end := start + len(data)
	if end > len(b.data) {
		b.data = append(b.data, make([]byte, end-len(b.data))...)
	}
	copy(b.data[start:end], data)
	b.bitPos = end * 8
}

// ReadBytes returns an owned copy and checks input size before allocation.
func (b *BitBuffer) ReadBytes(n int64) ([]byte, error) {
	if e := b.checkReadBytes(n); e != nil {
		return nil, e
	}
	out := make([]byte, int(n))
	if b.bitPos%8 == 0 {
		start := b.bitPos / 8
		copy(out, b.data[start:start+int(n)])
		b.bitPos += int(n) * 8
		return out, nil
	}
	for i := range out {
		v, e := b.ReadBits(8)
		if e != nil {
			return nil, e
		}
		out[i] = byte(v)
	}
	return out, nil
}
