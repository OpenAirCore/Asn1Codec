package generator

type Options struct {
	PackageName string
	Encoding    string
	// AllowUnsupported emits explicit runtime failures for unsupported constructs.
	// The default rejects them at generation time.
	AllowUnsupported bool
}
