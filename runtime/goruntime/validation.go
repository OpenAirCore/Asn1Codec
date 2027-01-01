package goruntime

// Unsupported is used by permissive generated stubs at field boundaries.
func Unsupported() error { return ErrUnsupported }

// Validate applies generated semantic validation without conflating it with
// permissive wire decoding. Unknown payloads remain available for passthrough.
func Validate(value any) error {
	if v, ok := value.(interface{ Validate() error }); ok {
		return v.Validate()
	}
	return nil
}
