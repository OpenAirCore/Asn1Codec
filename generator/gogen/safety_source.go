package gogen

import "regexp"

var childBufferPattern = regexp.MustCompile(`runtime.NewBitBufferFromBytes\(([^,\n]+), ([A-Za-z_][A-Za-z_0-9]*)\.Codec\(\)\)`)
var decodeEntryPattern = regexp.MustCompile(`(func \(v \*[^\n]+\) Decode\(b \*runtime.BitBuffer\) error \{)`)

// All generated decoders, including open types, share one nesting budget.
func addDecodeSafety(src string) string {
	src = childBufferPattern.ReplaceAllString(src, `${2}.NewChildBuffer(${1})`)
	return decodeEntryPattern.ReplaceAllString(src, "$1\n\tif err := b.EnterDecode(); err != nil { return err }; defer b.LeaveDecode()")
}
