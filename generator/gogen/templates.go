package gogen

import (
	"fmt"
	"strings"
	"text/template"

	"codeup.aliyun.com/radionxt/Asn1Codec/ast"
	"codeup.aliyun.com/radionxt/Asn1Codec/generator/semantic"
)

func (g *goGen) renderTemplate(name string, tmpl *template.Template, data any) string {
	var buf strings.Builder
	if err := tmpl.Execute(&buf, data); err != nil {
		if g.err == nil {
			g.err = fmt.Errorf("%s template error: %w", name, err)
		}
		return ""
	}
	return buf.String()
}

// emitTemplate inserts multi-line rendered template output into g.lines.
func (g *goGen) emitTemplate(rendered string) {
	for _, line := range strings.Split(rendered, "\n") {
		g.lines = append(g.lines, line)
	}
}

// captureEmit temporarily redirects g.lines to capture emit output.
func (g *goGen) captureEmit(f func()) string {
	saved := g.lines
	g.lines = nil
	f()
	result := strings.Join(g.lines, "\n")
	g.lines = saved
	return result
}

// ---------------------------------------------------------------------------
// Field-level pre-render helpers
// ---------------------------------------------------------------------------

// rootFieldEncodeBody pre-renders the encode body for a root SEQUENCE field.
func (g *goGen) rootFieldEncodeBody(f ast.Field, ownerName string) string {
	return g.captureEmit(func() { g.emitEncodeField(f, ownerName) })
}

// extFieldEncodeBody pre-renders the encode body for an extension SEQUENCE field
// using _payload as the buffer and 12-space indent.
func (g *goGen) extFieldEncodeBody(f ast.Field, ownerName string) string {
	return g.captureEmit(func() {
		goName := semantic.ToGoExportedName(f.Name)
		goType, isSlice := g.sem.ContainerFieldTypeName(f, ownerName)
		if isSlice {
			var elemType *ast.Type
			if f.Type.Kind == ast.KindSequenceOf {
				elemType = f.Type.ElementType
			}
			g.emitSequenceOfEncodeTo("v."+goName, goType, elemType, g.sem.ResolveContainerConstraints(f.Type), "_payload", "            ")
		} else {
			g.emitEncodeFieldValueTo("v."+goName, f.Type, "_payload", "            ")
		}
	})
}

// rootFieldDecodeBody pre-renders the decode body for a root SEQUENCE field.
func (g *goGen) rootFieldDecodeBody(f ast.Field, ownerName string) string {
	return g.captureEmit(func() { g.emitDecodeField(f, ownerName) })
}

// renderExtDecode pre-renders the entire extension decode block (init + decode + validate).
func (g *goGen) renderExtDecode(extFields []ast.Field, preserveUnknownExtRaw bool, ownerName string) string {
	return g.captureEmit(func() {
		g.emit("    v.UnknownExtensionPayloads = nil")
		g.emit("    v.UnknownExtensionRaw = runtime.BitString{}")
		for i, f := range extFields {
			goName := semantic.ToGoExportedName(f.Name)
			if f.Optional {
				if g.sequenceFieldUsesPresenceFlag(f) {
					g.emit("    v.%sPresent = false", goName)
				} else {
					g.emit("    v.%s = nil", goName)
				}
			}
			if f.Default {
				if expr, ok := g.defaultValueExpr(f); ok {
					g.emit("    v.%s = %s", goName, expr)
				}
			}
			if !f.Optional && !f.Default {
				g.emit("    _extSeen%d := false", i)
			}
		}
		g.emit("    if _hasExtensions {")
		g.emit("        extStartBit := b.BitLen()")
		g.emit("        if len(b.Bytes())*8-b.BitLen() < 8 {")
		g.emit("            v.UnknownExtensionRaw = runtime.BitString{}")
		g.emit("            return runtime.ErrBufferUnderflow")
		g.emit("        }")
		g.emit("        _extCountTmp, _err := b.DecodeExtensionBitmapLength()")
		g.emit("        if _err != nil { return _err }")
		g.emit("        _extCount := int(_extCountTmp)")
		g.emit("        if _extCount > int(len(b.Bytes())*8-b.BitLen()) {")
		g.emit("            v.UnknownExtensionRaw = runtime.BitString{}")
		g.emit("            return runtime.ErrBufferUnderflow")
		g.emit("        }")
		g.emit("        v.UnknownExtensionPayloads = make([][]byte, _extCount)")
		g.emit("        _extPresent := make([]bool, _extCount)")
		g.emit("        for i := 0; i < _extCount; i++ {")
		g.emit("            _extTmp, _err := b.DecodeBoolean()")
		g.emit("            if _err != nil { return _err }")
		g.emit("            _extPresent[i] = _extTmp")
		g.emit("        }")
		g.emit("        for i := 0; i < _extCount; i++ {")
		g.emit("            if !_extPresent[i] {")
		g.emit("                continue")
		g.emit("            }")
		g.emit("            _data, _err := b.DecodeOctetString(0, -1)")
		g.emit("            if _err != nil { return _err }")
		g.emit("            if len(_data) == 0 {")
		g.emit("                v.UnknownExtensionPayloads[i] = []byte{}")
		g.emit("                continue")
		g.emit("            }")
		g.emit("            if i >= %d {", len(extFields))
		g.emit("                v.UnknownExtensionPayloads[i] = append(v.UnknownExtensionPayloads[i][:0], _data...)")
		g.emit("                continue")
		g.emit("            }")
		g.emit("            _payload := runtime.NewBitBufferFromBytes(_data, b.Codec())")
		g.emit("            switch i {")
		for i, f := range extFields {
			goName := semantic.ToGoExportedName(f.Name)
			goType, isSlice := g.sem.ContainerFieldTypeName(f, ownerName)
			g.emit("            case %d:", i)
			if !f.Optional && !f.Default {
				g.emit("                _extSeen%d = true", i)
			}
			if f.Optional && g.sequenceFieldUsesPresenceFlag(f) {
				g.emit("                v.%sPresent = true", goName)
			}
			if isSlice {
				var elemType *ast.Type
				if f.Type.Kind == ast.KindSequenceOf {
					elemType = f.Type.ElementType
				}
				g.emitSequenceOfDecodeFrom("v."+goName, goType, elemType, g.sem.ResolveContainerConstraints(f.Type), "_payload", "                ")
			} else {
				g.emitDecodeFieldValueFrom("v."+goName, f.Type, "_payload", "                ")
			}
		}
		g.emit("            }")
		g.emit("            if err := _payload.Err(); err != nil {")
		g.emit("                return err")
		g.emit("            }")
		g.emit("        }")
		g.emit("        extEndBit := b.BitLen()")
		g.emit("        raw := make([]byte, (extEndBit-extStartBit+7)/8)")
		g.emit("        for i := extStartBit; i < extEndBit; i++ {")
		g.emit("            bit := (b.Bytes()[i/8] >> (7 - uint(i%%8))) & 1")
		g.emit("            if bit != 0 {")
		g.emit("                raw[(i-extStartBit)/8] |= 1 << (7 - uint((i-extStartBit)%%8))")
		g.emit("            }")
		g.emit("        }")
		g.emit("        v.UnknownExtensionRaw = runtime.BitString{Data: raw, BitLen: int64(extEndBit - extStartBit)}")
		g.emit("    }")
		for i, f := range extFields {
			if !f.Optional && !f.Default {
				g.emit("    if _extSeen%d == false && _hasExtensions {", i)
				g.emit("        return runtime.ErrConstraintViolation")
				g.emit("    }")
			}
		}
	})
}

// renderExtEncodeGroups generates per-group extension encode body.
// Each extension group has its own presence bit, then per-field presence bits (for optional fields)
// and inline field values (X.691 Section 18).
// When UnknownExtensionRaw is present (from roundtrip), raw bits are written directly.
func (g *goGen) legacyRenderExtEncodeGroups(extGroups [][]int, rootCount int, fields []ast.Field, ownerName string) string {
	return g.captureEmit(func() {
		// Raw-bit fallback: if raw data preserved from previous decode, write it directly
		g.emit("    if v.UnknownExtensionRaw.BitLen > 0 {")
		g.emit("        for i := int64(0); i < v.UnknownExtensionRaw.BitLen; i++ {")
		g.emit("            byteIdx := int(i / 8)")
		g.emit("            bitIdx := 7 - int(i%%8)")
		g.emit("            bit := 0")
		g.emit("            if byteIdx < len(v.UnknownExtensionRaw.Data) && (v.UnknownExtensionRaw.Data[byteIdx]&(1<<bitIdx)) != 0 {")
		g.emit("                bit = 1")
		g.emit("            }")
		g.emit("            b.WriteBit(bit)")
		g.emit("        }")
		g.emit("    } else {")
		// Per-group encode
		for gi, group := range extGroups {
			var conditions []string
			for _, idx := range group {
				f := fields[idx]
				conditions = append(conditions, g.sequenceFieldPresenceCondition(f))
			}
			groupCond := strings.Join(conditions, " || ")
			g.emit("        _group%dPresent := %s", gi, groupCond)
			g.emit("        if err := b.EncodeBoolean(_group%dPresent); err != nil { return err }", gi)
			g.emit("        if _group%dPresent {", gi)
			for _, idx := range group {
				f := fields[idx]
				goName := semantic.ToGoExportedName(f.Name)
				if f.Optional && g.sequenceFieldUsesPresenceFlag(f) {
					g.emit("            if err := b.EncodeBoolean(v.%sPresent); err != nil { return err }", goName)
					g.emit("            if v.%sPresent {", goName)
					g.emitEncodeFieldValueTo("v."+goName, f.Type, "b", "                ")
					g.emit("            }")
				} else if f.Optional {
					g.emit("            if err := b.EncodeBoolean(v.%s != nil); err != nil { return err }", goName)
					g.emit("            if v.%s != nil {", goName)
					g.emitEncodeFieldValueTo("*v."+goName, f.Type, "b", "                ")
					g.emit("            }")
				} else if f.Default {
					cond := g.sequenceFieldPresenceCondition(f)
					g.emit("            if err := b.EncodeBoolean(%s); err != nil { return err }", cond)
					g.emit("            if %s {", cond)
					g.emitEncodeFieldValueTo("v."+goName, f.Type, "b", "                ")
					g.emit("            }")
				} else {
					g.emitEncodeFieldValueTo("v."+goName, f.Type, "b", "            ")
				}
			}
			g.emit("        }")
		}
		g.emit("    }")
	})
}

// renderExtDecodeGroups generates per-group extension decode body.
// Each group gets a presence bit, then per-field decode for present groups.
// After all known groups, remaining bits are saved as UnknownExtensionRaw.
func (g *goGen) legacyRenderExtDecodeGroups(extGroups [][]int, rootCount int, fields []ast.Field, ownerName string) string {
	return g.captureEmit(func() {
		// Init UnknownExtensionPayloads and reset group field defaults
		g.emit("    v.UnknownExtensionPayloads = nil")
		for _, group := range extGroups {
			for _, idx := range group {
				f := fields[idx]
				goName := semantic.ToGoExportedName(f.Name)
				if f.Optional {
					if g.sequenceFieldUsesPresenceFlag(f) {
						g.emit("    v.%sPresent = false", goName)
					} else {
						g.emit("    v.%s = nil", goName)
					}
				}
				if f.Default {
					if expr, ok := g.defaultValueExpr(f); ok {
						g.emit("    v.%s = %s", goName, expr)
					}
				}
			}
		}
		// Track extension start for UnknownExtensionRaw roundtrip preservation
		g.emit("    extStartBit := b.BitLen()")
		// Per-group decode
		for gi, group := range extGroups {
			g.emit("    _group%dPresent, _err := b.DecodeBoolean()", gi)
			g.emit("    if _err != nil { return _err }")
			g.emit("    if _group%dPresent {", gi)
			for _, idx := range group {
				f := fields[idx]
				goName := semantic.ToGoExportedName(f.Name)
				if f.Optional && g.sequenceFieldUsesPresenceFlag(f) {
					g.emit("        v.%sPresent, _err = b.DecodeBoolean()", goName)
					g.emit("        if _err != nil { return _err }")
					g.emit("        if v.%sPresent {", goName)
					g.emitDecodeFieldValueFrom("v."+goName, f.Type, "b", "            ")
					g.emit("        }")
				} else if f.Optional {
					g.emit("        _fPresent, _err := b.DecodeBoolean()")
					g.emit("        if _err != nil { return _err }")
					g.emit("        if _fPresent {")
					goType := g.sem.FieldTypeName(f.Type)
					g.emit("            v.%s = new(%s)", goName, goType)
					g.emitDecodeFieldValueFrom("*v."+goName, f.Type, "b", "            ")
					g.emit("        } else {")
					g.emit("            v.%s = nil", goName)
					g.emit("        }")
				} else if f.Default {
					g.emit("        _fPresent, _err := b.DecodeBoolean()")
					g.emit("        if _err != nil { return _err }")
					g.emit("        if _fPresent {")
					g.emitDecodeFieldValueFrom("v."+goName, f.Type, "b", "            ")
					g.emit("        } else {")
					g.emit("            %s", g.defaultCaseBody(f))
					g.emit("        }")
				} else {
					g.emitDecodeFieldValueFrom("v."+goName, f.Type, "b", "        ")
				}
			}
			g.emit("    }")
		}
		// Save the extension group region as UnknownExtensionRaw for roundtrip fidelity.
		// This preserves the group presence bits so the encoder reproduces them faithfully.
		// IMPORTANT: This captures the bit region from extStartBit to current position,
		// which includes all group presence bits. The encoder's raw-bit-fallback path
		// will write these bits back when UnknownExtensionRaw.BitLen > 0.
		// Without this, the encoder would set _hasExtensions=false when all group fields
		// are absent, breaking roundtrip with data that had _hasExtensions=true.
		g.emit("    extEndBit := b.BitLen()")
		g.emit("    if extEndBit > extStartBit {")
		g.emit("        raw := make([]byte, (extEndBit-extStartBit+7)/8)")
		g.emit("        for i := extStartBit; i < extEndBit; i++ {")
		g.emit("            bit := (b.Bytes()[i/8] >> (7 - uint(i%%8))) & 1")
		g.emit("            if bit != 0 {")
		g.emit("                raw[(i-extStartBit)/8] |= 1 << (7 - uint((i-extStartBit)%%8))")
		g.emit("            }")
		g.emit("        }")
		g.emit("        v.UnknownExtensionRaw = runtime.BitString{Data: raw, BitLen: int64(extEndBit - extStartBit)}")
		g.emit("    }")
	})
}

func (g *goGen) sequenceTrailingRawFieldName(f ast.Field) string {
	return semantic.ToGoExportedName(f.Name) + "Raw"
}

func (g *goGen) trailingRawFieldEncodeBody(f ast.Field) string {
	rawField := g.sequenceTrailingRawFieldName(f)
	return g.captureEmit(func() {
		g.emit("        runtime.Log.Debugf(\"encode field %s bitPos=%%d\", b.BitLen())", semantic.ToGoExportedName(f.Name))
		g.emit("        for i := int64(0); i < v.%s.BitLen; i++ {", rawField)
		g.emit("            byteIdx := int(i / 8)")
		g.emit("            bitIdx := 7 - int(i%%8)")
		g.emit("            bit := 0")
		g.emit("            if byteIdx < len(v.%s.Data) && (v.%s.Data[byteIdx]&(1<<bitIdx)) != 0 {", rawField, rawField)
		g.emit("                bit = 1")
		g.emit("            }")
		g.emit("            b.WriteBit(bit)")
		g.emit("        }")
	})
}

func (g *goGen) trailingRawFieldDecodeBody(f ast.Field) string {
	rawField := g.sequenceTrailingRawFieldName(f)
	return g.captureEmit(func() {
		g.emit("        runtime.Log.Debugf(\"decode field %s bitPos=%%d\", b.BitLen())", semantic.ToGoExportedName(f.Name))
		g.emit("        remainingBits := len(b.Bytes())*8 - b.BitLen()")
		g.emit("        if remainingBits > 0 {")
		g.emit("            raw := make([]byte, (remainingBits+7)/8)")
		g.emit("            for i := 0; i < remainingBits; i++ {")
		g.emit("                bit, _err := b.ReadBit()")
		g.emit("                if _err != nil {")
		g.emit("                    return _err")
		g.emit("                }")
		g.emit("                if bit != 0 {")
		g.emit("                    raw[i/8] |= 1 << (7 - uint(i%%8))")
		g.emit("                }")
		g.emit("            }")
		g.emit("            v.%s = runtime.BitString{Data: raw, BitLen: int64(remainingBits)}", rawField)
		g.emit("        } else {")
		g.emit("            v.%s = runtime.BitString{}", rawField)
		g.emit("        }")
	})
}

// defaultCaseBody generates the else-branch for a field with DEFAULT.
func (g *goGen) defaultCaseBody(f ast.Field) string {
	if expr, ok := g.defaultValueExpr(f); ok {
		return fmt.Sprintf("v.%s = %s", semantic.ToGoExportedName(f.Name), expr)
	}
	return "return runtime.ErrConstraintViolation"
}
