package ngaputils

import "fmt"

// SetContainingRaw selects opaque passthrough using generated, type-safe methods.
// Types with multiple CONTAINING fields must use their field-specific accessors.
func SetContainingRaw(seq any, data []byte) error {
	v, ok := seq.(interface{ SetContainingRaw([]byte) error })
	if !ok {
		return fmt.Errorf("SetContainingRaw: need pointer with one CONTAINING field")
	}
	return v.SetContainingRaw(data)
}

func GetContainingRaw(seq any) ([]byte, error) {
	v, ok := seq.(interface{ GetContainingRaw() ([]byte, error) })
	if !ok {
		return nil, fmt.Errorf("GetContainingRaw: need pointer with one CONTAINING field")
	}
	return v.GetContainingRaw()
}
