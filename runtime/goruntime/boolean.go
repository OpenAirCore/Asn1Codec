package goruntime

// ── BOOLEAN encoding ──
//
// BOOLEAN encodes as a single bit (0 = false, 1 = true).

func encodeBooleanUPER(b *BitBuffer, v bool) error {
	if v {
		b.WriteBit(1)
	} else {
		b.WriteBit(0)
	}
	return nil
}

func decodeBooleanUPER(b *BitBuffer) (bool, error) {
	bit, err := b.ReadBit()
	if err != nil {
		return false, err
	}
	return bit == 1, nil
}

// APER BOOLEAN is the same as UPER (single bit, no alignment).
var encodeBooleanAPER = encodeBooleanUPER
var decodeBooleanAPER = decodeBooleanUPER
