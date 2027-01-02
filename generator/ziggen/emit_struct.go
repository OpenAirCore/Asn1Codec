package ziggen

import (
	"fmt"
	"strings"

	"github.com/OpenAirCore/Asn1Codec/ast"
	"github.com/OpenAirCore/Asn1Codec/generator/semantic"
)

func (z *zigGen) ctxPath(ownerName, fieldName string) string {
	return ownerName + "." + fieldName
}

func (z *zigGen) sectionPathComment(ownerName string) string {
	return ownerName
}

func (z *zigGen) zigPresenceCond(zi zigFieldInfo, ownerExpr string) string {
	fieldAccess := ownerExpr + "." + zi.zigName
	if zi.optional {
		if zi.trailingRaw {
			return ownerExpr + "." + zi.trailingRawName + " != null"
		}
		if zi.isContaining {
			return "(" + fieldAccess + " != null or " + ownerExpr + "." + zi.rawName + " != null)"
		}
		return fieldAccess + " != null"
	}
	if zi.hasDefault {
		if zi.defaultOK {
			if zi.f.Type.Kind == ast.KindBitString {
				return fmt.Sprintf("!%s.eql(%s)", fieldAccess, zi.defaultZig)
			}
			return fieldAccess + " != " + zi.defaultZig
		}
		return "true"
	}
	return "true"
}

func (z *zigGen) emitSequenceDecl(b *zbuf, a *ast.Assignment, tname string, infos []zigFieldInfo) {
	b.add("pub const %s = struct {", tname)
	z.emitInlineEnumDecls(b, a.Name, "    ")
	for _, zi := range infos {
		if zi.isContaining {
			b.add("    %s: %s = null,", zi.zigName, zi.storageType)
			b.add("    %s: ?[]const u8 = null,", zi.rawName)
			b.add("    %s: ?runtime.Error = null,", zi.rawDecodeErrName)
			continue
		}
		def := z.fieldDefaultExpr(zi, zi.f.Type, zi.baseType)
		b.add("    %s: %s = %s,", zi.zigName, zi.storageType, def)
		if zi.trailingRaw {
			b.add("    %s: ?runtime.BitString = null,", zi.trailingRawName)
		}
	}
	if a.Type.Extensible {
		b.add("    unknown_extension_payloads: []?[]u8 = &.{},")
		b.add("    unknown_extension_raw: runtime.BitString = .{},")
	}
	var containing []zigFieldInfo
	for _, zi := range infos {
		if zi.isContaining {
			containing = append(containing, zi)
		}
	}
	for _, zi := range containing {
		gn := semantic.ToGoExportedName(zi.f.Name)
		b.add("    pub fn set%sRaw(self: *@This(), data: []const u8) void { self.%s = data; self.%s = null; }", gn, zi.rawName, zi.zigName)
		b.add("    pub fn get%sRaw(self: *const @This()) ?[]const u8 { return self.%s; }", gn, zi.rawName)
		b.add("    pub fn use%sTyped(self: *@This()) void { self.%s = null; self.%s = null; }", gn, zi.rawName, zi.rawDecodeErrName)
		b.add("    pub fn %sDecodeError(self: *const @This()) ?runtime.Error { return self.%s; }", gn, zi.rawDecodeErrName)
	}
	if len(containing) == 1 {
		gn := semantic.ToGoExportedName(containing[0].f.Name)
		b.add("    pub fn setContainingRaw(self: *@This(), data: []const u8) void { self.set%sRaw(data); }", gn)
		b.add("    pub fn getContainingRaw(self: *const @This()) ?[]const u8 { return self.get%sRaw(); }", gn)
	}
	if a.Type.Extensible {
		b.add("    pub fn useTypedExtensions(self: *@This()) void { self.unknown_extension_raw = .{}; }")
	}
	b.add("")
	z.emitTypeMethodsStruct(b, tname)
	b.add("};")
}

func (z *zigGen) emitSequenceValidatorHead(b *zbuf, tname string) {
	b.add("pub fn validateImpl(v: *const %s) runtime.Error!void {", tname)
	b.add("    _ = v;")
}

// ── SEQUENCE encode/decode ──

func (z *zigGen) emitZigSequence(b *zbuf, a *ast.Assignment, tname string) {
	infos := z.buildFieldInfos(a.Name, a.Type)
	b.add("// %s is a SEQUENCE type", a.Name)
	z.emitSequenceDecl(b, a, tname, infos)
	b.add("")
	z.emitSequenceEncode(b, a, tname, infos)
	b.add("")
	z.emitSequenceDecode(b, a, tname, infos)
	b.add("")
	z.emitSequenceAccessors(b, a, tname, infos)
	b.add("")
	z.emitSequenceValidator(b, a, tname, infos)
}

func (z *zigGen) rootAndExtInfos(a *ast.Assignment, infos []zigFieldInfo) (root []zigFieldInfo, ext []zigFieldInfo) {
	rootCount := len(a.Type.Fields)
	if a.Type.Extensible {
		rootCount = a.Type.RootFieldCount
	}
	if rootCount > len(infos) {
		rootCount = len(infos)
	}
	if rootCount < 0 {
		rootCount = 0
	}
	return infos[:rootCount], infos[rootCount:]
}

func (z *zigGen) emitSequenceEncode(b *zbuf, a *ast.Assignment, tname string, infos []zigFieldInfo) {
	rootInfos, extInfos := z.rootAndExtInfos(a, infos)
	useExtGroups := len(a.Type.ExtensionGroups) > 0
	b.add("pub fn encodeImpl(b: *runtime.Encoder, v: *const %s) runtime.Error!void {", tname)
	b.add("    b.setPath(\"%s\");", a.Name)
	if a.Type.Extensible {
		var extConds []string
		if useExtGroups {
			for _, group := range a.Type.ExtensionGroups {
				for _, idx := range group {
					if idx < 0 || idx >= len(infos) {
						continue
					}
					extConds = append(extConds, z.zigPresenceCond(infos[idx], "v"))
				}
			}
		} else {
			for _, zi := range extInfos {
				extConds = append(extConds, z.zigPresenceCond(zi, "v"))
			}
		}
		alwaysExt := false
		for _, cond := range extConds {
			if cond == "true" {
				alwaysExt = true
				break
			}
		}
		if alwaysExt {
			b.add("    const has_extensions: bool = true;")
		} else if len(extConds) > 0 {
			b.add("    var has_extensions: bool = v.unknown_extension_payloads.len > 0 or v.unknown_extension_raw.bit_len > 0;")
			for _, cond := range extConds {
				b.add("    if (!has_extensions) has_extensions = %s;", cond)
			}
		} else {
			b.add("    const has_extensions: bool = v.unknown_extension_payloads.len > 0 or v.unknown_extension_raw.bit_len > 0;")
		}
		b.add("    try b.encodeBoolean(has_extensions);")
	}
	// Root presence bitmap.
	for _, zi := range rootInfos {
		if zi.presenceBit {
			cond := z.zigPresenceCond(zi, "v")
			b.add("    try b.encodeBoolean(%s);", cond)
		}
	}
	// Root field values.
	for _, zi := range rootInfos {
		indent := "    "
		if zi.presenceBit {
			cond := z.zigPresenceCond(zi, "v")
			b.add("%sif (%s) {", indent, cond)
			indent += "    "
		}
		z.emitSequenceFieldEncode(b, a.Name, zi, indent, "b", false)
		if zi.presenceBit {
			b.add("    }")
		}
	}
	// Extensions.
	if a.Type.Extensible {
		b.add("    if (has_extensions) {")
		if useExtGroups {
			z.emitExtGroupsEncode(b, a, infos, "        ")
		} else {
			z.emitFlatExtEncode(b, a, extInfos, "        ")
		}
		b.add("    }")
	}
	b.add("}")
}

func (z *zigGen) emitSequenceFieldEncode(b *zbuf, ownerName string, zi zigFieldInfo, indent, bvar string, inPayload bool) {
	path := z.ctxPath(ownerName, zi.f.Name)
	b.add("%s%s.setPath(\"%s\");", indent, bvar, path)
	if zi.trailingRaw {
		b.add("%sif (v.%s) |bits| {", indent, zi.trailingRawName)
		b.add("%s    try %s.writeBitStringRaw(bits);", indent, bvar)
		b.add("%s}", indent)
		return
	}
	if zi.isContaining {
		z.emitContainingEncode(b, zi, indent, bvar, inPayload)
		return
	}
	// Unwrap optional fields into a local pointer/value.
	if zi.optional {
		b.add("%sif (v.%s) |*val| {", indent, zi.zigName)
		before := len(b.lines)
		z.emitFieldValueEncode(b, ownerName, zi, "val.*", indent+"    ", bvar)
		emitted := strings.Join(b.lines[before:], "\n")
		if !strings.Contains(emitted, "val") {
			b.add("%s    _ = val;", indent)
		}
		b.add("%s}", indent)
		return
	}
	z.emitFieldValueEncode(b, ownerName, zi, "v."+zi.zigName, indent, bvar)
}

func (z *zigGen) emitFieldValueEncode(b *zbuf, ownerName string, zi zigFieldInfo, expr, indent, bvar string) {
	if zi.tableIESet != "" {
		c := z.sem.ResolveContainerConstraints(zi.f.Type)
		minS, maxS, minRef, maxRef := z.sem.SizeRange(c)
		minA := z.zigIntBound(minS, minRef)
		maxA := z.zigIntBound(maxS, maxRef)
		ext := c != nil && c.SizeExtensible
		elemZig := zigTypeRefQ(zi.tableIESet)
		b.add("%stry runtime.encodeList(%s, %s, %s, %s, %s, %t, internal.encode_%s);", indent, bvar, elemZig, expr, minA, maxA, ext, zi.tableIESet)
		return
	}
	if zi.inlineSynth != "" {
		b.add("%stry internal.encode_%s(%s, &%s);", indent, zi.inlineSynth, bvar, expr)
		return
	}
	if zi.isSeqOf {
		if zi.elemSynth != "" || (zi.elemZigType != "" && strings.HasPrefix(zi.elemZigType, "root.")) {
			c := z.sem.ResolveContainerConstraints(zi.f.Type)
			minS, maxS, minRef, maxRef := z.sem.SizeRange(c)
			minA := z.zigIntBound(minS, minRef)
			maxA := z.zigIntBound(maxS, maxRef)
			ext := c != nil && c.SizeExtensible
			if zi.elemSynth != "" {
				b.add("%stry runtime.encodeList(%s, %s, %s, %s, %s, %t, internal.encode_%s);", indent, bvar, zi.elemZigType, expr, minA, maxA, ext, zi.elemSynth)
				return
			}
			// Named IE-set or direct-ref element type.
			elemName := strings.TrimPrefix(zi.elemZigType, "root.")
			if z.namedValidateExists(elemName) {
				b.add("%stry runtime.encodeList(%s, %s, %s, %s, %s, %t, internal.encode_%s);", indent, bvar, zi.elemZigType, expr, minA, maxA, ext, elemName)
				return
			}
		}
		if zi.elemType != nil && zi.elemType.Kind == ast.KindEnumerated {
			c := z.sem.ResolveContainerConstraints(zi.f.Type)
			minS, maxS, minRef, maxRef := z.sem.SizeRange(c)
			minA := z.zigIntBound(minS, minRef)
			maxA := z.zigIntBound(maxS, maxRef)
			ext := c != nil && c.SizeExtensible
			b.add("%stry runtime.encodeList(%s, %s, %s, %s, %s, %t, struct {", indent, bvar, zi.elemZigType, expr, minA, maxA, ext)
			b.add("%s    fn item(enc: *runtime.Encoder, item_val: *const %s) runtime.Error!void {", indent, zi.elemZigType)
			z.emitEncodeValueWithBuf(b, *zi.elemType, "item_val.*", indent+"        ", ownerName, "", "enc")
			b.add("%s    }", indent)
			b.add("%s}.item);", indent)
			return
		}
		z.emitEncodeSequenceOfValue(b, zi.f.Type, expr, indent, ownerName, bvar)
		return
	}
	z.emitEncodeValueWithBuf(b, zi.f.Type, expr, indent, ownerName, "", bvar)
}

func (z *zigGen) emitContainingEncode(b *zbuf, zi zigFieldInfo, indent, bvar string, inPayload bool) {
	typed := "v." + zi.zigName
	raw := "v." + zi.rawName
	contained := zigTypeRefQ(zi.containingTyp)
	if inPayload {
		b.add("%sif (%s != null) {", indent, typed)
		b.add("%s    try internal.encode_%s(%s, %s.?);", indent, zi.containingTyp, bvar, typed)
		b.add("%s} else if (%s) |raw_data| {", indent, raw)
		b.add("%s    try %s.encodeOctetString(raw_data, 0, -1);", indent, bvar)
		b.add("%s} else {", indent)
		b.add("%s    return %s.fail(error.ConstraintViolation);", indent, bvar)
		b.add("%s}", indent)
		return
	}
	b.add("%sif (%s == null and %s != null) {", indent, typed, raw)
	b.add("%s    try %s.encodeOctetString(%s.?, 0, -1);", indent, bvar, raw)
	b.add("%s} else if (%s) |typed_val| {", indent, typed)
	b.add("%s    var child_%s = %s.newChild();", indent, semantic.SanitizeGoIdent(zi.zigName), bvar)
	b.add("%s    defer child_%s.deinit();", indent, semantic.SanitizeGoIdent(zi.zigName))
	_ = contained
	b.add("%s    try internal.encode_%s(&child_%s, typed_val);", indent, zi.containingTyp, semantic.SanitizeGoIdent(zi.zigName))
	b.add("%s    try %s.encodeOctetString(child_%s.bytes(), 0, -1);", indent, bvar, semantic.SanitizeGoIdent(zi.zigName))
	b.add("%s} else {", indent)
	b.add("%s    return %s.fail(error.ConstraintViolation);", indent, bvar)
	b.add("%s}", indent)
}

func (z *zigGen) emitContainingDecode(b *zbuf, ownerName string, zi zigFieldInfo, indent, bvar string, inPayload bool) {
	typed := "v." + zi.zigName
	raw := "v." + zi.rawName
	errField := "v." + zi.rawDecodeErrName
	b.add("%s%s.setPath(\"%s\");", indent, bvar, z.ctxPath(ownerName, zi.f.Name))
	if inPayload {
		constVal := "const_val_" + semantic.SanitizeGoIdent(zi.zigName)
		b.add("%sconst %s = try internal.decode_%s(%s);", indent, constVal, zi.containingTyp, bvar)
		b.add("%sconst %s_ptr = try %s.create(%s);", indent, constVal, bvar, zigTypeRefQ(zi.containingTyp))
		b.add("%s%s_ptr.* = %s;", indent, constVal, constVal)
		b.add("%s%s = %s_ptr;", indent, typed, constVal)
		b.add("%s%s = null;", indent, errField)
		return
	}
	dataVar := "data_" + semantic.SanitizeGoIdent(zi.zigName)
	payloadVar := "payload_" + semantic.SanitizeGoIdent(zi.zigName)
	ptrVar := "ptr_" + semantic.SanitizeGoIdent(zi.zigName)
	b.add("%sconst %s = try %s.decodeOctetString(0, -1);", indent, dataVar, bvar)
	b.add("%s%s = %s;", indent, raw, dataVar)
	b.add("%s%s = null;", indent, errField)
	b.add("%svar %s = %s.childNoDiag(%s);", indent, payloadVar, bvar, dataVar)
	b.add("%sconst %s_val = internal.decode_%s(&%s) catch |err| blk: {", indent, ptrVar, zi.containingTyp, payloadVar)
	b.add("%s    %s%s = err;", indent+"    ", "", errField)
	b.add("%s    %s%s = null;", indent+"    ", "", typed)
	b.add("%s    break :blk null;", indent)
	b.add("%s};", indent)
	b.add("%sif (%s_val) |val| {", indent, ptrVar)
	b.add("%s    const ptr = try %s.create(%s);", indent, bvar, zigTypeRefQ(zi.containingTyp))
	b.add("%s    ptr.* = val;", indent)
	b.add("%s    %s = ptr;", indent, typed)
	b.add("%s} else {", indent)
	b.add("%s    %s = null;", indent, typed)
	b.add("%s}", indent)
}

// ── Flat extensions ──

func (z *zigGen) emitFlatExtEncode(b *zbuf, a *ast.Assignment, extInfos []zigFieldInfo, indent string) {
	b.add("%sif (v.unknown_extension_raw.bit_len > 0) {", indent)
	b.add("%s    try b.writeBitStringRaw(v.unknown_extension_raw);", indent)
	b.add("%s} else {", indent)
	in2 := indent + "    "
	if len(extInfos) > 0 {
		b.add("%svar ext_count: usize = v.unknown_extension_payloads.len;", in2)
	} else {
		b.add("%sconst ext_count: usize = v.unknown_extension_payloads.len;", in2)
	}
	for i, zi := range extInfos {
		cond := z.zigPresenceCond(zi, "v")
		b.add("%sif (%s and ext_count < %d) ext_count = %d;", in2, cond, i+1, i+1)
	}
	b.add("%stry b.encodeExtensionBitmapLength(@intCast(ext_count));", in2)
	b.add("%svar ext_i: usize = 0;", in2)
	b.add("%swhile (ext_i < ext_count) : (ext_i += 1) {", in2)
	if len(extInfos) == 0 {
		b.add("%s    const present = v.unknown_extension_payloads.len > ext_i and v.unknown_extension_payloads[ext_i] != null;", in2)
		b.add("%s    try b.encodeBoolean(present);", in2)
	} else {
		b.add("%s    var present: bool = false;", in2)
		b.add("%s    switch (ext_i) {", in2)
		for i, zi := range extInfos {
			cond := z.zigPresenceCond(zi, "v")
			b.add("%s        %d => {", in2, i)
			b.add("%s            present = %s;", in2, cond)
			b.add("%s            if (!present and v.unknown_extension_payloads.len > %d and v.unknown_extension_payloads[%d] != null) present = true;", in2, i, i)
			b.add("%s        },", in2)
		}
		b.add("%s        else => {", in2)
		b.add("%s            present = v.unknown_extension_payloads.len > ext_i and v.unknown_extension_payloads[ext_i] != null;", in2)
		b.add("%s        },", in2)
		b.add("%s    }", in2)
		b.add("%s    try b.encodeBoolean(present);", in2)
	}
	b.add("%s}", in2)
	for i, zi := range extInfos {
		cond := z.zigPresenceCond(zi, "v")
		payloadVar := fmt.Sprintf("ext_payload_%d", i)
		b.add("%sif (%s) {", in2, cond)
		b.add("%s    var %s = b.newChild();", in2, payloadVar)
		b.add("%s    defer %s.deinit();", in2, payloadVar)
		b.add("%s    {", in2)
		// encode field into child encoder
		z.emitSequenceFieldEncode(b, a.Name, zi, in2+"        ", payloadVar, true)
		b.add("%s    }", in2)
		b.add("%s    try b.encodeOctetString(%s.bytes(), 0, -1);", in2, payloadVar)
		b.add("%s} else if (v.unknown_extension_payloads.len > %d and v.unknown_extension_payloads[%d] != null) {", in2, i, i)
		b.add("%s    try b.encodeOctetString(v.unknown_extension_payloads[%d].?, 0, -1);", in2, i)
		b.add("%s}", in2)
	}
	b.add("%swhile (ext_i < v.unknown_extension_payloads.len) : (ext_i += 1) {", in2)
	b.add("%s    if (v.unknown_extension_payloads[ext_i] != null) {", in2)
	b.add("%s        try b.encodeOctetString(v.unknown_extension_payloads[ext_i].?, 0, -1);", in2)
	b.add("%s    }", in2)
	b.add("%s}", in2)
	b.add("%s}", indent)
}

func (z *zigGen) emitFlatExtDecode(b *zbuf, a *ast.Assignment, extInfos []zigFieldInfo, indent string) {
	b.add("%sv.unknown_extension_payloads = &.{};", indent)
	b.add("%sv.unknown_extension_raw = .{};", indent)
	for _, zi := range extInfos {
		if zi.optional {
			b.add("%sv.%s = null;", indent, zi.zigName)
		}
		if zi.hasDefault {
			if zi.defaultOK {
				b.add("%sv.%s = %s;", indent, zi.zigName, zi.defaultZig)
			} else {
				b.add("%s// no resolvable default", indent)
			}
		}
		if zi.isContaining {
			b.add("%sv.%s = null;", indent, zi.rawName)
			b.add("%sv.%s = null;", indent, zi.rawDecodeErrName)
		}
	}
	for i, zi := range extInfos {
		if !zi.optional && !zi.hasDefault {
			b.add("%svar ext_seen_%d: bool = false;", indent, i)
		}
	}
	b.add("%sif (has_extensions) {", indent)
	in2 := indent + "    "
	b.add("%sif (b.remainingBits() < 8) return b.fail(error.BufferUnderflow);", in2)
	b.add("%sconst ext_start = b.bitLen();", in2)
	b.add("%sconst ext_count_i = try b.decodeExtensionBitmapLength();", in2)
	b.add("%sif (ext_count_i < 0) return b.fail(error.ConstraintViolation);", in2)
	b.add("%sconst ext_count: usize = @intCast(ext_count_i);", in2)
	b.add("%sif (ext_count > b.remainingBits()) return b.fail(error.BufferUnderflow);", in2)
	b.add("%sconst alloc_count = b.allocSlice(?[]u8, ext_count) catch |e| return b.fail(e);", in2)
	b.add("%sv.unknown_extension_payloads = alloc_count;", in2)
	b.add("%s@memset(alloc_count, null);", in2)
	b.add("%sconst ext_present = b.allocSlice(bool, ext_count) catch |e| return b.fail(e);", in2)
	b.add("%svar _i: usize = 0;", in2)
	b.add("%swhile (_i < ext_count) : (_i += 1) {", in2)
	b.add("%s    ext_present[_i] = try b.decodeBoolean();", in2)
	b.add("%s}", in2)
	b.add("%s_i = 0;", in2)
	b.add("%swhile (_i < ext_count) : (_i += 1) {", in2)
	b.add("%s    if (!ext_present[_i]) continue;", in2)
	b.add("%s    const data = try b.decodeOctetString(0, -1);", in2)
	if len(extInfos) == 0 {
		b.add("%s    v.unknown_extension_payloads[_i] = data;", in2)
	} else {
		b.add("%s    if (data.len == 0) { v.unknown_extension_payloads[_i] = data; continue; }", in2)
		b.add("%s    if (_i >= %d) { v.unknown_extension_payloads[_i] = data; continue; }", in2, len(extInfos))
		b.add("%s    var payload_storage = b.child(data);", in2)
		b.add("%s    const payload = &payload_storage;", in2)
		b.add("%s    switch (_i) {", in2)
		for i, zi := range extInfos {
			b.add("%s        %d => {", in2, i)
			if !zi.optional && !zi.hasDefault {
				b.add("%s            ext_seen_%d = true;", in2, i)
			}
			z.emitExtFieldDecodeFromPayload(b, a.Name, zi, in2+"            ", "payload")
			b.add("%s        },", in2)
		}
		b.add("%s        else => {},", in2)
		b.add("%s    }", in2)
	}
	b.add("%s}", in2)
	b.add("%sconst ext_end = b.bitLen();", in2)
	b.add("%sv.unknown_extension_raw = try b.bitStringFromRange(ext_start, ext_end);", in2)
	b.add("%s}", indent)
	for i, zi := range extInfos {
		if !zi.optional && !zi.hasDefault {
			b.add("%sif (has_extensions and !ext_seen_%d) return b.fail(error.ConstraintViolation);", indent, i)
		}
	}
}

func (z *zigGen) emitExtFieldDecodeFromPayload(b *zbuf, ownerName string, zi zigFieldInfo, indent, bvar string) {
	b.add("%s%s.setPath(\"%s\");", indent, bvar, z.ctxPath(ownerName, zi.f.Name))
	if zi.isContaining {
		z.emitContainingDecode(b, ownerName, zi, indent, bvar, true)
		return
	}
	if zi.optional {
		z.emitFieldValueDecodeAssign(b, ownerName, zi, "v."+zi.zigName, indent, bvar)
		return
	}
	if zi.hasDefault {
		z.emitFieldValueDecodeAssign(b, ownerName, zi, "v."+zi.zigName, indent, bvar)
		return
	}
	z.emitFieldValueDecodeAssign(b, ownerName, zi, "v."+zi.zigName, indent, bvar)
}

// ── Extension groups ──

func (z *zigGen) emitExtGroupsEncode(b *zbuf, a *ast.Assignment, infos []zigFieldInfo, indent string) {
	groups := a.Type.ExtensionGroups
	b.add("%svar ext_count: usize = %d;", indent, len(groups))
	b.add("%sif (v.unknown_extension_payloads.len > ext_count) ext_count = v.unknown_extension_payloads.len;", indent)
	b.add("%sconst ext_payloads = b.allocator.alloc(?[]u8, ext_count) catch return b.fail(error.OutOfMemory);", indent)
	b.add("%sdefer b.allocator.free(ext_payloads);", indent)
	b.add("%sconst ext_owned = b.allocator.alloc(bool, ext_count) catch return b.fail(error.OutOfMemory);", indent)
	b.add("%sdefer b.allocator.free(ext_owned);", indent)
	b.add("%s@memset(ext_payloads, null);", indent)
	b.add("%s@memset(ext_owned, false);", indent)
	b.add("%sdefer {", indent)
	b.add("%s    var _k: usize = 0;", indent)
	b.add("%s    while (_k < ext_count) : (_k += 1) {", indent)
	b.add("%s        if (ext_owned[_k]) { if (ext_payloads[_k]) |data| b.allocator.free(data); }", indent)
	b.add("%s    }", indent)
	b.add("%s}", indent)
	b.add("%svar _u: usize = 0; while (_u < @min(v.unknown_extension_payloads.len, ext_count)) : (_u += 1) {", indent)
	b.add("%s    if (v.unknown_extension_payloads[_u]) |data| ext_payloads[_u] = data;", indent)
	b.add("%s}", indent)
	for gi, group := range groups {
		var conds []string
		for _, idx := range group {
			if idx >= 0 && idx < len(infos) {
				conds = append(conds, z.zigPresenceCond(infos[idx], "v"))
			}
		}
		cond := strings.Join(conds, " or ")
		if cond == "" {
			cond = "false"
		}
		always := false
		for _, c := range conds {
			if c == "true" {
				always = true
				break
			}
		}
		payloadVar := fmt.Sprintf("group_payload_%d", gi)
		if always {
			b.add("%s{", indent)
		} else {
			b.add("%sif (%s) {", indent, cond)
		}
		bodyIndent := indent + "    "
		b.add("%svar %s_storage = b.newChild();", bodyIndent, payloadVar)
		b.add("%sdefer %s_storage.deinit();", bodyIndent, payloadVar)
		b.add("%sconst %s = &%s_storage;", bodyIndent, payloadVar, payloadVar)
		explicit := semantic.GroupExplicit(a.Type.ExtensionGroupExplicit, gi)
		if explicit {
			for _, idx := range group {
				if idx < 0 || idx >= len(infos) {
					continue
				}
				zi := infos[idx]
				if zi.presenceBit {
					b.add("%stry %s.encodeBoolean(%s);", bodyIndent, payloadVar, z.zigPresenceCond(zi, "v"))
				}
			}
		}
		for _, idx := range group {
			if idx < 0 || idx >= len(infos) {
				continue
			}
			zi := infos[idx]
			in3 := bodyIndent
			if explicit && zi.presenceBit {
				b.add("%sif (%s) {", in3, z.zigPresenceCond(zi, "v"))
				in3 += "    "
			}
			z.emitGroupFieldEncode(b, a.Name, zi, in3, payloadVar)
			if explicit && zi.presenceBit {
				b.add("%s}", bodyIndent)
			}
		}
		b.add("%sconst _group_bytes = %s.bytes();", bodyIndent, payloadVar)
		b.add("%sif (ext_owned[%d]) { if (ext_payloads[%d]) |old| b.allocator.free(old); }", bodyIndent, gi, gi)
		b.add("%sif (_group_bytes.len == 0) {", bodyIndent)
		b.add("%s    ext_payloads[%d] = b.allocator.dupe(u8, &.{0}) catch return b.fail(error.OutOfMemory);", bodyIndent, gi)
		b.add("%s} else {", bodyIndent)
		b.add("%s    ext_payloads[%d] = b.allocator.dupe(u8, _group_bytes) catch return b.fail(error.OutOfMemory);", bodyIndent, gi)
		b.add("%s}", bodyIndent)
		b.add("%sext_owned[%d] = true;", bodyIndent, gi)
		b.add("%s}", indent)
	}
	b.add("%stry b.encodeExtensionBitmapLength(@intCast(ext_count));", indent)
	b.add("%svar _p: usize = 0; while (_p < ext_count) : (_p += 1) {", indent)
	b.add("%s    try b.encodeBoolean(ext_payloads[_p] != null);", indent)
	b.add("%s}", indent)
	b.add("%s_p = 0; while (_p < ext_count) : (_p += 1) {", indent)
	b.add("%s    if (ext_payloads[_p]) |data| { try b.encodeOctetString(data, 0, -1); }", indent)
	b.add("%s}", indent)
}

func (z *zigGen) emitGroupFieldEncode(b *zbuf, ownerName string, zi zigFieldInfo, indent, bvar string) {
	b.add("%s%s.setPath(\"%s\");", indent, bvar, z.ctxPath(ownerName, zi.f.Name))
	if zi.isContaining {
		// Go payloadBody keeps the containing raw semantics inside the group.
		z.emitContainingEncode(b, zi, indent, bvar, true)
		return
	}
	if zi.optional {
		b.add("%sif (v.%s) |*val| {", indent, zi.zigName)
		before := len(b.lines)
		z.emitFieldValueEncode(b, ownerName, zi, "val.*", indent+"    ", bvar)
		emitted := strings.Join(b.lines[before:], "\n")
		if !strings.Contains(emitted, "val") {
			b.add("%s    _ = val;", indent)
		}
		b.add("%s}", indent)
		return
	}
	z.emitFieldValueEncode(b, ownerName, zi, "v."+zi.zigName, indent, bvar)
}

func (z *zigGen) emitExtGroupsDecode(b *zbuf, a *ast.Assignment, infos []zigFieldInfo, indent string) {
	groups := a.Type.ExtensionGroups
	b.add("%sv.unknown_extension_payloads = &.{};", indent)
	b.add("%sv.unknown_extension_raw = .{};", indent)
	for _, group := range groups {
		for _, idx := range group {
			if idx < 0 || idx >= len(infos) {
				continue
			}
			zi := infos[idx]
			if zi.optional {
				b.add("%sv.%s = null;", indent, zi.zigName)
			}
			if zi.hasDefault && zi.defaultOK {
				b.add("%sv.%s = %s;", indent, zi.zigName, zi.defaultZig)
			}
			if zi.isContaining {
				b.add("%sv.%s = null;", indent, zi.rawName)
				b.add("%sv.%s = null;", indent, zi.rawDecodeErrName)
			}
		}
	}
	b.add("%sif (has_extensions) {", indent)
	in2 := indent + "    "
	b.add("%sconst ext_count_i = try b.decodeExtensionBitmapLength();", in2)
	b.add("%sif (ext_count_i < 0) return b.fail(error.ConstraintViolation);", in2)
	b.add("%sif (ext_count_i > @as(i64, @intCast(b.remainingBits()))) return b.fail(error.BufferUnderflow);", in2)
	b.add("%sconst ext_count: usize = @intCast(ext_count_i);", in2)
	b.add("%sconst alloc_count = b.allocSlice(?[]u8, ext_count) catch |e| return b.fail(e);", in2)
	b.add("%sv.unknown_extension_payloads = alloc_count;", in2)
	b.add("%s@memset(alloc_count, null);", in2)
	b.add("%sconst ext_present = b.allocSlice(bool, ext_count) catch |e| return b.fail(e);", in2)
	b.add("%svar _i: usize = 0;", in2)
	b.add("%swhile (_i < ext_count) : (_i += 1) {", in2)
	b.add("%s    ext_present[_i] = try b.decodeBoolean();", in2)
	b.add("%s}", in2)
	b.add("%s_i = 0;", in2)
	b.add("%swhile (_i < ext_count) : (_i += 1) {", in2)
	b.add("%s    if (!ext_present[_i]) continue;", in2)
	b.add("%s    const data = try b.decodeOctetString(0, -1);", in2)
	b.add("%s    var payload_storage = b.child(data);", in2)
	b.add("%s    const payload = &payload_storage;", in2)
	b.add("%s    switch (_i) {", in2)
	for gi, group := range groups {
		b.add("%s        %d => {", in2, gi)
		in3 := in2 + "            "
		explicit := semantic.GroupExplicit(a.Type.ExtensionGroupExplicit, gi)
		if explicit {
			for j, idx := range group {
				if idx < 0 || idx >= len(infos) {
					continue
				}
				zi := infos[idx]
				if zi.presenceBit {
					b.add("%sconst p_%d = try payload.decodeBoolean();", in3, j)
				}
			}
		}
		for j, idx := range group {
			if idx < 0 || idx >= len(infos) {
				continue
			}
			zi := infos[idx]
			if explicit && zi.presenceBit {
				b.add("%sif (p_%d) {", in3, j)
				z.emitExtGroupFieldDecode(b, a.Name, zi, in3+"    ", "payload")
				b.add("%s} else {", in3)
				if zi.optional {
					b.add("%s    v.%s = null;", in3, zi.zigName)
				} else if zi.hasDefault && zi.defaultOK {
					b.add("%s    v.%s = %s;", in3, zi.zigName, zi.defaultZig)
				}
				b.add("%s}", in3)
			} else {
				z.emitExtGroupFieldDecode(b, a.Name, zi, in3, "payload")
			}
		}
		b.add("%s        },", in2)
	}
	b.add("%s        else => { v.unknown_extension_payloads[_i] = data; },", in2)
	b.add("%s    }", in2)
	b.add("%s}", in2)
	b.add("%s}", indent)
}

func (z *zigGen) emitExtGroupFieldDecode(b *zbuf, ownerName string, zi zigFieldInfo, indent, bvar string) {
	b.add("%s%s.setPath(\"%s\");", indent, bvar, z.ctxPath(ownerName, zi.f.Name))
	if zi.isContaining {
		// Group payloads encode the field directly; raw preservation is not
		// available in this legacy path, decode the typed payload in-place.
		z.emitContainingDecode(b, ownerName, zi, indent, bvar, true)
		return
	}
	z.emitFieldValueDecodeAssign(b, ownerName, zi, "v."+zi.zigName, indent, bvar)
}

// ── Field decode helpers ──

func (z *zigGen) emitFieldValueDecodeAssign(b *zbuf, ownerName string, zi zigFieldInfo, target, indent, bvar string) {
	if zi.tableIESet != "" {
		c := z.sem.ResolveContainerConstraints(zi.f.Type)
		minS, maxS, minRef, maxRef := z.sem.SizeRange(c)
		minA := z.zigIntBound(minS, minRef)
		maxA := z.zigIntBound(maxS, maxRef)
		ext := c != nil && c.SizeExtensible
		elemZig := zigTypeRefQ(zi.tableIESet)
		b.add("%s%s = try runtime.decodeList(%s, %s, %s, %s, %t, internal.decode_%s);", indent, target, bvar, elemZig, minA, maxA, ext, zi.tableIESet)
		return
	}
	if zi.inlineSynth != "" {
		b.add("%s%s = try internal.decode_%s(%s);", indent, target, zi.inlineSynth, bvar)
		return
	}
	if zi.isSeqOf {
		if zi.elemSynth != "" || (zi.elemZigType != "" && strings.HasPrefix(zi.elemZigType, "root.")) {
			c := z.sem.ResolveContainerConstraints(zi.f.Type)
			minS, maxS, minRef, maxRef := z.sem.SizeRange(c)
			minA := z.zigIntBound(minS, minRef)
			maxA := z.zigIntBound(maxS, maxRef)
			ext := c != nil && c.SizeExtensible
			if zi.elemSynth != "" {
				b.add("%s%s = try runtime.decodeList(%s, %s, %s, %s, %t, internal.decode_%s);", indent, target, bvar, zi.elemZigType, minA, maxA, ext, zi.elemSynth)
				return
			}
			elemName := strings.TrimPrefix(zi.elemZigType, "root.")
			if z.namedValidateExists(elemName) {
				b.add("%s%s = try runtime.decodeList(%s, %s, %s, %s, %t, internal.decode_%s);", indent, target, bvar, zi.elemZigType, minA, maxA, ext, elemName)
				return
			}
		}
		if zi.elemType != nil && zi.elemType.Kind == ast.KindEnumerated {
			c := z.sem.ResolveContainerConstraints(zi.f.Type)
			minS, maxS, minRef, maxRef := z.sem.SizeRange(c)
			minA := z.zigIntBound(minS, minRef)
			maxA := z.zigIntBound(maxS, maxRef)
			ext := c != nil && c.SizeExtensible
			b.add("%s%s = try runtime.decodeList(%s, %s, %s, %s, %t, struct {", indent, target, bvar, zi.elemZigType, minA, maxA, ext)
			b.add("%s    fn item(dec: *runtime.Decoder) runtime.Error!%s {", indent, zi.elemZigType)
			z.emitDecodeValueTo(b, *zi.elemType, "", true, indent+"        ", ownerName, "", "dec")
			b.add("%s    }", indent)
			b.add("%s}.item);", indent)
			return
		}
		z.emitDecodeSequenceOfTo(b, zi.f.Type, target, false, indent, ownerName, bvar)
		return
	}
	z.emitDecodeValueTo(b, zi.f.Type, target, false, indent, ownerName, "", bvar)
}

func (z *zigGen) emitSequenceDecode(b *zbuf, a *ast.Assignment, tname string, infos []zigFieldInfo) {
	rootInfos, extInfos := z.rootAndExtInfos(a, infos)
	useExtGroups := len(a.Type.ExtensionGroups) > 0
	b.add("pub fn decodeImpl(b: *runtime.Decoder) runtime.Error!%s {", tname)
	b.add("    try b.enter();")
	b.add("    defer b.leave();")
	b.add("    b.setPath(\"%s\");", a.Name)
	b.add("    var v: %s = .{};", tname)
	if a.Type.Extensible {
		b.add("    const has_extensions = try b.decodeBoolean();")
	}
	for i, zi := range rootInfos {
		if zi.presenceBit {
			b.add("    const _p_%d = try b.decodeBoolean();", i)
		}
	}
	for i, zi := range rootInfos {
		z.emitRootFieldDecode(b, a.Name, i, zi, "    ")
	}
	if a.Type.Extensible {
		if useExtGroups {
			z.emitExtGroupsDecode(b, a, infos, "    ")
		} else {
			z.emitFlatExtDecode(b, a, extInfos, "    ")
		}
	}
	b.add("    return v;")
	b.add("}")
}

func (z *zigGen) emitRootFieldDecode(b *zbuf, ownerName string, i int, zi zigFieldInfo, indent string) {
	pres := fmt.Sprintf("_p_%d", i)
	if zi.optional {
		b.add("%sif (%s) {", indent, pres)
		in2 := indent + "    "
		if zi.trailingRaw {
			b.add("%s%s.setPath(\"%s\");", in2, "b", z.ctxPath(ownerName, zi.f.Name))
			b.add("%sv.%s = try b.decodeRemainingBits();", in2, zi.trailingRawName)
		} else if zi.isContaining {
			z.emitContainingDecode(b, ownerName, zi, in2, "b", false)
		} else {
			b.add("%sb.setPath(\"%s\");", in2, z.ctxPath(ownerName, zi.f.Name))
			z.emitFieldValueDecodeAssign(b, ownerName, zi, "v."+zi.zigName, in2, "b")
		}
		b.add("%s} else {", indent)
		if zi.trailingRaw {
			b.add("%s    v.%s = null;", indent, zi.trailingRawName)
		} else if zi.isContaining {
			b.add("%s    v.%s = null;", indent, zi.zigName)
			b.add("%s    v.%s = null;", indent, zi.rawName)
			b.add("%s    v.%s = null;", indent, zi.rawDecodeErrName)
		} else {
			b.add("%s    v.%s = null;", indent, zi.zigName)
		}
		b.add("%s}", indent)
		return
	}
	if zi.hasDefault {
		b.add("%sif (%s) {", indent, pres)
		in2 := indent + "    "
		b.add("%sb.setPath(\"%s\");", in2, z.ctxPath(ownerName, zi.f.Name))
		if zi.isContaining {
			z.emitContainingDecode(b, ownerName, zi, in2, "b", false)
		} else {
			z.emitFieldValueDecodeAssign(b, ownerName, zi, "v."+zi.zigName, in2, "b")
		}
		b.add("%s} else {", indent)
		if zi.defaultOK {
			b.add("%s    v.%s = %s;", indent, zi.zigName, zi.defaultZig)
		} else {
			b.add("%s    return b.fail(error.ConstraintViolation);", indent)
		}
		b.add("%s}", indent)
		return
	}
	// Mandatory root field.
	b.add("%sb.setPath(\"%s\");", indent, z.ctxPath(ownerName, zi.f.Name))
	if zi.isContaining {
		z.emitContainingDecode(b, ownerName, zi, indent, "b", false)
		return
	}
	z.emitFieldValueDecodeAssign(b, ownerName, zi, "v."+zi.zigName, indent, "b")
}

// ── Containing accessors ──

func (z *zigGen) emitSequenceAccessors(b *zbuf, a *ast.Assignment, tname string, infos []zigFieldInfo) {
	_ = b
	_ = a
	_ = tname
	_ = infos
}

func (z *zigGen) emitSequenceValidator(b *zbuf, a *ast.Assignment, tname string, infos []zigFieldInfo) {
	b.add("pub fn validateImpl(v: *const %s) runtime.Error!void {", tname)
	usedV := false
	// nil check conceptually omitted for value pointers; callers pass &value.
	for _, zi := range infos {
		if zi.tableIESet == "" {
			continue
		}
		setAssign := z.sem.FindAssignment(semantic.ExtractIESetName(zi.f.Type.TableConstraint))
		if setAssign == nil || setAssign.ObjectSet == nil || len(setAssign.ObjectSet.Values) == 0 {
			continue
		}
		classAssign := z.sem.FindAssignment(setAssign.ObjectSet.Class)
		if classAssign == nil || classAssign.ObjectClass == nil {
			continue
		}
		layout := z.sem.ResolveIESetFieldLayout(semantic.SanitizeGoIdent(setAssign.ObjectSet.Class), z.sem.BuildSyntaxMap(classAssign.ObjectClass))
		entries, _, _ := z.sem.CollectIESetEntries(setAssign.ObjectSet.Values, layout)
		if len(entries) == 0 {
			continue
		}
		idField := toZigFieldName(layout.IDFieldName)
		fieldExpr := "v." + zi.zigName
		if zi.optional {
			b.add("    if (%s) |items| {", fieldExpr)
		} else {
			b.add("    {")
			b.add("        const items = %s;", fieldExpr)
		}
		usedV = true
		z.emitIESetItemsValidation(b, zi.tableIESet, itemsExprFor(zi), idField, entries, layout, "        ")
		if zi.optional {
			b.add("    }")
		} else {
			b.add("    }")
		}
	}
	if !usedV {
		b.add("    _ = v;")
	}
	b.add("}")
}

func itemsExprFor(zi zigFieldInfo) string {
	if zi.optional {
		return "items"
	}
	return "items"
}

func (z *zigGen) emitIESetItemsValidation(b *zbuf, iesetName string, itemsExpr string, idField string, entries []semantic.IESetEntry, layout semantic.IESetFieldLayout, indent string) {
	b.add("%sif (runtime.hasDuplicateField(%s, \"%s\")) return error.ConstraintViolation;", indent, itemsExpr, idField)
	b.add("%stry runtime.validateAll(%s, internal.validate_%s);", indent, itemsExpr, iesetName)
	for _, e := range entries {
		if !strings.EqualFold(e.Presence, "mandatory") {
			continue
		}
		idConst := z.sem.IDRefToConstName(layout.IDFieldType, e.ID)
		b.add("%sif (!runtime.containsFieldValue(%s, \"%s\", root.%s)) return error.ConstraintViolation;", indent, itemsExpr, idField, zigIdent(semantic.SanitizeGoIdent(idConst)))
	}
}
