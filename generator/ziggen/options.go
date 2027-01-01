package ziggen

import "strings"

const defaultEncoding = "uper"

type Options struct {
	PackageName string
	Encoding    string
	// AllowUnsupported emits explicit runtime failures for unsupported constructs.
	// The default rejects them at generation time.
	AllowUnsupported bool
}

func normalizeEncoding(encoding string) string {
	if encoding == "" {
		return defaultEncoding
	}
	switch strings.ToLower(strings.TrimSpace(encoding)) {
	case "uper":
		return "uper"
	case "aper":
		return "aper"
	default:
		return ""
	}
}
