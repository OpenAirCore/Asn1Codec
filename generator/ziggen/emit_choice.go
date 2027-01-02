package ziggen

import (
	"fmt"
	"strings"

	"github.com/OpenAirCore/Asn1Codec/ast"
	"github.com/OpenAirCore/Asn1Codec/generator/semantic"
)

type choiceBranch struct {
	storage   string
	isPointer bool
	isVoid    bool
	isSlice   bool
	baseType  string
	zi        zigFieldInfo
}

func (z *zigGen) choiceBranchFor(zi zigFieldInfo) choiceBranch {
	b := choiceBranch{zi: zi}
	if zi.isContaining {
		b.storage = "*" + zigTypeRefQ(zi.containingTyp)
		b.isPointer = true
		b.baseType = zi.containingTyp
		return b
	}
	if zi.tableIESet != "" {
		b.storage = zi.baseType
		b.isSlice = true
		b.baseType = zi.baseType
		return b
	}
	if zi.inlineSynth != "" {
		b.storage = "*" + zi.baseType
		b.isPointer = true
		b.baseType = zi.baseType
		return b
	}
	if zi.isSeqOf {
		b.storage = zi.baseType
		b.isSlice = true
		b.baseType = zi.baseType
		return b
	}
	switch zi.f.Type.Kind {
	case ast.KindNull:
		b.storage = "void"
		b.isVoid = true
	case ast.KindRef:
		if semantic.BuiltinGoType(zi.f.Type.Name) != "" || z.refUsesValueStorage(zi.f.Type.Name) {
			b.storage = zi.baseType
			b.baseType = zi.baseType
		} else {
			b.storage = "*" + zi.baseType
			b.isPointer = true
			b.baseType = zi.baseType
		}
	case ast.KindClassRef:
		b.storage = "*" + zi.baseType
		b.isPointer = true
		b.baseType = zi.baseType
	case ast.KindInteger, ast.KindBoolean, ast.KindOctetString, ast.KindBitString, ast.KindEnumerated,
		ast.KindPrintableString, ast.KindVisibleString, ast.KindUTF8String, ast.KindIA5String, ast.KindNumericString:
		b.storage = zi.baseType
		b.baseType = zi.baseType
	default:
		b.storage = "*" + zi.baseType
		b.isPointer = true
		b.baseType = zi.baseType
	}
	return b
}

func (z *zigGen) emitZigChoice(b *zbuf, a *ast.Assignment, tname string) {
	infos := z.buildFieldInfos(a.Name, a.Type)
	rootCount := len(a.Type.Fields)
	if a.Type.Extensible && a.Type.RootFieldCount > 0 && a.Type.RootFieldCount <= len(a.Type.Fields) {
		rootCount = a.Type.RootFieldCount
	}
	rootInfos := infos[:rootCount]
	extInfos := infos[rootCount:]
	b.add("// %s is a CHOICE type", a.Name)
	if a.Type.Extensible {
		b.add("pub const %sUnknownExtension = struct {", tname)
		b.add("    index: i64 = 0,")
		b.add("    value: []u8 = &.{},")
		b.add("};")
		b.add("")
	}
	b.add("pub const %s = union(enum) {", tname)
	z.emitInlineEnumDecls(b, a.Name, "    ")
	b.add("    none: void,")
	for i, zi := range infos {
		cb := z.choiceBranchFor(zi)
		b.add("    %s: %s,", z.choiceVariantName(zi, i), cb.storage)
	}
	if a.Type.Extensible {
		b.add("    unknown_extension: %sUnknownExtension,", tname)
	}
	b.add("")
	z.emitTypeMethodsUnion(b, tname)
	b.add("};")
	b.add("")
	z.emitChoiceEncode(b, a, tname, infos, rootInfos, extInfos, rootCount)
	b.add("")
	z.emitChoiceDecode(b, a, tname, infos, rootInfos, extInfos, rootCount)
	b.add("")
	b.add("pub fn validateImpl(v: *const %s) runtime.Error!void { _ = v; }", tname)
}

func (z *zigGen) choiceVariantName(zi zigFieldInfo, idx int) string {
	name := zi.zigName
	if name == "none" || name == "unknown_extension" {
		name = fmt.Sprintf("%s_%d", name, idx)
	}
	return name
}

func (z *zigGen) emitChoiceBranchEncode(b *zbuf, ownerName string, zi zigFieldInfo, cb choiceBranch, expr, indent, bvar string, inPayload bool) {
	z.emitChoiceValueEncode(b, ownerName, zi, expr, indent, bvar, inPayload)
}

func (z *zigGen) emitChoiceValueEncode(b *zbuf, ownerName string, zi zigFieldInfo, expr, indent, bvar string, inPayload bool) {
	if zi.isContaining {
		b.add("%stry internal.encode_%s(%s, %s);", indent, zi.containingTyp, bvar, expr)
		return
	}
	if zi.tableIESet != "" || zi.inlineSynth != "" || zi.isSeqOf {
		// expression is a value (slice or synth value pointer handled below)
		if zi.inlineSynth != "" {
			b.add("%stry internal.encode_%s(%s, %s);", indent, zi.inlineSynth, bvar, expr)
			return
		}
		z.emitFieldValueEncode(b, ownerName, zi, expr, indent, bvar)
		return
	}
	// Pointer branches pass a pointer expression; dereference to a value for
	// the generic encoder.
	if zi.f.Type.Kind == ast.KindNull {
		b.add("%stry %s.encodeNull();", indent, bvar)
		return
	}
	z.emitEncodeValueWithBuf(b, zi.f.Type, expr, indent, ownerName, "", bvar)
}

func (z *zigGen) emitChoiceEncode(b *zbuf, a *ast.Assignment, tname string, infos, rootInfos, extInfos []zigFieldInfo, rootCount int) {
	_ = infos
	b.add("pub fn encodeImpl(b: *runtime.Encoder, v: *const %s) runtime.Error!void {", tname)
	b.add("    b.setPath(\"%s\");", a.Name)
	b.add("    switch (v.*) {")
	b.add("        .none => return b.fail(error.ConstraintViolation),")
	if a.Type.Extensible {
		b.add("        .unknown_extension => |u| {")
		b.add("            try b.encodeBoolean(true);")
		b.add("            try b.encodeNormallySmallLength(u.index);")
		b.add("            try b.encodeOctetString(u.value, 0, -1);")
		b.add("            return;")
		b.add("        },")
	}
	for i, zi := range rootInfos {
		cb := z.choiceBranchFor(zi)
		variant := z.choiceVariantName(zi, i)
		if !cb.isVoid {
			b.add("        .%s => |payload| {", variant)
		} else {
			b.add("        .%s => {", variant)
		}
		before := len(b.lines)
		in2 := "            "
		if a.Type.Extensible {
			b.add("%stry b.encodeBoolean(false);", in2)
		}
		b.add("%stry b.encodeEnumerated(%d, %d);", in2, i, rootCount)
		b.add("%sb.setPath(\"%s\");", in2, z.ctxPath(a.Name, zi.f.Name))
		if cb.isVoid {
			b.add("%stry b.encodeNull();", in2)
		} else if cb.isPointer {
			if zi.isContaining {
				b.add("%svar contain_storage = b.newChild();", in2)
				b.add("%sdefer contain_storage.deinit();", in2)
				b.add("%sconst contain_enc = &contain_storage;", in2)
				b.add("%stry internal.encode_%s(contain_enc, payload);", in2, zi.containingTyp)
				b.add("%stry b.encodeOctetString(contain_enc.bytes(), 0, -1);", in2)
			} else if zi.inlineSynth != "" {
				b.add("%stry internal.encode_%s(b, payload);", in2, zi.inlineSynth)
			} else {
				z.emitChoiceValueEncode(b, a.Name, zi, "payload.*", in2, "b", false)
			}
		} else if zi.tableIESet != "" || zi.isSeqOf {
			z.emitFieldValueEncode(b, a.Name, zi, "payload", in2, "b")
		} else {
			z.emitEncodeValueWithBuf(b, zi.f.Type, "payload", in2, a.Name, "", "b")
		}
		if !cb.isVoid && !strings.Contains(strings.Join(b.lines[before:], "\n"), "payload") {
			b.add("%s_ = payload;", in2)
		}
		b.add("%sreturn;", in2)
		b.add("        },")
	}
	for j, zi := range extInfos {
		cb := z.choiceBranchFor(zi)
		variant := z.choiceVariantName(zi, len(rootInfos)+j)
		if !cb.isVoid {
			b.add("        .%s => |payload| {", variant)
		} else {
			b.add("        .%s => {", variant)
		}
		before := len(b.lines)
		in2 := "            "
		b.add("%stry b.encodeBoolean(true);", in2)
		b.add("%stry b.encodeNormallySmallLength(%d);", in2, j)
		b.add("%sb.setPath(\"%s\");", in2, z.ctxPath(a.Name, zi.f.Name))
		b.add("%svar child_storage = b.newChild();", in2)
		b.add("%sdefer child_storage.deinit();", in2)
		b.add("%sconst child = &child_storage;", in2)
		if cb.isVoid {
			b.add("%stry child.encodeNull();", in2)
		} else if cb.isPointer {
			if zi.isContaining {
				b.add("%stry internal.encode_%s(child, payload);", in2, zi.containingTyp)
			} else if zi.inlineSynth != "" {
				b.add("%stry internal.encode_%s(child, payload);", in2, zi.inlineSynth)
			} else {
				z.emitChoiceExtValueEncode(b, a.Name, zi, "payload.*", in2, "child")
			}
		} else if zi.tableIESet != "" || zi.isSeqOf {
			z.emitFieldValueEncode(b, a.Name, zi, "payload", in2, "child")
		} else {
			z.emitEncodeValueWithBuf(b, zi.f.Type, "payload", in2, a.Name, "", "child")
		}
		if !cb.isVoid && !strings.Contains(strings.Join(b.lines[before:], "\n"), "payload") {
			b.add("%s_ = payload;", in2)
		}
		b.add("%stry b.encodeOctetString(child.bytes(), 0, -1);", in2)
		b.add("%sreturn;", in2)
		b.add("        },")
	}
	b.add("    }")
	b.add("}")
}

func (z *zigGen) emitChoiceExtValueEncode(b *zbuf, ownerName string, zi zigFieldInfo, expr, indent, bvar string) {
	if zi.isContaining {
		b.add("%stry internal.encode_%s(%s, %s);", indent, zi.containingTyp, bvar, expr)
		return
	}
	z.emitEncodeValueWithBuf(b, zi.f.Type, expr, indent, ownerName, "", bvar)
}

func (z *zigGen) emitChoiceDecode(b *zbuf, a *ast.Assignment, tname string, infos, rootInfos, extInfos []zigFieldInfo, rootCount int) {
	makeBranch := func(indent string, zi zigFieldInfo, inExt bool, variant string, decoderVar string) {
		cb := z.choiceBranchFor(zi)
		b.add("%sb.setPath(\"%s\");", indent, z.ctxPath(a.Name, zi.f.Name))
		if cb.isVoid {
			b.add("%stry %s.decodeNull();", indent, decoderVar)
			b.add("%sreturn .{ .%s = {} };", indent, variant)
			return
		}
		if zi.isContaining {
			if inExt {
				b.add("%sconst _val = try internal.decode_%s(%s);", indent, zi.containingTyp, decoderVar)
			} else {
				b.add("%sconst _data = try %s.decodeOctetString(0, -1);", indent, decoderVar)
				b.add("%svar _child_storage = %s.child(_data);", indent, decoderVar)
				b.add("%sconst _child = &_child_storage;", indent)
				b.add("%sconst _val = try internal.decode_%s(_child);", indent, zi.containingTyp)
			}
			b.add("%sconst _ptr = try %s.create(%s);", indent, decoderVar, zigTypeRefQ(zi.containingTyp))
			b.add("%s_ptr.* = _val;", indent)
			b.add("%sreturn .{ .%s = _ptr };", indent, variant)
			return
		}
		if cb.isPointer {
			base := cb.baseType
			if zi.inlineSynth != "" {
				if expr, ok := z.decodeValueExpr(zi.f.Type, a.Name, zi.inlineSynth, decoderVar); ok {
					b.add("%sconst _val = %s;", indent, expr)
					b.add("%sconst _ptr = try %s.create(%s);", indent, decoderVar, base)
					b.add("%s_ptr.* = _val;", indent)
					b.add("%sreturn .{ .%s = _ptr };", indent, variant)
					return
				}
			} else if t := zi.f.Type; t.Kind == ast.KindRef || t.Kind == ast.KindClassRef {
				if expr, ok := z.decodeValueExpr(t, a.Name, "", decoderVar); ok {
					b.add("%sconst _val = %s;", indent, expr)
					b.add("%sconst _ptr = try %s.create(%s);", indent, decoderVar, base)
					b.add("%s_ptr.* = _val;", indent)
					b.add("%sreturn .{ .%s = _ptr };", indent, variant)
					return
				}
			}
			b.add("%svar _val: %s = undefined;", indent, base)
			if zi.inlineSynth != "" {
				b.add("%s_val = try internal.decode_%s(%s);", indent, zi.inlineSynth, decoderVar)
			} else {
				// For REF/CLASSREF the base type is a named root type; use its
				// decode function, or the generic decoder for intrinsic types.
				t := zi.f.Type
				if t.Kind == ast.KindRef {
					safe := semantic.SanitizeGoIdent(t.Name)
					if z.sem.ParamNames[safe] {
						z.addUnsupported(a.Name, fmt.Sprintf("parameterized type %s not implemented", safe))
						b.add("%stry runtime.unsupported();", indent)
						b.add("%s_val = undefined;", indent)
					} else {
						b.add("%s_val = try internal.decode_%s(%s);", indent, safe, decoderVar)
					}
				} else if t.Kind == ast.KindClassRef {
					rt := z.sem.ResolveClassRefType(t.Name)
					if rt == "" {
						z.addUnsupported(a.Name, fmt.Sprintf("ClassRef %s not resolved", t.Name))
						b.add("%stry runtime.unsupported();", indent)
						b.add("%s_val = undefined;", indent)
					} else if rt == "int64" {
						b.add("%s_val = try %s.decodeSemiConstrainedInt(0);", indent, decoderVar)
					} else {
						b.add("%s_val = try internal.decode_%s(%s);", indent, semantic.SanitizeGoIdent(rt), decoderVar)
					}
				} else {
					b.add("%stry runtime.unsupported();", indent)
					b.add("%s_val = undefined;", indent)
				}
			}
			b.add("%sconst _ptr = try %s.create(%s);", indent, decoderVar, base)
			b.add("%s_ptr.* = _val;", indent)
			b.add("%sreturn .{ .%s = _ptr };", indent, variant)
			return
		}
		// Value storage.
		if zi.tableIESet != "" {
			c := z.sem.ResolveContainerConstraints(zi.f.Type)
			minS, maxS, minRef, maxRef := z.sem.SizeRange(c)
			minA := z.zigIntBound(minS, minRef)
			maxA := z.zigIntBound(maxS, maxRef)
			ext := c != nil && c.SizeExtensible
			elemZig := zigTypeRefQ(zi.tableIESet)
			b.add("%sreturn .{ .%s = try runtime.decodeList(%s, %s, %s, %s, %t, internal.decode_%s) };", indent, variant, decoderVar, elemZig, minA, maxA, ext, zi.tableIESet)
			return
		}
		if zi.isSeqOf && zi.elemType != nil {
			c := z.sem.ResolveContainerConstraints(zi.f.Type)
			minS, maxS, minRef, maxRef := z.sem.SizeRange(c)
			minA := z.zigIntBound(minS, minRef)
			maxA := z.zigIntBound(maxS, maxRef)
			ext := c != nil && c.SizeExtensible
			directName := ""
			if zi.elemSynth != "" {
				directName = zi.elemSynth
			} else if strings.HasPrefix(zi.elemZigType, "root.") {
				elemName := strings.TrimPrefix(zi.elemZigType, "root.")
				if z.namedValidateExists(elemName) {
					directName = elemName
				}
			}
			if directName != "" {
				b.add("%sreturn .{ .%s = try runtime.decodeList(%s, %s, %s, %s, %t, internal.decode_%s) };", indent, variant, decoderVar, zi.elemZigType, minA, maxA, ext, directName)
				return
			}
			if zi.elemType.Kind == ast.KindEnumerated {
				b.add("%sreturn .{ .%s = try runtime.decodeList(%s, %s, %s, %s, %t, struct {", indent, variant, decoderVar, zi.elemZigType, minA, maxA, ext)
				b.add("%s    fn item(dec: *runtime.Decoder) runtime.Error!%s {", indent, zi.elemZigType)
				z.emitDecodeValueTo(b, *zi.elemType, "", true, indent+"        ", a.Name, "", "dec")
				b.add("%s    }", indent)
				b.add("%s}.item) };", indent)
				return
			}
		}
		if expr, ok := z.decodeValueExpr(zi.f.Type, a.Name, "", decoderVar); ok {
			b.add("%sreturn .{ .%s = %s };", indent, variant, expr)
			return
		}
		b.add("%svar _val: %s = undefined;", indent, cb.storage)
		z.emitFieldValueDecodeAssign(b, a.Name, zi, "_val", indent, decoderVar)
		b.add("%sreturn .{ .%s = _val };", indent, variant)
	}

	b.add("pub fn decodeImpl(b: *runtime.Decoder) runtime.Error!%s {", tname)
	b.add("    try b.enter();")
	b.add("    defer b.leave();")
	b.add("    b.setPath(\"%s\");", a.Name)
	if a.Type.Extensible {
		b.add("    const ext = try b.decodeBoolean();")
		b.add("    if (ext) {")
		b.add("        const ext_idx = try b.decodeNormallySmallLength();")
		b.add("        const data = try b.decodeOctetString(0, -1);")
		if len(extInfos) > 0 {
			b.add("        if (ext_idx >= %d) {", len(extInfos))
			b.add("            return .{ .unknown_extension = .{ .index = ext_idx, .value = data } };")
			b.add("        }")
			b.add("        var payload_storage = b.child(data);")
			b.add("        const payload = &payload_storage;")
			b.add("        switch (ext_idx) {")
			for j, zi := range extInfos {
				b.add("            %d => {", j)
				makeBranch("                ", zi, true, z.choiceVariantName(zi, len(rootInfos)+j), "payload")
				b.add("            },")
			}
			b.add("            else => return .{ .unknown_extension = .{ .index = ext_idx, .value = data } },")
			b.add("        }")
		} else {
			b.add("        return .{ .unknown_extension = .{ .index = ext_idx, .value = data } };")
		}
		b.add("    }")
	}
	b.add("    const idx = try b.decodeEnumerated(%d);", rootCount)
	b.add("    switch (idx) {")
	for i, zi := range rootInfos {
		b.add("        %d => {", i)
		makeBranch("            ", zi, false, z.choiceVariantName(zi, i), "b")
		b.add("        },")
	}
	b.add("        else => return b.fail(error.ConstraintViolation),")
	b.add("    }")
	b.add("}")
}
