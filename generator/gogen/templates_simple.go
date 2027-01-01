package gogen

import (
	"text/template"
)

// ---------------------------------------------------------------------------
// Ref (type alias) templates
// ---------------------------------------------------------------------------

type refData struct {
	TypeName   string
	BaseName   string
	GoBase     string
	SafeName   string
	Params     string
	HasSizeExt bool
	MinSize    int
	MaxSize    int
	MinSizeRef string
	MaxSizeRef string
}

const refParamTmpl = `// {{.TypeName}} is a parameterized reference to {{.BaseName}} (parameter)
type {{.TypeName}} any

func (v *{{.TypeName}}) Encode(b *runtime.BitBuffer) error {
    runtime.Log.Debugf("Encode {{.TypeName}} bitPos=%d", b.BitLen())
    // parameterized type - encode not generated
    return runtime.ErrUnsupported
}

func (v *{{.TypeName}}) Decode(b *runtime.BitBuffer) error {
    runtime.Log.Debugf("Decode {{.TypeName}} bitPos=%d", b.BitLen())
    // parameterized type - decode not generated
    return runtime.ErrUnsupported
}`

const refBuiltinTmpl = `// {{.TypeName}} is a reference to {{.BaseName}}
type {{.TypeName}} {{.GoBase}}
{{- if .Params}}
// parameterized by: {{.Params}}
{{- end}}

func (v *{{.TypeName}}) Encode(b *runtime.BitBuffer) error {
    runtime.Log.Debugf("Encode {{.TypeName}} bitPos=%d", b.BitLen())
{{- if .HasSizeExt}}
    if err := b.EncodeBoolean(false); err != nil {
        return err
    }
{{- end}}
    if err := b.EncodeOctetString([]byte(*v), {{if .MinSizeRef}}{{.MinSizeRef}}{{else}}{{.MinSize}}{{end}}, {{if .MaxSizeRef}}{{.MaxSizeRef}}{{else}}{{.MaxSize}}{{end}}); err != nil {
        return err
    }
    runtime.Log.Debugf("  {{.TypeName}} done encode len=%d bitPos=%d", len(*v), b.BitLen())
    return nil
}

func (v *{{.TypeName}}) Decode(b *runtime.BitBuffer) error {
    runtime.Log.Debugf("Decode {{.TypeName}} bitPos=%d", b.BitLen())
{{- if .HasSizeExt}}
    _ext, _err := b.DecodeBoolean()
    if _err != nil { return _err }
    if _ext {
        return runtime.ErrConstraintViolation
    }
{{- end}}
    _tmp, _err := b.DecodeOctetString({{if .MinSizeRef}}{{.MinSizeRef}}{{else}}{{.MinSize}}{{end}}, {{if .MaxSizeRef}}{{.MaxSizeRef}}{{else}}{{.MaxSize}}{{end}})
    if _err != nil { return _err }
    *v = {{.TypeName}}(_tmp)
    return nil
}`

const refDelegateTmpl = `// {{.TypeName}} is a reference to {{.BaseName}}
type {{.TypeName}} {{.SafeName}}
{{- if .Params}}
// parameterized by: {{.Params}}
{{- end}}

func (v *{{.TypeName}}) Encode(b *runtime.BitBuffer) error {
    runtime.Log.Debugf("Encode {{.TypeName}} bitPos=%d", b.BitLen())
    if err := (*{{.GoBase}})(v).Encode(b); err != nil {
        return err
    }
    return nil
}

func (v *{{.TypeName}}) Decode(b *runtime.BitBuffer) error {
    runtime.Log.Debugf("Decode {{.TypeName}} bitPos=%d", b.BitLen())
    if err := (*{{.GoBase}})(v).Decode(b); err != nil {
        return err
    }
    return nil
}`

var tmplRefParam = template.Must(template.New("refParam").Parse(refParamTmpl))
var tmplRefBuiltin = template.Must(template.New("refBuiltin").Parse(refBuiltinTmpl))
var tmplRefDelegate = template.Must(template.New("refDelegate").Parse(refDelegateTmpl))

// ---------------------------------------------------------------------------
// CLASSREF template
// ---------------------------------------------------------------------------

type classRefData struct {
	TypeName string
	BaseName string
}

const classRefTmpl = `// {{.TypeName}} is a CLASSREF: {{.BaseName}}
type {{.TypeName}} int64

func (v *{{.TypeName}}) Encode(b *runtime.BitBuffer) error {
    runtime.Log.Debugf("Encode {{.TypeName}} bitPos=%d", b.BitLen())
    if err := b.EncodeSemiConstrainedInt(int64(*v), 0); err != nil {
        return err
    }
    return nil
}

func (v *{{.TypeName}}) Decode(b *runtime.BitBuffer) error {
    runtime.Log.Debugf("Decode {{.TypeName}} bitPos=%d", b.BitLen())
    _tmp, _err := b.DecodeSemiConstrainedInt(0)
    if _err != nil { return _err }
    *v = {{.TypeName}}(_tmp)
    return nil
}`

var tmplClassRef = template.Must(template.New("classRef").Parse(classRefTmpl))

// ---------------------------------------------------------------------------
// OCTET STRING template
// ---------------------------------------------------------------------------

type octetStringData struct {
	TypeName   string
	MinSize    int
	MaxSize    int
	MinSizeRef string
	MaxSizeRef string
	Extensible bool
}

const octetStringTmpl = `// {{.TypeName}} is an OCTET STRING type
type {{.TypeName}} []byte

func (v *{{.TypeName}}) Encode(b *runtime.BitBuffer) error {
    runtime.Log.Debugf("Encode {{.TypeName}} bitPos=%d len=%d", b.BitLen(), len(*v))
    if err := b.{{if .Extensible}}EncodeExtensibleOctetString{{else}}EncodeOctetString{{end}}([]byte(*v), {{if .MinSizeRef}}{{.MinSizeRef}}{{else}}{{.MinSize}}{{end}}, {{if .MaxSizeRef}}{{.MaxSizeRef}}{{else}}{{.MaxSize}}{{end}}); err != nil {
        return err
    }
    runtime.Log.Debugf("  {{.TypeName}} done encode len=%d bitPos=%d", len(*v), b.BitLen())
    return nil
}

func (v *{{.TypeName}}) Decode(b *runtime.BitBuffer) error {
    runtime.Log.Debugf("Decode {{.TypeName}} bitPos=%d", b.BitLen())
    _tmp, _err := b.{{if .Extensible}}DecodeExtensibleOctetString{{else}}DecodeOctetString{{end}}({{if .MinSizeRef}}{{.MinSizeRef}}{{else}}{{.MinSize}}{{end}}, {{if .MaxSizeRef}}{{.MaxSizeRef}}{{else}}{{.MaxSize}}{{end}})
    if _err != nil { return _err }
    *v = {{.TypeName}}(_tmp)
    runtime.Log.Debugf("  {{.TypeName}} done len=%d", len(*v))
    return nil
}`

var tmplOctetString = template.Must(template.New("octetString").Parse(octetStringTmpl))

// ---------------------------------------------------------------------------
// BIT STRING template
// ---------------------------------------------------------------------------

type bitStringData struct {
	TypeName        string
	MinB            int
	MaxB            int
	MinBRef         string
	MaxBRef         string
	IsUnconstrained bool
	IsFixed         bool
	IsExtensible    bool
}

const bitStringTmpl = `// {{.TypeName}} is a BIT STRING type
type {{.TypeName}} runtime.BitString

func (v *{{.TypeName}}) Encode(b *runtime.BitBuffer) error {
    runtime.Log.Debugf("Encode {{.TypeName}} bitPos=%d bits=%d", b.BitLen(), v.BitLen)
{{- if .IsExtensible}}
    if err := b.EncodeExtensibleBitString(v.Data, v.BitLen, {{.MinB}}, {{.MaxB}}); err != nil {
        return err
    }
    runtime.Log.Debugf("  {{.TypeName}} done encode bits=%d bitPos=%d", v.BitLen, b.BitLen())
    return nil
{{- else}}
    if err := b.EncodeBitString(v.Data, {{if .IsUnconstrained}}v.BitLen, 0, -1{{else if .IsFixed}}{{if .MinBRef}}{{.MinBRef}}{{else}}{{.MinB}}{{end}}, {{if .MinBRef}}{{.MinBRef}}{{else}}{{.MinB}}{{end}}, {{if .MinBRef}}{{.MinBRef}}{{else}}{{.MinB}}{{end}}{{else}}v.BitLen, {{if .MinBRef}}{{.MinBRef}}{{else}}{{.MinB}}{{end}}, {{if .MaxBRef}}{{.MaxBRef}}{{else}}{{.MaxB}}{{end}}{{end}}); err != nil {
        return err
    }
    runtime.Log.Debugf("  {{.TypeName}} done encode bits=%d bitPos=%d", v.BitLen, b.BitLen())
    return nil
{{- end}}
}

func (v *{{.TypeName}}) Decode(b *runtime.BitBuffer) error {
    runtime.Log.Debugf("Decode {{.TypeName}} bitPos=%d", b.BitLen())
{{- if .IsExtensible}}
    _data, _bitLen, _err := b.DecodeExtensibleBitString({{.MinB}}, {{.MaxB}})
    if _err != nil { return _err }
    v.Data, v.BitLen = _data, _bitLen
    runtime.Log.Debugf("  {{.TypeName}} done bits=%d", v.BitLen)
    return b.Err()
{{- else}}
{{- if .IsUnconstrained}}
    _data, _bitLen, _err := b.DecodeBitString(0, -1)
    if _err != nil { return _err }
    v.Data, v.BitLen = _data, _bitLen
{{- else}}
    _data, _bitLen, _err := b.DecodeBitString({{if .MinBRef}}{{.MinBRef}}{{else}}{{.MinB}}{{end}}, {{if .MaxBRef}}{{.MaxBRef}}{{else}}{{.MaxB}}{{end}})
    if _err != nil { return _err }
    v.Data, v.BitLen = _data, _bitLen
{{- end}}
    runtime.Log.Debugf("  {{.TypeName}} done bits=%d", v.BitLen)
    return b.Err()
{{- end}}
}`

var tmplBitString = template.Must(template.New("bitString").Parse(bitStringTmpl))

// ---------------------------------------------------------------------------
// INTEGER template
// ---------------------------------------------------------------------------

type integerData struct {
	TypeName          string
	Min               int
	Max               int
	MinRef            string
	MaxRef            string
	IsConstrainedExt  bool
	IsConstrained     bool
	IsSemiConstrained bool
	IsFixed           bool
}

const integerTmpl = `// {{.TypeName}} is an INTEGER type
type {{.TypeName}} int64

func (v *{{.TypeName}}) Encode(b *runtime.BitBuffer) error {
{{- if .IsConstrainedExt}}
    val := int64(*v)
    runtime.Log.Debugf("Encode {{.TypeName}} bitPos=%d val=%d", b.BitLen(), val)
    if val < {{if .MinRef}}{{.MinRef}}{{else}}{{.Min}}{{end}} || val > {{if .MaxRef}}{{.MaxRef}}{{else}}{{.Max}}{{end}} {
        if err := b.EncodeBoolean(true); err != nil {
            return err
        }
        if err := b.EncodeUnconstrainedInt(val); err != nil {
            return err
        }
        runtime.Log.Debugf("  {{.TypeName}} done encode val=%d bitPos=%d", val, b.BitLen())
        return nil
    }
    if err := b.EncodeBoolean(false); err != nil {
        return err
    }
    if err := b.EncodeConstrainedInt(val, {{if .MinRef}}{{.MinRef}}{{else}}{{.Min}}{{end}}, {{if .MaxRef}}{{.MaxRef}}{{else}}{{.Max}}{{end}}); err != nil {
        return err
    }
{{- else if .IsConstrained}}
    runtime.Log.Debugf("Encode {{.TypeName}} bitPos=%d val=%d", b.BitLen(), int64(*v))
    if err := b.EncodeConstrainedInt(int64(*v), {{if .MinRef}}{{.MinRef}}{{else}}{{.Min}}{{end}}, {{if .MaxRef}}{{.MaxRef}}{{else}}{{.Max}}{{end}}); err != nil {
        return err
    }
{{- else if .IsSemiConstrained}}
    runtime.Log.Debugf("Encode {{.TypeName}} bitPos=%d val=%d", b.BitLen(), int64(*v))
    if err := b.EncodeSemiConstrainedInt(int64(*v), {{if .MinRef}}{{.MinRef}}{{else}}{{.Min}}{{end}}); err != nil {
        return err
    }
{{- else if .IsFixed}}
    runtime.Log.Debugf("Encode {{.TypeName}} bitPos=%d val=%d", b.BitLen(), int64(*v))
    // fixed INTEGER encodes no bits
{{- else}}
    runtime.Log.Debugf("Encode {{.TypeName}} bitPos=%d val=%d", b.BitLen(), int64(*v))
    if err := b.EncodeUnconstrainedInt(int64(*v)); err != nil {
        return err
    }
{{- end}}
    runtime.Log.Debugf("  {{.TypeName}} done encode val=%d bitPos=%d", int64(*v), b.BitLen())
    return nil
}

func (v *{{.TypeName}}) Decode(b *runtime.BitBuffer) error {
    runtime.Log.Debugf("Decode {{.TypeName}} bitPos=%d", b.BitLen())
{{- if .IsConstrainedExt}}
    _ext, _err := b.DecodeBoolean()
    if _err != nil { return _err }
    if _ext {
        _tmp, _err := b.DecodeUnconstrainedInt()
        if _err != nil { return _err }
        *v = {{.TypeName}}(_tmp)
        runtime.Log.Debugf("  {{.TypeName}} done val=%d bitPos=%d", int64(*v), b.BitLen())
        return b.Err()
    }
    _tmp, _err := b.DecodeConstrainedInt({{if .MinRef}}{{.MinRef}}{{else}}{{.Min}}{{end}}, {{if .MaxRef}}{{.MaxRef}}{{else}}{{.Max}}{{end}})
    if _err != nil { return _err }
    *v = {{.TypeName}}(_tmp)
{{- else if .IsConstrained}}
    _tmp, _err := b.DecodeConstrainedInt({{if .MinRef}}{{.MinRef}}{{else}}{{.Min}}{{end}}, {{if .MaxRef}}{{.MaxRef}}{{else}}{{.Max}}{{end}})
    if _err != nil { return _err }
    *v = {{.TypeName}}(_tmp)
{{- else if .IsSemiConstrained}}
    _tmp, _err := b.DecodeSemiConstrainedInt({{if .MinRef}}{{.MinRef}}{{else}}{{.Min}}{{end}})
    if _err != nil { return _err }
    *v = {{.TypeName}}(_tmp)
{{- else if .IsFixed}}
    *v = {{.TypeName}}({{if .MinRef}}{{.MinRef}}{{else}}{{.Min}}{{end}})
{{- else}}
    _tmp, _err := b.DecodeUnconstrainedInt()
    if _err != nil { return _err }
    *v = {{.TypeName}}(_tmp)
{{- end}}
    runtime.Log.Debugf("  {{.TypeName}} done val=%d bitPos=%d", int64(*v), b.BitLen())
    return b.Err()
}`

var tmplInteger = template.Must(template.New("integer").Parse(integerTmpl))

// ---------------------------------------------------------------------------
// BOOLEAN template
// ---------------------------------------------------------------------------

type booleanData struct {
	TypeName string
}

const booleanTmpl = `// {{.TypeName}} is a BOOLEAN type
type {{.TypeName}} bool

func (v *{{.TypeName}}) Encode(b *runtime.BitBuffer) error {
    runtime.Log.Debugf("Encode {{.TypeName}} bitPos=%d val=%t", b.BitLen(), bool(*v))
    if err := b.EncodeBoolean(bool(*v)); err != nil {
        return err
    }
    runtime.Log.Debugf("  {{.TypeName}} done encode val=%t bitPos=%d", bool(*v), b.BitLen())
    return nil
}

func (v *{{.TypeName}}) Decode(b *runtime.BitBuffer) error {
    runtime.Log.Debugf("Decode {{.TypeName}} bitPos=%d", b.BitLen())
    _tmp, _err := b.DecodeBoolean()
    if _err != nil { return _err }
    *v = {{.TypeName}}(_tmp)
    runtime.Log.Debugf("  {{.TypeName}} done val=%t bitPos=%d", bool(*v), b.BitLen())
    return b.Err()
}`

var tmplBoolean = template.Must(template.New("boolean").Parse(booleanTmpl))

// ---------------------------------------------------------------------------
// NULL template
// ---------------------------------------------------------------------------

type nullData struct {
	TypeName string
}

const nullTmpl = `// {{.TypeName}} is a NULL type
type {{.TypeName}} struct{}

func (v *{{.TypeName}}) Encode(b *runtime.BitBuffer) error {
    runtime.Log.Debugf("Encode {{.TypeName}} bitPos=%d", b.BitLen())
    if err := b.EncodeNull(); err != nil {
        return err
    }
    return nil
}

func (v *{{.TypeName}}) Decode(b *runtime.BitBuffer) error {
    runtime.Log.Debugf("Decode {{.TypeName}} bitPos=%d", b.BitLen())
    return b.Err()
}`

var tmplNull = template.Must(template.New("null").Parse(nullTmpl))

// ---------------------------------------------------------------------------
// Render helpers for simple type templates
// ---------------------------------------------------------------------------

func (g *goGen) renderRefParam(data refData) string {
	return g.renderTemplate("refParam", tmplRefParam, data)
}

func (g *goGen) renderRefBuiltin(data refData) string {
	return g.renderTemplate("refBuiltin", tmplRefBuiltin, data)
}

func (g *goGen) renderRefDelegate(data refData) string {
	return g.renderTemplate("refDelegate", tmplRefDelegate, data)
}

func (g *goGen) renderClassRef(data classRefData) string {
	return g.renderTemplate("classRef", tmplClassRef, data)
}

func (g *goGen) renderOctetString(data octetStringData) string {
	return g.renderTemplate("octetString", tmplOctetString, data)
}

func (g *goGen) renderBitString(data bitStringData) string {
	return g.renderTemplate("bitString", tmplBitString, data)
}

func (g *goGen) renderInteger(data integerData) string {
	return g.renderTemplate("integer", tmplInteger, data)
}

func (g *goGen) renderBoolean(data booleanData) string {
	return g.renderTemplate("boolean", tmplBoolean, data)
}

func (g *goGen) renderNull(data nullData) string {
	return g.renderTemplate("null", tmplNull, data)
}
