package gogen

import (
	"strings"

	"codeup.aliyun.com/radionxt/Asn1Codec/ast"
	"codeup.aliyun.com/radionxt/Asn1Codec/generator/semantic"
)

func payloadBody(body string) string {
	body = strings.ReplaceAll(body, "b.", "_payload.")
	return strings.ReplaceAll(body, "(b)", "(_payload)")
}

func (g *goGen) renderExtEncodeGroups(groups [][]int, explicit []bool, fields []ast.Field, owner string) string {
	return g.captureEmit(func() {
		g.emit("    _extCount := %d", len(groups))
		g.emit("    if len(v.UnknownExtensionPayloads) > _extCount { _extCount = len(v.UnknownExtensionPayloads) }")
		g.emit("    _extPayloads := make([][]byte, _extCount)")
		g.emit("    copy(_extPayloads, v.UnknownExtensionPayloads)")
		for i, group := range groups {
			var conditions []string
			for _, idx := range group {
				conditions = append(conditions, g.sequenceFieldPresenceCondition(fields[idx]))
			}
			cond := strings.Join(conditions, " || ")
			if cond == "" {
				cond = "false"
			}
			g.emit("    if %s {", cond)
			g.emit("        _payload := runtime.NewBitBuffer(b.Codec())")
			if semantic.GroupExplicit(explicit, i) {
				for _, idx := range group {
					f := fields[idx]
					if g.sequenceFieldHasPresenceBit(f) {
						g.emit("        if err := _payload.EncodeBoolean(%s); err != nil { return err }", g.sequenceFieldPresenceCondition(f))
					}
				}
			}
			for _, idx := range group {
				f := fields[idx]
				if semantic.GroupExplicit(explicit, i) && g.sequenceFieldHasPresenceBit(f) {
					g.emit("        if %s {", g.sequenceFieldPresenceCondition(f))
				}
				g.emit("        {")
				g.emitTemplate(payloadBody(g.rootFieldEncodeBody(f, owner)))
				g.emit("        }")
				if semantic.GroupExplicit(explicit, i) && g.sequenceFieldHasPresenceBit(f) {
					g.emit("        }")
				}
			}
			g.emit("        _extPayloads[%d] = _payload.Bytes()", i)
			g.emit("        if _extPayloads[%d] == nil { _extPayloads[%d] = []byte{0} }", i, i)
			g.emit("    }")
		}
		g.emit("    if err := b.EncodeExtensionBitmapLength(int64(_extCount)); err != nil { return err }")
		g.emit("    for _, data := range _extPayloads { if err := b.EncodeBoolean(data != nil); err != nil { return err } }")
		g.emit("    for _, data := range _extPayloads { if data != nil { if err := b.EncodeOctetString(data, 0, -1); err != nil { return err } } }")
	})
}

func (g *goGen) renderExtDecodeGroups(groups [][]int, explicit []bool, fields []ast.Field, owner string) string {
	return g.captureEmit(func() {
		g.emit("    _extCount, _err := b.DecodeExtensionBitmapLength()")
		g.emit("    if _err != nil { return _err }")
		g.emit("    if _extCount > int64(b.RemainingBits()) { return runtime.ErrBufferUnderflow }")
		g.emit("    if err := runtime.CheckSliceAllocation[[]byte](b, _extCount); err != nil { return err }")
		g.emit("    v.UnknownExtensionPayloads = make([][]byte, int(_extCount))")
		g.emit("    _extPresent := make([]bool, int(_extCount))")
		g.emit("    for i := range _extPresent { _extPresent[i], _err = b.DecodeBoolean(); if _err != nil { return _err } }")
		g.emit("    for i, present := range _extPresent {")
		g.emit("        if !present { continue }")
		g.emit("        _data, _err := b.DecodeOctetString(0, -1); if _err != nil { return _err }")
		g.emit("        _payload := b.NewChildBuffer(_data)")
		g.emit("        switch i {")
		for i, group := range groups {
			g.emit("        case %d:", i)
			if semantic.GroupExplicit(explicit, i) {
				for j, idx := range group {
					f := fields[idx]
					if g.sequenceFieldHasPresenceBit(f) {
						g.emit("            _p%d, _err := _payload.DecodeBoolean(); if _err != nil { return _err }", j)
					}
				}
			}
			for j, idx := range group {
				f := fields[idx]
				name := semantic.ToGoExportedName(f.Name)
				if semantic.GroupExplicit(explicit, i) && g.sequenceFieldHasPresenceBit(f) {
					if g.sequenceFieldUsesPresenceFlag(f) {
						g.emit("            v.%sPresent = _p%d", name, j)
					}
					g.emit("            if _p%d {", j)
				} else if f.Optional && g.sequenceFieldUsesPresenceFlag(f) {
					g.emit("            v.%sPresent = true", name)
				}
				g.emit("            {")
				g.emitTemplate(payloadBody(g.rootFieldDecodeBody(f, owner)))
				g.emit("            }")
				if semantic.GroupExplicit(explicit, i) && g.sequenceFieldHasPresenceBit(f) {
					g.emit("            }")
				}
			}
		}
		g.emit("        default: v.UnknownExtensionPayloads[i] = _data")
		g.emit("        }")
		g.emit("    }")
	})
}

func (g *goGen) resetExtensionFields(fields []ast.Field) string {
	return g.captureEmit(func() {
		for _, f := range fields {
			name := semantic.ToGoExportedName(f.Name)
			if f.Optional && g.sequenceFieldUsesPresenceFlag(f) {
				g.emit("v.%sPresent = false", name)
			}
			if f.Default {
				if expr, ok := g.defaultValueExpr(f); ok {
					g.emit("v.%s = %s", name, expr)
				}
			}
		}
	})
}
