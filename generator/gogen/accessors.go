package gogen

import (
	"codeup.aliyun.com/radionxt/Asn1Codec/ast"
	"codeup.aliyun.com/radionxt/Asn1Codec/generator/semantic"
	"strings"
)

func (g *goGen) emitContainingAccessors(a ast.Assignment) {
	var containing []ast.Field
	for _, f := range a.Type.Fields {
		if f.Type.Kind != ast.KindOctetString || f.Type.ContainingType == "" {
			continue
		}
		containing = append(containing, f)
		name := semantic.ToGoExportedName(f.Name)
		raw := strings.ToLower(name[:1]) + name[1:] + "_Raw"
		g.emit("// Set%sRaw explicitly selects opaque passthrough and clears the typed value.", name)
		g.emit("func (v *%s) Set%sRaw(data []byte) error {", a.Name, name)
		g.emit("if v == nil { return runtime.ErrConstraintViolation }")
		g.emit("v.%s = append([]byte{},data...); v.%s = nil; return nil", raw, name)
		g.emit("}")
		g.emit("func (v *%s) Get%sRaw() []byte {", a.Name, name)
		g.emit("if v == nil { return nil }; return append([]byte(nil),v.%s...)", raw)
		g.emit("}")
		g.emit("// Use%sTyped discards the preserved wire payload before editing.", name)
		g.emit("func (v *%s) Use%sTyped() { if v != nil { v.%s = nil } }", a.Name, name, raw)
		g.emit("func (v *%s) %sDecodeError() error { if v == nil { return runtime.ErrConstraintViolation }; return v.%s_DecodeError }", a.Name, name, raw)
	}
	if len(containing) == 1 {
		name := semantic.ToGoExportedName(containing[0].Name)
		g.emit("func (v *%s) SetContainingRaw(data []byte) error { return v.Set%sRaw(data) }", a.Name, name)
		g.emit("func (v *%s) GetContainingRaw() ([]byte,error) { if v == nil { return nil,runtime.ErrConstraintViolation }; return v.Get%sRaw(),nil }", a.Name, name)
	}
	if a.Type.Extensible && a.Type.Kind == ast.KindSequence {
		g.emit("// UseTypedExtensions discards whole-region raw encoding; unknown open-type payloads remain preserved.")
		g.emit("func (v *%s) UseTypedExtensions() { if v != nil { v.UnknownExtensionRaw = runtime.BitString{} } }", a.Name)
	}
}
