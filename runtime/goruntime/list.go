package goruntime

import "fmt"

// EncodeList implements X.691 20, including interleaved fragment determinants.
func EncodeList[T any](b *BitBuffer, values []T, min, max int64, extensible bool, encode func(*BitBuffer, *T) error) error {
	n := int64(len(values))
	ext := n < min || (max >= 0 && n > max)
	if extensible {
		if e := b.EncodeBoolean(ext); e != nil {
			return e
		}
		if ext {
			min, max = 0, -1
		}
	} else if ext {
		return fmt.Errorf("%w: list length %d not in [%d, %d]", ErrConstraintViolation, n, min, max)
	}
	if max >= 0 && max < 65536 {
		if e := b.EncodeConstrainedInt(n, min, max); e != nil {
			return e
		}
		for i := range values {
			if e := encode(b, &values[i]); e != nil {
				return fmt.Errorf("item[%d]: %w", i, e)
			}
		}
		return nil
	}
	offset := int64(0)
	for {
		chunk := nextFragmentLen(n - offset)
		if b.Codec().Kind() == CodecAPER {
			b.AlignToByte()
		}
		if e := b.EncodeLengthDeterminant(chunk); e != nil {
			return e
		}
		for i := offset; i < offset+chunk; i++ {
			if e := encode(b, &values[i]); e != nil {
				return fmt.Errorf("item[%d]: %w", i, e)
			}
		}
		offset += chunk
		if chunk < perFragmentSize {
			return nil
		}
	}
}

func DecodeList[T any](b *BitBuffer, min, max int64, extensible bool, decode func(*BitBuffer, *T) error) ([]T, error) {
	if extensible {
		ext, e := b.DecodeBoolean()
		if e != nil {
			return nil, e
		}
		if ext {
			min, max = 0, -1
		}
	}
	var out []T
	for {
		var n int64
		var frag bool
		var e error
		if max >= 0 && max < 65536 {
			n, e = b.DecodeConstrainedInt(min, max)
		} else {
			if b.Codec().Kind() == CodecAPER {
				b.AlignToByte()
			}
			n, frag, e = b.DecodeLengthDeterminant()
		}
		if e != nil {
			return nil, e
		}
		if e = CheckSliceAllocation[T](b, n); e != nil {
			return nil, e
		}
		if int64(len(out))+n > b.decodeBudget().limits.MaxElements {
			return nil, ErrResourceLimit
		}
		start := len(out)
		out = append(out, make([]T, int(n))...)
		for i := start; i < len(out); i++ {
			if e := decode(b, &out[i]); e != nil {
				return nil, fmt.Errorf("item[%d]: %w", i, e)
			}
		}
		if !frag {
			if int64(len(out)) < min || (max >= 0 && int64(len(out)) > max) {
				return nil, fmt.Errorf("%w: list length %d not in [%d, %d]", ErrConstraintViolation, len(out), min, max)
			}
			return out, nil
		}
	}
}
