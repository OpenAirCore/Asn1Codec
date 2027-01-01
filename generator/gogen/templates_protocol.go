package gogen

import (
	"text/template"
)

// ---------------------------------------------------------------------------
// Open Type (Procedure) SEQUENCE template
// ---------------------------------------------------------------------------

type openTypeAltData struct {
	ProcConst   string
	TypeName    string
	Criticality string
}

type openTypeSeqData struct {
	TypeName  string
	ValueType string
	Alts      []openTypeAltData
}

const openTypeSeqTmpl = `// {{.TypeName}} is a SEQUENCE type
type {{.TypeName}} struct {
    ProcedureCode ProcedureCode
    Criticality   Criticality
    Value         {{.ValueType}}
}

func (v *{{.TypeName}}) Encode(b *runtime.BitBuffer) error {
    runtime.Log.Debugf("Encode {{.TypeName}} bitPos=%d", b.BitLen())
    if err := v.ProcedureCode.Encode(b); err != nil {
        return err
    }
    if err := v.Criticality.Encode(b); err != nil {
        return err
    }
    if b.Codec() == runtime.APER {
        b.AlignToByte()
    }
    payload := runtime.NewBitBuffer(b.Codec())
    switch v.ProcedureCode {
{{- range .Alts}}
    case {{.ProcConst}}:
        if v.Value.{{.TypeName}} == nil {
            return runtime.ErrConstraintViolation
        }
        if err := v.Value.{{.TypeName}}.Encode(payload); err != nil {
            return err
        }
{{- end}}
    default:
        return runtime.ErrConstraintViolation
    }
    if err := payload.Err(); err != nil {
        return err
    }
    if err := b.EncodeOctetString(payload.Bytes(), 0, -1); err != nil {
        return err
    }
    return nil
}

func (v *{{.TypeName}}) Decode(b *runtime.BitBuffer) error {
    runtime.Log.Debugf("Decode {{.TypeName}} bitPos=%d", b.BitLen())
    if err := v.ProcedureCode.Decode(b); err != nil {
        return err
    }
    if err := v.Criticality.Decode(b); err != nil {
        return err
    }
    if b.Codec() == runtime.APER {
        b.AlignToByte()
    }
    data, _err := b.DecodeOctetString(0, -1)
    if _err != nil { return _err }
    payload := runtime.NewBitBufferFromBytes(data, b.Codec())
    v.Value = {{.ValueType}}{}
    switch v.ProcedureCode {
{{- range .Alts}}
    case {{.ProcConst}}:
        if v.Criticality != {{.Criticality}} {
            return runtime.ConstraintError("{{.TypeName}} criticality", int64(v.Criticality), int64({{.Criticality}}))
        }
        v.Value.Present = {{$.ValueType}}Present{{.TypeName}}
        v.Value.{{.TypeName}} = new({{.TypeName}})
        if err := v.Value.{{.TypeName}}.Decode(payload); err != nil {
            return err
        }
{{- end}}
    default:
        return runtime.ErrConstraintViolation
    }
    if err := payload.Err(); err != nil {
        return err
    }
    return nil
}`

var tmplOpenTypeSeq = template.Must(template.New("openTypeSeq").Parse(openTypeSeqTmpl))

// ---------------------------------------------------------------------------
// ObjectSet value CHOICE template
// ---------------------------------------------------------------------------

type objectSetChoiceFieldData struct {
	GoName         string
	GoType         string
	UsesContaining bool
	IsBytes        bool
	IsBitString    bool
	MinBits        int
	MaxBits        int
	MinBitsRef     string
	MaxBitsRef     string
	IsInteger      bool
	IntegerEncode  string
	IntegerDecode  string
}

type objectSetChoiceData struct {
	ChoiceName string
	VarName    string
	N          int
	Fields     []objectSetChoiceFieldData
}

const objectSetChoiceTmpl = `// {{.ChoiceName}} is a CHOICE type for {{.VarName}} values
type {{.ChoiceName}}Present int

const (
{{- range $i, $f := .Fields}}
    {{$.ChoiceName}}Present{{$f.GoName}} {{$.ChoiceName}}Present = {{$i}}
{{- end}}
)

type {{.ChoiceName}} struct {
    Present {{.ChoiceName}}Present
{{- range .Fields}}
    {{.GoName}} *{{.GoType}}
{{- end}}
}

func (v *{{.ChoiceName}}) Encode(b *runtime.BitBuffer) error {
    runtime.Log.Debugf("Encode {{.ChoiceName}} bitPos=%d", b.BitLen())
    if err := b.EncodeEnumerated(int64(v.Present), {{.N}}); err != nil {
        return err
    }
    switch v.Present {
{{- range .Fields}}
    case {{$.ChoiceName}}Present{{.GoName}}:
        runtime.Log.Debugf("  value-choice {{$.ChoiceName}} -> {{.GoName}} bitPos=%d", b.BitLen())
    {{- if .UsesContaining}}
        if v.{{.GoName}} == nil {
            return runtime.ErrConstraintViolation
        }
        _payload := runtime.NewBitBuffer(b.Codec())
        if err := (*v.{{.GoName}}).Encode(_payload); err != nil {
            return err
        }
        if err := _payload.Err(); err != nil {
            return err
        }
        if err := b.EncodeOctetString(_payload.Bytes(), 0, -1); err != nil {
            return err
        }
    {{- else if .IsBytes}}
        if err := b.EncodeOctetString([]byte((*v.{{.GoName}})), 0, -1); err != nil {
            return err
        }
    {{- else if .IsBitString}}
        if v.{{.GoName}} != nil {
            if err := b.EncodeBitString(v.{{.GoName}}.Data, v.{{.GoName}}.BitLen, {{if .MinBitsRef}}{{.MinBitsRef}}{{else}}{{.MinBits}}{{end}}, {{if .MaxBitsRef}}{{.MaxBitsRef}}{{else}}{{.MaxBits}}{{end}}); err != nil {
                return err
            }
        }
    {{- else if .IsInteger}}
        if v.{{.GoName}} != nil {
{{.IntegerEncode}}
        }
    {{- else}}
        if v.{{.GoName}} != nil {
            if err := (*v.{{.GoName}}).Encode(b); err != nil {
                return err
            }
        }
    {{- end}}
{{- end}}
    }
    return nil
}

func (v *{{.ChoiceName}}) Decode(b *runtime.BitBuffer) error {
    runtime.Log.Debugf("Decode {{.ChoiceName}} bitPos=%d", b.BitLen())
    _tmp, _err := b.DecodeEnumerated({{.N}})
    if _err != nil { return _err }
    v.Present = {{.ChoiceName}}Present(_tmp)
    switch v.Present {
{{- range .Fields}}
    case {{$.ChoiceName}}Present{{.GoName}}:
        runtime.Log.Debugf("  value-choice {{$.ChoiceName}} -> {{.GoName}} bitPos=%d", b.BitLen())
    {{- if .UsesContaining}}
        _data, _err := b.DecodeOctetString(0, -1)
        if _err != nil { return _err }
        _payload := runtime.NewBitBufferFromBytes(_data, b.Codec())
        v.{{.GoName}} = new({{.GoType}})
        if err := (*v.{{.GoName}}).Decode(_payload); err != nil {
            return err
        }
        if err := _payload.Err(); err != nil {
            return err
        }
    {{- else if .IsBytes}}
        v.{{.GoName}} = new({{.GoType}})
        _tmp, _err := b.DecodeOctetString(0, -1)
        if _err != nil { return _err }
        (*v.{{.GoName}}) = _tmp
    {{- else if .IsBitString}}
        v.{{.GoName}} = new({{.GoType}})
        _bits, _bitLen, _err := b.DecodeBitString({{if .MinBitsRef}}{{.MinBitsRef}}{{else}}{{.MinBits}}{{end}}, {{if .MaxBitsRef}}{{.MaxBitsRef}}{{else}}{{.MaxBits}}{{end}})
        if _err != nil { return _err }
        (*v.{{.GoName}}).Data = _bits
        (*v.{{.GoName}}).BitLen = _bitLen
    {{- else if .IsInteger}}
        v.{{.GoName}} = new({{.GoType}})
{{.IntegerDecode}}
    {{- else}}
        v.{{.GoName}} = new({{.GoType}})
        if err := (*v.{{.GoName}}).Decode(b); err != nil {
            return err
        }
    {{- end}}
{{- end}}
    }
    return nil
}`

var tmplObjectSetChoice = template.Must(template.New("objectSetChoice").Parse(objectSetChoiceTmpl))

// ---------------------------------------------------------------------------
// Value Choice template (emitValueChoice)
// ---------------------------------------------------------------------------

type valueChoiceFieldData struct {
	GoName        string
	GoTypeName    string
	IsBytes       bool
	IsInteger     bool
	IntegerEncode string
	IntegerDecode string
}

type valueChoiceData struct {
	ChoiceName string
	N          int
	Fields     []valueChoiceFieldData
}

const valueChoiceTmpl = `// {{.ChoiceName}} is a CHOICE type
type {{.ChoiceName}}Present int

const (
    {{.ChoiceName}}PresentNothing {{.ChoiceName}}Present = iota
{{- range .Fields}}
    {{$.ChoiceName}}Present{{.GoName}}
{{- end}}
)

type {{.ChoiceName}} struct {
    Present {{.ChoiceName}}Present
{{- range .Fields}}
    {{.GoName}} *{{.GoTypeName}}
{{- end}}
}

func (v *{{.ChoiceName}}) Encode(b *runtime.BitBuffer) error {
    runtime.Log.Debugf("Encode {{.ChoiceName}} bitPos=%d", b.BitLen())
    if v.Present < 1 || v.Present > {{.N}} {
        if err := b.EncodeEnumerated(0, {{.N}}); err != nil {
            return err
        }
        return nil
    }
    if err := b.EncodeEnumerated(int64(v.Present-1), {{.N}}); err != nil {
        return err
    }
    switch v.Present {
{{- range .Fields}}
    case {{$.ChoiceName}}Present{{.GoName}}:
        runtime.Log.Debugf("  choice {{$.ChoiceName}} -> {{.GoName}} bitPos=%d", b.BitLen())
    {{- if .IsBytes}}
        if err := b.EncodeOctetString([]byte((*v.{{.GoName}})), 0, -1); err != nil {
            return err
        }
    {{- else if .IsInteger}}
        if v.{{.GoName}} != nil {
{{.IntegerEncode}}
        }
    {{- else}}
        if err := (*v.{{.GoName}}).Encode(b); err != nil {
            return err
        }
    {{- end}}
{{- end}}
    }
    return nil
}

func (v *{{.ChoiceName}}) Decode(b *runtime.BitBuffer) error {
    runtime.Log.Debugf("Decode {{.ChoiceName}} bitPos=%d", b.BitLen())
    _tmp, _err := b.DecodeEnumerated({{.N}})
    if _err != nil { return _err }
    idx := _tmp + 1
    v.Present = {{.ChoiceName}}Present(idx)
    switch v.Present {
{{- range .Fields}}
    case {{$.ChoiceName}}Present{{.GoName}}:
        runtime.Log.Debugf("  choice {{$.ChoiceName}} -> {{.GoName}} bitPos=%d", b.BitLen())
        v.{{.GoName}} = new({{.GoTypeName}})
    {{- if .IsBytes}}
        _tmp, _err := b.DecodeOctetString(0, -1)
        if _err != nil { return _err }
        (*v.{{.GoName}}) = _tmp
    {{- else if .IsInteger}}
{{.IntegerDecode}}
    {{- else}}
        if err := (*v.{{.GoName}}).Decode(b); err != nil {
            return err
        }
    {{- end}}
{{- end}}
    }
    return nil
}`

var tmplValueChoice = template.Must(template.New("valueChoice").Parse(valueChoiceTmpl))

// ---------------------------------------------------------------------------
// ObjectSet variable declaration template
// ---------------------------------------------------------------------------

type objectSetFieldItem struct {
	GoField string
	Value   string
}

type objectSetData struct {
	VarName   string
	ClassName string
	IsEmpty   bool
	AllRefs   bool
	IsMulti   bool
	Refs      []string
	Items     [][]objectSetFieldItem
}

const objectSetTmpl = `{{if .IsEmpty}}// {{.VarName}} is an empty ObjectSet of CLASS {{.ClassName}} (extension marker only)
var {{.VarName}} []{{.ClassName}} // empty, extension marker only
{{- else if .AllRefs}}// {{.VarName}} is a reference list of CLASS {{.ClassName}}
var {{.VarName}} = []string{
{{- range .Refs}}
    {{printf "%q" .}},
{{- end}}
}
{{- else if .IsMulti}}// {{.VarName}} is an inline ObjectSet of CLASS {{.ClassName}}
var {{.VarName}} = []{{.ClassName}}{
{{- range .Items}}
    {
{{- range .}}
        {{.GoField}}: {{printf "%q" .Value}},
{{- end}}
    },
{{- end}}
}
{{- else}}// {{.VarName}} is an object of CLASS {{.ClassName}}
var {{.VarName}} = {{.ClassName}}{
{{- range (index .Items 0)}}
    {{.GoField}}: {{printf "%q" .Value}},
{{- end}}
}
{{- end}}
`

var tmplObjectSet = template.Must(template.New("objectSet").Parse(objectSetTmpl))

// ---------------------------------------------------------------------------
// ObjectClass template
// ---------------------------------------------------------------------------

type objectClassData struct {
	Name   string
	Fields []string
}

const objectClassTmpl = `// {{.Name}} is a CLASS type
{{- if .Fields}}
type {{.Name}} struct {
{{- range .Fields}}
    {{.}} string
{{- end}}
}
{{- else}}
type {{.Name}} struct {}
{{- end}}
`

var tmplObjectClass = template.Must(template.New("objectClass").Parse(objectClassTmpl))

// ---------------------------------------------------------------------------
// Render helpers for protocol-level templates
// ---------------------------------------------------------------------------

func (g *goGen) renderOpenTypeSeq(data openTypeSeqData) string {
	return g.renderTemplate("openTypeSeq", tmplOpenTypeSeq, data)
}

func (g *goGen) renderObjectSetChoice(data objectSetChoiceData) string {
	return g.renderTemplate("objectSetChoice", tmplObjectSetChoice, data)
}

func (g *goGen) renderObjectClass(data objectClassData) string {
	return g.renderTemplate("objectClass", tmplObjectClass, data)
}

func (g *goGen) renderObjectSet(data objectSetData) string {
	return g.renderTemplate("objectSet", tmplObjectSet, data)
}

func (g *goGen) renderValueChoice(data valueChoiceData) string {
	return g.renderTemplate("valueChoice", tmplValueChoice, data)
}
