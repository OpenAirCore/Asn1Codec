package gogen

import (
	"text/template"
)

// ---------------------------------------------------------------------------
// SEQUENCE Encode template
// ---------------------------------------------------------------------------

// encodeFieldData holds pre-rendered data for a single SEQUENCE field encode.
type encodeFieldData struct {
	Body         string // pre-rendered encode body at correct indent level
	HasPresence  bool   // field has a presence bit in the bitmap
	PresenceCond string // condition expression for presence check
}

// seqEncodeData is the data passed to the SEQUENCE encode template.
type seqEncodeData struct {
	TypeName              string
	Extensible            bool
	HasExt                bool
	ExtFieldCount         int
	PreserveUnknownExtRaw bool
	UseExtGroups          bool // extension is group-based ([[ ]]), not flat field list
	RootFields            []encodeFieldData
	ExtFields             []encodeFieldData
	ExtEncBody            string // pre-rendered per-group extension encode (overrides flat ExtFields encode)
}

const seqEncodeTmpl = `func (v *{{.TypeName}}) Encode(b *runtime.BitBuffer) error {
    runtime.Log.Debugf("Encode {{.TypeName}} bitPos=%d", b.BitLen())
{{- if .Extensible}}
    _hasExtensions := false
    if len(v.UnknownExtensionPayloads) > 0 {
        _hasExtensions = true
    }
    if v.UnknownExtensionRaw.BitLen > 0 {
        _hasExtensions = true
    }
{{- if .HasExt}}
{{- range .ExtFields}}
    _hasExtensions = _hasExtensions || ({{.PresenceCond}})
{{- end}}
    if err := b.EncodeBoolean(_hasExtensions); err != nil {
        return err
    }
{{- else}}
    if err := b.EncodeBoolean(_hasExtensions); err != nil {
        return err
    }
{{- end}}
{{- end}}
{{- range .RootFields}}
{{- if .HasPresence}}
    if err := b.EncodeBoolean({{.PresenceCond}}); err != nil {
        return err
    }
{{- end}}
{{- end}}
{{- range .RootFields}}
{{- if .HasPresence}}
    if {{.PresenceCond}} {
{{.Body}}
    }
{{- else}}
{{.Body}}
{{- end}}
{{- end}}
{{- if .Extensible}}
    if _hasExtensions {
{{- if .ExtEncBody}}
{{.ExtEncBody}}
{{- else}}
        if v.UnknownExtensionRaw.BitLen > 0 {
            for i := int64(0); i < v.UnknownExtensionRaw.BitLen; i++ {
                byteIdx := int(i / 8)
                bitIdx := 7 - int(i%8)
                bit := 0
                if byteIdx < len(v.UnknownExtensionRaw.Data) && (v.UnknownExtensionRaw.Data[byteIdx]&(1<<bitIdx)) != 0 {
                    bit = 1
                }
                b.WriteBit(bit)
            }
        } else {
        _extCount := len(v.UnknownExtensionPayloads)
{{- range $i, $f := .ExtFields}}
        if {{$f.PresenceCond}} && _extCount < {{$i}} + 1 {
            _extCount = {{$i}} + 1
        }
{{- end}}
        if err := b.EncodeExtensionBitmapLength(int64(_extCount)); err != nil {
            return err
        }
        for i := 0; i < _extCount; i++ {
            _present := false
            switch i {
{{- range $i, $f := .ExtFields}}
            case {{$i}}:
                _present = ({{$f.PresenceCond}})
                if !_present && len(v.UnknownExtensionPayloads) > {{$i}} && v.UnknownExtensionPayloads[{{$i}}] != nil {
                    _present = true
                }
{{- end}}
            default:
                _present = len(v.UnknownExtensionPayloads) > i && v.UnknownExtensionPayloads[i] != nil
            }
            if err := b.EncodeBoolean(_present); err != nil {
                return err
            }
        }
{{- range $i, $f := .ExtFields}}
        if {{$f.PresenceCond}} {
            _payload := runtime.NewBitBuffer(b.Codec())
{{$f.Body}}
            if err := _payload.Err(); err != nil {
                return err
            }
            if err := b.EncodeOctetString(_payload.Bytes(), 0, -1); err != nil {
                return err
            }
        } else if len(v.UnknownExtensionPayloads) > {{$i}} && v.UnknownExtensionPayloads[{{$i}}] != nil {
            if err := b.EncodeOctetString(v.UnknownExtensionPayloads[{{$i}}], 0, -1); err != nil {
                return err
            }
        }
{{- end}}
        for i := {{len .ExtFields}}; i < _extCount; i++ {
            if len(v.UnknownExtensionPayloads) <= i || v.UnknownExtensionPayloads[i] == nil {
                continue
            }
            if err := b.EncodeOctetString(v.UnknownExtensionPayloads[i], 0, -1); err != nil {
                return err
            }
        }
        }
{{- end}} {{- /* .ExtEncBody else */}}
    }
{{- end}}
    return nil
}`

var tmplSeqEncode = template.Must(template.New("seqEncode").Parse(seqEncodeTmpl))

// ---------------------------------------------------------------------------
// SEQUENCE Decode template
// ---------------------------------------------------------------------------

// decodeFieldData holds pre-rendered data for a single SEQUENCE field decode.
type decodeFieldData struct {
	Body             string // pre-rendered decode body at 4-space indent
	Name             string // Go field name (exported)
	HasPresence      bool
	PresenceVar      string
	Optional         bool
	Default          bool
	DefaultExpr      string // "v.Xxx = <value>" or "return runtime.ErrConstraintViolation"
	UsesPresenceFlag bool
}

// seqDecodeData is the data passed to the SEQUENCE decode template.
type seqDecodeData struct {
	TypeName              string
	Extensible            bool
	HasExt                bool
	PreserveUnknownExtRaw bool
	UseExtGroups          bool // extension is group-based ([[ ]]), not flat field list
	RootFields            []decodeFieldData
	ExtDecode             string // pre-rendered flat extension decode block (init + decode + validate)
	ExtDecBody            string // pre-rendered per-group extension decode (overrides ExtDecode)
	ExtReset              string
}

const seqDecodeTmpl = `func (v *{{.TypeName}}) Decode(b *runtime.BitBuffer) error {
    runtime.Log.Debugf("Decode {{.TypeName}} bitPos=%d", b.BitLen())
{{- if .Extensible}}
    _hasExtensions, _err := b.DecodeBoolean()
    if _err != nil { return _err }
{{- end}}
{{- range .RootFields}}
{{- if .HasPresence}}
    {{.PresenceVar}}, _err := b.DecodeBoolean()
    if _err != nil { return _err }
{{- end}}
{{- end}}
{{- range .RootFields}}
{{- if .Optional}}
{{- if .UsesPresenceFlag}}
    v.{{.Name}}Present = {{.PresenceVar}}
{{- else}}
    v.{{.Name}} = nil
{{- end}}
    if {{.PresenceVar}} {
{{.Body}}
    }
{{- else if .Default}}
    if {{.PresenceVar}} {
{{.Body}}
    } else {
        {{.DefaultExpr}}
    }
{{- else}}
    {
{{.Body}}
    }
{{- end}}
{{- end}}
{{- if .Extensible}}
{{- if .ExtDecBody}}
    v.UnknownExtensionPayloads = nil
    v.UnknownExtensionRaw = runtime.BitString{}
{{.ExtReset}}
    if _hasExtensions {
{{.ExtDecBody}}
    }
{{- else}}
{{.ExtDecode}}
{{- end}}
{{- end}}
    runtime.Log.Debugf("  {{.TypeName}} done decode bitPos=%d", b.BitLen())
    return nil
}`

var tmplSeqDecode = template.Must(template.New("seqDecode").Parse(seqDecodeTmpl))

// ---------------------------------------------------------------------------
// ENUMERATED templates
// ---------------------------------------------------------------------------

type enumEncodeData struct {
	TypeName   string
	Extensible bool
	RootCount  int // root value count (total for non-extensible, root for extensible)
	RootMax    int // RootCount - 1 (for constrained int upper bound)
}

type enumDecodeData struct {
	TypeName   string
	Extensible bool
	RootCount  int
	RootMax    int
}

const enumEncodeTmpl = `func (v *{{.TypeName}}) Encode(b *runtime.BitBuffer) error {
    runtime.Log.Debugf("Encode {{.TypeName}} bitPos=%d val=%d", b.BitLen(), int64(*v))
{{- if .Extensible}}
    if int(*v) < {{.RootCount}} {
        if err := b.EncodeBoolean(false); err != nil {
            return err
        }
        if err := b.EncodeConstrainedInt(int64(*v), 0, {{.RootMax}}); err != nil {
            return err
        }
        runtime.Log.Debugf("  {{.TypeName}} done encode val=%d bitPos=%d", int64(*v), b.BitLen())
    } else {
        if err := b.EncodeBoolean(true); err != nil {
            return err
        }
        if err := b.EncodeNormallySmallLength(int64(*v) - {{.RootCount}}); err != nil {
            return err
        }
        runtime.Log.Debugf("  {{.TypeName}} done encode val=%d bitPos=%d", int64(*v), b.BitLen())
    }
    return nil
{{- else}}
    if err := b.EncodeEnumerated(int64(*v), {{.RootCount}}); err != nil {
        return err
    }
    runtime.Log.Debugf("  {{.TypeName}} done encode val=%d bitPos=%d", int64(*v), b.BitLen())
    return nil
{{- end}}
}`

const enumDecodeTmpl = `func (v *{{.TypeName}}) Decode(b *runtime.BitBuffer) error {
    runtime.Log.Debugf("Decode {{.TypeName}} bitPos=%d", b.BitLen())
{{- if .Extensible}}
    _ext, _err := b.DecodeBoolean()
    if _err != nil { return _err }
    if _ext {
        _ns, _err := b.DecodeNormallySmallLength()
        if _err != nil { return _err }
        *v = {{.TypeName}}({{.RootCount}} + _ns)
        runtime.Log.Debugf("  {{.TypeName}} done val=%d bitPos=%d", int64(*v), b.BitLen())
    } else {
        _ci, _err := b.DecodeConstrainedInt(0, {{.RootMax}})
        if _err != nil { return _err }
        *v = {{.TypeName}}(_ci)
        runtime.Log.Debugf("  {{.TypeName}} done val=%d bitPos=%d", int64(*v), b.BitLen())
    }
    return b.Err()
{{- else}}
    _tmp, _err := b.DecodeEnumerated({{.RootCount}})
    if _err != nil { return _err }
    *v = {{.TypeName}}(_tmp)
    runtime.Log.Debugf("  {{.TypeName}} done val=%d bitPos=%d", int64(*v), b.BitLen())
    return b.Err()
{{- end}}
}`

var tmplEnumEncode = template.Must(template.New("enumEncode").Parse(enumEncodeTmpl))
var tmplEnumDecode = template.Must(template.New("enumDecode").Parse(enumDecodeTmpl))

// ---------------------------------------------------------------------------
// SEQUENCE OF template
// ---------------------------------------------------------------------------

type sequenceOfData struct {
	TypeName   string
	ElemType   string
	SliceType  string // "[]" + ElemType, for make()
	MinS       int
	MaxS       int
	MinSRef    string
	MaxSRef    string
	HasRange   bool // minS >= 0 && maxS >= 0
	HasMin     bool // constraints != nil && minS >= 0 (semi-constrained)
	EncBody    string
	DecBody    string
	Extensible bool
}

const seqOfTmpl = `// {{.TypeName}} is a SEQUENCE OF type
type {{.TypeName}} []{{.ElemType}}

func (v *{{.TypeName}}) Encode(b *runtime.BitBuffer) error {
    runtime.Log.Debugf("Encode {{.TypeName}} count=%d bitPos=%d", len(*v), b.BitLen())
    return runtime.EncodeList(b, []{{.ElemType}}(*v), {{if .MinSRef}}{{.MinSRef}}{{else}}{{.MinS}}{{end}}, {{if .MaxSRef}}{{.MaxSRef}}{{else}}{{.MaxS}}{{end}}, {{.Extensible}}, func(b *runtime.BitBuffer, item *{{.ElemType}}) error {
{{.EncBody}}
    return nil
    })
}

func (v *{{.TypeName}}) Decode(b *runtime.BitBuffer) error {
    runtime.Log.Debugf("Decode {{.TypeName}} bitPos=%d", b.BitLen())
    data, err := runtime.DecodeList(b, {{if .MinSRef}}{{.MinSRef}}{{else}}{{.MinS}}{{end}}, {{if .MaxSRef}}{{.MaxSRef}}{{else}}{{.MaxS}}{{end}}, {{.Extensible}}, func(b *runtime.BitBuffer, item *{{.ElemType}}) error {
{{.DecBody}}
    return nil
    })
    *v = {{.TypeName}}(data)
    return err
}`

var tmplSeqOf = template.Must(template.New("seqOf").Parse(seqOfTmpl))

// ---------------------------------------------------------------------------
// CHOICE templates
// ---------------------------------------------------------------------------

// choiceEncData is for non-extensible or extensible-without-ext-fields CHOICE encode.
type choiceEncData struct {
	TypeName    string
	Extensible  bool
	TotalCount  int
	N           int
	EncodeCases []string // pre-rendered case blocks for root field encode
}

// choiceDecData is for non-extensible or extensible-without-ext-fields CHOICE decode.
type choiceDecData struct {
	TypeName    string
	Extensible  bool
	N           int
	DecodeCases []string // pre-rendered case blocks for root field decode
}

type choiceEncExtData struct {
	TypeName  string
	RootCount int
	N         int
	ExtCount  int
	RootCases []string // pre-rendered case blocks for root field encode
	ExtCases  []string // pre-rendered case blocks for ext field encode (open type to _payload)
}

type choiceDecExtData struct {
	TypeName  string
	RootCount int
	N         int
	ExtCount  int
	RootCases []string // pre-rendered case blocks for root field decode
	ExtCases  []string // pre-rendered case blocks for ext field decode (from _payload)
}

// The choice index is a bit-field (X.691 #23): nothing is emitted between it and
// the chosen alternative. Any padding the alternative needs is emitted by the
// alternative's own encoder, because alignment in APER is a property of the
// individual encoding step, not of the CHOICE. Do not "helpfully" align here:
// alternatives that start with a bit-field (an extensible ENUMERATED behind a
// Cause-style CHOICE, for instance) must follow the index with no padding.
const choiceEncSimpleTmpl = `func (v *{{.TypeName}}) Encode(b *runtime.BitBuffer) error {
    runtime.Log.Debugf("Encode {{.TypeName}} bitPos=%d", b.BitLen())
{{- if .Extensible}}
    if len(v.UnknownExtensionValue) > 0 {
        if err := b.EncodeBoolean(true); err != nil {
            return err
        }
        if err := b.EncodeNormallySmallLength(v.UnknownExtensionIndex); err != nil {
            return err
        }
        return b.EncodeOctetString(v.UnknownExtensionValue, 0, -1)
    }
{{- end}}
    if v.Present < 1 || v.Present > {{.TotalCount}} {
{{- if .Extensible}}
        return runtime.ErrConstraintViolation
{{- else}}
        return runtime.ErrConstraintViolation
{{- end}}
    }
{{- if .Extensible}}
    if err := b.EncodeBoolean(false); err != nil {
        return err
    }
{{- end}}
    if err := b.EncodeEnumerated(int64(v.Present-1), {{.N}}); err != nil {
        return err
    }
    switch v.Present {
{{- range .EncodeCases}}
{{.}}
{{- end}}
    }
    return nil
}`

const choiceEncExtTmpl = `func (v *{{.TypeName}}) Encode(b *runtime.BitBuffer) error {
    runtime.Log.Debugf("Encode {{.TypeName}} bitPos=%d", b.BitLen())
    if len(v.UnknownExtensionValue) > 0 {
        if err := b.EncodeBoolean(true); err != nil {
            return err
        }
        if err := b.EncodeNormallySmallLength(v.UnknownExtensionIndex); err != nil {
            return err
        }
        return b.EncodeOctetString(v.UnknownExtensionValue, 0, -1)
    }
    if v.Present < 1 || v.Present > {{.RootCount | add .ExtCount}} {
        return runtime.ErrConstraintViolation
    }
    if v.Present <= {{.RootCount}} {
        if err := b.EncodeBoolean(false); err != nil {
            return err
        }
        if err := b.EncodeEnumerated(int64(v.Present-1), {{.N}}); err != nil {
            return err
        }
    } else {
        _extIdx := int(v.Present) - {{.RootCount}} - 1
        if err := b.EncodeBoolean(true); err != nil {
            return err
        }
        if err := b.EncodeNormallySmallLength(int64(_extIdx)); err != nil {
            return err
        }
        _payload := runtime.NewBitBuffer(b.Codec())
        switch v.Present {
{{- range .ExtCases}}
{{.}}
{{- end}}
        }
        if err := _payload.Err(); err != nil {
            return err
        }
        if err := b.EncodeOctetString(_payload.Bytes(), 0, -1); err != nil {
            return err
        }
    }
    switch v.Present {
{{- range .RootCases}}
{{.}}
{{- end}}
    }
    return nil
}`

const choiceDecSimpleTmpl = `func (v *{{.TypeName}}) Decode(b *runtime.BitBuffer) error {
    runtime.Log.Debugf("Decode {{.TypeName}} bitPos=%d", b.BitLen())
{{- if .Extensible}}
    _ext, _err := b.DecodeBoolean()
    if _err != nil { return _err }
    if _ext {
        _extIdx, _err := b.DecodeNormallySmallLength()
        if _err != nil { return _err }
        _data, _err := b.DecodeOctetString(0, -1)
        if _err != nil { return _err }
        v.Present = {{.TypeName}}PresentNothing
        v.UnknownExtensionIndex = _extIdx
        v.UnknownExtensionValue = append(v.UnknownExtensionValue[:0], _data...)
        return b.Err()
    }
{{- end}}
    _tmp, _err := b.DecodeEnumerated({{.N}})
    if _err != nil { return _err }
    idx := _tmp + 1
    v.Present = {{.TypeName}}Present(idx)
    switch v.Present {
{{- range .DecodeCases}}
{{.}}
{{- end}}
    }
    return nil
}`

const choiceDecExtTmpl = `func (v *{{.TypeName}}) Decode(b *runtime.BitBuffer) error {
    runtime.Log.Debugf("Decode {{.TypeName}} bitPos=%d", b.BitLen())
    _ext, _err := b.DecodeBoolean()
    if _err != nil { return _err }
    if _ext {
        _extIdx, _err := b.DecodeNormallySmallLength()
        if _err != nil { return _err }
        _data, _err := b.DecodeOctetString(0, -1)
        if _err != nil { return _err }
        if _extIdx >= {{.ExtCount}} {
            v.Present = {{.TypeName}}PresentNothing
            v.UnknownExtensionIndex = _extIdx
            v.UnknownExtensionValue = append(v.UnknownExtensionValue[:0], _data...)
            return b.Err()
        }
        _payload := runtime.NewBitBufferFromBytes(_data, b.Codec())
        switch _extIdx {
{{- range .ExtCases}}
{{.}}
{{- end}}
        }
        if err := _payload.Err(); err != nil {
            return err
        }
        return b.Err()
    }
    _tmp, _err := b.DecodeEnumerated({{.N}})
    if _err != nil { return _err }
    idx := _tmp + 1
    v.Present = {{.TypeName}}Present(idx)
    switch v.Present {
{{- range .RootCases}}
{{.}}
{{- end}}
    }
    return nil
}`

var tmplChoiceEncSimple = template.Must(template.New("choiceEncSimple").Parse(choiceEncSimpleTmpl))
var tmplChoiceEncExt = template.Must(template.New("choiceEncExt").Funcs(template.FuncMap{"add": func(a, b int) int { return a + b }}).Parse(choiceEncExtTmpl))
var tmplChoiceDecSimple = template.Must(template.New("choiceDecSimple").Parse(choiceDecSimpleTmpl))
var tmplChoiceDecExt = template.Must(template.New("choiceDecExt").Parse(choiceDecExtTmpl))

// ---------------------------------------------------------------------------
// Render helpers for structured type templates
// ---------------------------------------------------------------------------

func (g *goGen) renderEnumEncode(data enumEncodeData) string {
	return g.renderTemplate("enumEncode", tmplEnumEncode, data)
}

func (g *goGen) renderEnumDecode(data enumDecodeData) string {
	return g.renderTemplate("enumDecode", tmplEnumDecode, data)
}

// renderSeqEncode renders the SEQUENCE Encode function using the template.
func (g *goGen) renderSeqEncode(data seqEncodeData) string {
	return g.renderTemplate("seqEncode", tmplSeqEncode, data)
}

// renderSeqDecode renders the SEQUENCE Decode function using the template.
func (g *goGen) renderSeqDecode(data seqDecodeData) string {
	return g.renderTemplate("seqDecode", tmplSeqDecode, data)
}

func (g *goGen) renderSeqOf(data sequenceOfData) string {
	return g.renderTemplate("seqOf", tmplSeqOf, data)
}

func (g *goGen) renderChoiceEncSimple(data choiceEncData) string {
	return g.renderTemplate("choiceEncSimple", tmplChoiceEncSimple, data)
}

func (g *goGen) renderChoiceEncExt(data choiceEncExtData) string {
	return g.renderTemplate("choiceEncExt", tmplChoiceEncExt, data)
}

func (g *goGen) renderChoiceDecSimple(data choiceDecData) string {
	return g.renderTemplate("choiceDecSimple", tmplChoiceDecSimple, data)
}

func (g *goGen) renderChoiceDecExt(data choiceDecExtData) string {
	return g.renderTemplate("choiceDecExt", tmplChoiceDecExt, data)
}
