package goruntime

// ── NULL encoding ──
//
// NULL encodes to zero bits in both UPER and APER.

func encodeNull(b *BitBuffer) error { return nil }

var encodeNullUPER = encodeNull
var encodeNullAPER = encodeNull
