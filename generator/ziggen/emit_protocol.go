package ziggen

import (
	"fmt"
	"sort"
	"strings"

	"github.com/OpenAirCore/Asn1Codec/ast"
	"github.com/OpenAirCore/Asn1Codec/generator/semantic"
)

type zigIESetChoiceField struct {
	typeKey        string
	goName         string
	variant        string
	zigType        string
	storage        string
	usesContaining bool
	usesValue      bool
	isBytes        bool
	goType         string
	namedType      string
	minBits        string
	maxBits        string
	fieldType      *ast.Type
}

type zigIESetInfo struct {
	varName       string
	choiceName    string
	className     string
	layout        semantic.IESetFieldLayout
	idFieldZig    string
	critFieldZig  string
	valueFieldZig string
	idTypeGo      string
	critTypeGo    string
	idTypeZig     string
	critTypeZig   string
	entries       []semantic.IESetEntry
	valueTypes    []string
	valueFields   map[string]ast.ObjectSetFieldValue
	choiceFields  []zigIESetChoiceField
	fieldByType   map[string]*zigIESetChoiceField
	empty         bool
}

func (z *zigGen) registerIESetChoices() {
	snapshot := make([]*zigEntry, 0, len(z.order))
	for _, n := range z.order {
		snapshot = append(snapshot, z.entries[n])
	}
	for _, e := range snapshot {
		if e.kind != zigEntryIESet {
			continue
		}
		info := z.buildIESetInfo(e.assignment)
		e.ieSetInfo = info
		if info == nil || info.empty {
			continue
		}
		if z.entries[info.choiceName] != nil {
			continue
		}
		z.registerEntry(&zigEntry{
			name:       info.choiceName,
			kind:       zigEntryIESetChoice,
			choiceName: info.choiceName,
			ieSetInfo:  info,
		})
	}
}

func (z *zigGen) buildIESetInfo(a *ast.Assignment) *zigIESetInfo {
	if a == nil || a.ObjectSet == nil {
		return nil
	}
	varName := semantic.SanitizeGoIdent(a.Name)
	className := semantic.SanitizeGoIdent(a.ObjectSet.Class)
	classAssign := z.sem.FindAssignment(a.ObjectSet.Class)
	var syntaxMap []semantic.SyntaxEntry
	if classAssign != nil && classAssign.ObjectClass != nil {
		syntaxMap = z.sem.BuildSyntaxMap(classAssign.ObjectClass)
	}
	layout := z.sem.ResolveIESetFieldLayout(className, syntaxMap)
	entries, valueTypes, valueFields := z.sem.CollectIESetEntries(a.ObjectSet.Values, layout)
	info := &zigIESetInfo{
		varName:       varName,
		choiceName:    varName + "Value",
		className:     className,
		layout:        layout,
		idFieldZig:    toZigFieldName(layout.IDFieldName),
		critFieldZig:  toZigFieldName(layout.CritFieldName),
		valueFieldZig: toZigFieldName(layout.ValueFieldName),
		idTypeGo:      layout.IDFieldType,
		critTypeGo:    layout.CritFieldType,
		idTypeZig:     z.goTypeStringToZig(layout.IDFieldType),
		critTypeZig:   z.goTypeStringToZig(layout.CritFieldType),
		entries:       entries,
		valueTypes:    valueTypes,
		valueFields:   valueFields,
		fieldByType:   make(map[string]*zigIESetChoiceField),
		empty:         len(entries) == 0,
	}
	if len(entries) == 0 {
		return info
	}
	for _, typeKey := range valueTypes {
		fv := valueFields[typeKey]
		goName := semantic.ObjectSetFieldGoName(fv)
		variant := toZigFieldName(goName)
		goType := z.sem.ObjectSetFieldGoType(fv)
		usesContaining := semantic.ObjectSetFieldUsesContainingType(fv)
		isBytes := goType == "[]byte"
		var zigType string
		if usesContaining && fv.Type != nil {
			zigType = zigTypeRefQ(semantic.SanitizeGoIdent(fv.Type.ContainingType))
		} else {
			zigType = z.goTypeStringToZig(goType)
		}
		storage := "*" + zigType
		usesValue := false
		if isBytes {
			storage = "[]u8"
			usesValue = true
		} else if !usesContaining && (z.refUsesValueStorage(goType) || goType == "int64" || goType == "bool" || goType == "runtime.BitString") {
			storage = zigType
			usesValue = true
		}
		minBits, maxBits := "0", "-1"
		if fv.Type != nil && fv.Type.Kind == ast.KindBitString {
			min, max, minRef, maxRef := z.sem.SizeRange(fv.Type.Constraints)
			minBits = z.zigIntBound(min, minRef)
			maxBits = z.zigIntBound(max, maxRef)
		}
		f := zigIESetChoiceField{
			typeKey:        typeKey,
			goName:         goName,
			variant:        variant,
			zigType:        zigType,
			storage:        storage,
			usesContaining: usesContaining,
			usesValue:      usesValue,
			isBytes:        isBytes,
			goType:         goType,
			namedType:      strings.TrimPrefix(zigType, "root."),
			minBits:        minBits,
			maxBits:        maxBits,
			fieldType:      fv.Type,
		}
		// Deduplicate variant names defensively.
		if existing, ok := info.fieldByType[typeKey]; ok && existing != nil {
			continue
		}
		info.choiceFields = append(info.choiceFields, f)
		info.fieldByType[typeKey] = &info.choiceFields[len(info.choiceFields)-1]
	}
	// Fix pointers after slice growth.
	for i := range info.choiceFields {
		info.fieldByType[info.choiceFields[i].typeKey] = &info.choiceFields[i]
	}
	return info
}

func criticalityValue(s string) (int64, string) {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "reject":
		return 0, "CriticalityReject"
	case "ignore":
		return 1, "CriticalityIgnore"
	case "notify":
		return 2, "CriticalityNotify"
	default:
		return 0, "CriticalityReject"
	}
}

func presenceValue(s string) (int64, string) {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "mandatory":
		return 2, "PresenceMandatory"
	case "conditional":
		return 1, "PresenceConditional"
	case "optional":
		return 0, "PresenceOptional"
	default:
		return 0, "PresenceOptional"
	}
}

func (z *zigGen) isEnumeratedGoType(typeName string) bool {
	if typeName == "" || typeName == "int64" || typeName == "bool" || typeName == "[]byte" || typeName == "struct{}" || typeName == "runtime.BitString" {
		return false
	}
	safe := semantic.SanitizeGoIdent(typeName)
	if e := z.entries[safe]; e != nil && e.assignment != nil && e.assignment.Type != nil {
		return e.assignment.Type.Kind == ast.KindEnumerated
	}
	if a := z.sem.FindAssignment(safe); a != nil && a.Type != nil {
		return a.Type.Kind == ast.KindEnumerated
	}
	return false
}

func (z *zigGen) toI64Expr(typeName, expr string) string {
	if z.isEnumeratedGoType(typeName) {
		return fmt.Sprintf("@as(i64, @intFromEnum(%s))", expr)
	}
	return expr
}

func (z *zigGen) emitEncodeGoType(b *zbuf, goType, expr, indent, bvar string) {
	switch goType {
	case "int64":
		b.add("%stry %s.encodeSemiConstrainedInt(%s, 0);", indent, bvar, expr)
	case "bool":
		b.add("%stry %s.encodeBoolean(%s);", indent, bvar, expr)
	case "struct{}":
		b.add("%stry %s.encodeNull();", indent, bvar)
	case "[]byte":
		b.add("%stry %s.encodeOctetString(%s, 0, -1);", indent, bvar, expr)
	case "runtime.BitString":
		b.add("%stry %s.encodeBitString((%s).data, @intCast((%s).bit_len), 0, -1);", indent, bvar, expr, expr)
	default:
		safe := semantic.SanitizeGoIdent(goType)
		b.add("%stry internal.encode_%s(%s, &%s);", indent, safe, bvar, expr)
	}
}

func (z *zigGen) emitEncodeGoTypePtr(b *zbuf, goType, ptrExpr, indent, bvar string) {
	switch goType {
	case "[]byte":
		b.add("%stry %s.encodeOctetString(%s.*, 0, -1);", indent, bvar, ptrExpr)
	case "int64":
		b.add("%stry %s.encodeSemiConstrainedInt(%s.*, 0);", indent, bvar, ptrExpr)
	case "bool":
		b.add("%stry %s.encodeBoolean(%s.*);", indent, bvar, ptrExpr)
	case "runtime.BitString":
		b.add("%stry %s.encodeBitString((%s.*).data, @intCast((%s.*).bit_len), 0, -1);", indent, bvar, ptrExpr, ptrExpr)
	default:
		safe := semantic.SanitizeGoIdent(goType)
		b.add("%stry internal.encode_%s(%s, %s);", indent, safe, bvar, ptrExpr)
	}
}

func (z *zigGen) emitDecodeGoTypeAssign(b *zbuf, goType, target, indent, bvar string) {
	switch goType {
	case "int64":
		b.add("%s%s = try %s.decodeSemiConstrainedInt(0);", indent, target, bvar)
	case "bool":
		b.add("%s%s = try %s.decodeBoolean();", indent, target, bvar)
	case "struct{}":
		b.add("%stry %s.decodeNull();", indent, bvar)
		b.add("%s%s = {};", indent, target)
	case "[]byte":
		b.add("%s%s = try %s.decodeOctetString(0, -1);", indent, target, bvar)
	case "runtime.BitString":
		b.add("%s%s = try %s.decodeBitString(0, -1);", indent, target, bvar)
	default:
		safe := semantic.SanitizeGoIdent(goType)
		b.add("%s%s = try internal.decode_%s(%s);", indent, target, safe, bvar)
	}
}

func (z *zigGen) emitZigIESet(e *zigEntry) {
	info := e.ieSetInfo
	if info == nil {
		info = z.buildIESetInfo(e.assignment)
	}
	var b zbuf
	zigHeader(&b)
	tname := zigTypeRef(info.varName)
	if info.empty {
		b.add("// %s is an empty IE set of CLASS %s", info.varName, info.className)
		b.add("pub const %s = struct {", tname)
		z.emitTypeMethodsStruct(&b, tname)
		b.add("};")
		b.add("")
		b.add("pub fn encodeImpl(b: *runtime.Encoder, v: *const %s) runtime.Error!void { _ = v; b.setPath(\"%s\"); }", tname, info.varName)
		b.add("pub fn decodeImpl(b: *runtime.Decoder) runtime.Error!%s {", tname)
		b.add("    try b.enter();")
		b.add("    defer b.leave();")
		b.add("    b.setPath(\"%s\");", info.varName)
		b.add("    return .{};")
		b.add("}")
		b.add("pub fn validateImpl(v: *const %s) runtime.Error!void { _ = v; }", tname)
		z.files[z.zigFileName(info.varName)] = b.String()
		z.addExportEntry(info.varName)
		return
	}
	b.add("// %s is an IE type of CLASS %s", info.varName, info.className)
	b.add("pub const %s = struct {", tname)
	b.add("    %s: %s = %s,", info.idFieldZig, info.idTypeZig, z.defaultForZigEntryBase(info.idTypeZig))
	b.add("    %s: %s = %s,", info.critFieldZig, info.critTypeZig, z.defaultForZigEntryBase(info.critTypeZig))
	b.add("    %s: root.%s = .{ .none = {} },", info.valueFieldZig, info.choiceName)
	b.add("    unknown_value: ?[]u8 = null,")
	b.add("")
	z.emitTypeMethodsStruct(&b, tname)
	b.add("};")
	b.add("")
	// Constants for criticality/presence per variant.
	seenCrit := map[string]bool{}
	seenPres := map[string]bool{}
	for _, entry := range info.entries {
		fv, ok := info.valueFields[entry.Value]
		if !ok {
			continue
		}
		goName := semantic.ObjectSetFieldGoName(fv)
		if entry.Criticality != "" {
			cname := info.choiceName + goName + "Criticality"
			if !seenCrit[cname] {
				seenCrit[cname] = true
				v, _ := criticalityValue(entry.Criticality)
				z.addZigConst(cname, v)
			}
		}
		if entry.Presence != "" {
			pname := info.choiceName + goName + "Presence"
			if !seenPres[pname] {
				seenPres[pname] = true
				v, _ := presenceValue(entry.Presence)
				z.addZigConst(pname, v)
			}
		}
	}
	// encode
	b.add("pub fn encodeImpl(b: *runtime.Encoder, v: *const %s) runtime.Error!void {", tname)
	b.add("    b.setPath(\"%s\");", info.varName)
	b.add("    b.setIeContext(%s, %s);", z.toI64Expr(info.idTypeGo, "v."+info.idFieldZig), z.toI64Expr(info.critTypeGo, "v."+info.critFieldZig))
	z.emitEncodeGoType(&b, info.idTypeGo, "v."+info.idFieldZig, "    ", "b")
	z.emitEncodeGoType(&b, info.critTypeGo, "v."+info.critFieldZig, "    ", "b")
	b.add("    if (v.unknown_value) |data| {")
	b.add("        try b.encodeOctetString(data, 0, -1);")
	b.add("        return;")
	b.add("    }")
	b.add("    switch (v.%s) {", info.valueFieldZig)
	b.add("        .none => {},")
	for i, f := range info.choiceFields {
		variant := f.variant
		if f.isBytes {
			b.add("        .%s => |payload| {", variant)
			b.add("            b.setPath(\"%s.%s.%s\");", info.varName, info.valueFieldZig, f.goName)
			b.add("            if (b.encoding == .aper) b.alignToByte();")
			b.add("            try b.encodeOctetString(payload, 0, -1);")
			b.add("        },")
			continue
		}
		b.add("        .%s => |payload| {", variant)
		b.add("            b.setPath(\"%s.%s.%s\");", info.varName, info.valueFieldZig, f.goName)
		b.add("            var child_storage = b.newChild();")
		b.add("            defer child_storage.deinit();")
		b.add("            const child = &child_storage;")
		if f.usesContaining {
			b.add("            try internal.encode_%s(child, payload);", f.namedType)
		} else if f.usesValue {
			if f.goType == "runtime.BitString" {
				b.add("            try child.encodeBitString(payload.data, @intCast(payload.bit_len), %s, %s);", f.minBits, f.maxBits)
			} else if f.fieldType != nil && f.fieldType.Kind == ast.KindInteger {
				z.zigIntEncodeCall(&b, *f.fieldType, "payload", "            ", "child")
			} else {
				z.emitEncodeGoType(&b, f.goType, "payload", "            ", "child")
			}
		} else if f.goType == "runtime.BitString" {
			b.add("            try child.encodeBitString((payload.*).data, @intCast((payload.*).bit_len), %s, %s);", f.minBits, f.maxBits)
		} else if f.fieldType != nil && f.fieldType.Kind == ast.KindInteger {
			z.zigIntEncodeCall(&b, *f.fieldType, "payload.*", "            ", "child")
		} else {
			z.emitEncodeGoTypePtr(&b, f.goType, "payload", "            ", "child")
		}
		b.add("            if (b.encoding == .aper) b.alignToByte();")
		b.add("            try b.encodeOctetString(child.bytes(), 0, -1);")
		b.add("        },")
		_ = i
	}
	b.add("    }")
	b.add("}")
	b.add("")
	// decode
	b.add("pub fn decodeImpl(b: *runtime.Decoder) runtime.Error!%s {", tname)
	b.add("    try b.enter();")
	b.add("    defer b.leave();")
	b.add("    b.setPath(\"%s\");", info.varName)
	b.add("    var v: %s = .{};", tname)
	z.emitDecodeGoTypeAssign(&b, info.idTypeGo, "v."+info.idFieldZig, "    ", "b")
	z.emitDecodeGoTypeAssign(&b, info.critTypeGo, "v."+info.critFieldZig, "    ", "b")
	b.add("    b.setIeContext(%s, %s);", z.toI64Expr(info.idTypeGo, "v."+info.idFieldZig), z.toI64Expr(info.critTypeGo, "v."+info.critFieldZig))
	b.add("    switch (v.%s) {", info.idFieldZig)
	seenIDs := map[string]bool{}
	for _, entry := range info.entries {
		idConst := z.sem.IDRefToConstName(info.idTypeGo, entry.ID)
		idName := zigIdent(semantic.SanitizeGoIdent(idConst))
		if seenIDs[idName] {
			continue
		}
		seenIDs[idName] = true
		f, ok := info.fieldByType[entry.Value]
		if !ok {
			continue
		}
		b.add("        root.%s => {", idName)
		b.add("            b.setPath(\"%s.%s.%s\");", info.varName, info.valueFieldZig, f.goName)
		if f.isBytes {
			b.add("            if (b.encoding == .aper) b.alignToByte();")
			b.add("            v.%s = .{ .%s = try b.decodeOctetString(0, -1) };", info.valueFieldZig, f.variant)
		} else {
			b.add("            if (b.encoding == .aper) b.alignToByte();")
			b.add("            const data = try b.decodeOctetString(0, -1);")
			b.add("            var child_storage = b.child(data);")
			b.add("            const child = &child_storage;")
			if f.usesContaining {
				b.add("            const val = try internal.decode_%s(child);", f.namedType)
				b.add("            const ptr = try b.create(%s);", f.zigType)
				b.add("            ptr.* = val;")
				b.add("            v.%s = .{ .%s = ptr };", info.valueFieldZig, f.variant)
			} else if expr, ok := z.decodeIESetFieldExpr(*f, info, "child"); ok {
				if f.usesValue {
					b.add("            v.%s = .{ .%s = %s };", info.valueFieldZig, f.variant, expr)
				} else {
					b.add("            const ptr = try b.create(%s);", f.zigType)
					b.add("            ptr.* = %s;", expr)
					b.add("            v.%s = .{ .%s = ptr };", info.valueFieldZig, f.variant)
				}
			} else {
				b.add("            var val_tmp: %s = undefined;", f.zigType)
				if f.goType == "runtime.BitString" {
					b.add("            val_tmp = try child.decodeBitString(%s, %s);", f.minBits, f.maxBits)
				} else if f.fieldType != nil && f.fieldType.Kind == ast.KindInteger {
					z.emitDecodeValueTo(&b, *f.fieldType, "val_tmp", false, "            ", info.varName, "", "child")
				} else {
					z.emitDecodeGoTypeAssign(&b, f.goType, "val_tmp", "            ", "child")
				}
				if f.usesValue {
					b.add("            v.%s = .{ .%s = val_tmp };", info.valueFieldZig, f.variant)
				} else {
					b.add("            const ptr = try b.create(%s);", f.zigType)
					b.add("            ptr.* = val_tmp;")
					b.add("            v.%s = .{ .%s = ptr };", info.valueFieldZig, f.variant)
				}
			}
		}
		b.add("        },")
	}
	b.add("        else => {")
	b.add("            v.unknown_value = try b.decodeOctetString(0, -1);")
	b.add("        },")
	b.add("    }")
	b.add("    return v;")
	b.add("}")
	b.add("")
	// validate
	b.add("pub fn validateImpl(v: *const %s) runtime.Error!void {", tname)
	seenIDs = map[string]bool{}
	b.add("    switch (v.%s) {", info.idFieldZig)
	for _, entry := range info.entries {
		idConst := z.sem.IDRefToConstName(info.idTypeGo, entry.ID)
		idName := zigIdent(semantic.SanitizeGoIdent(idConst))
		if seenIDs[idName] {
			continue
		}
		seenIDs[idName] = true
		f, ok := info.fieldByType[entry.Value]
		if !ok {
			continue
		}
		b.add("        root.%s => {", idName)
		b.add("            switch (v.%s) {", info.valueFieldZig)
		if f.isBytes {
			b.add("                .%s => {},", f.variant)
		} else {
			b.add("                .%s => |payload| {", f.variant)
			if f.usesContaining {
				b.add("                    internal.validate_%s(payload) catch return error.ConstraintViolation;", f.namedType)
			} else if f.namedType != "" && z.namedValidateExists(f.namedType) {
				if f.usesValue {
					b.add("                    internal.validate_%s(&payload) catch return error.ConstraintViolation;", f.namedType)
				} else {
					b.add("                    internal.validate_%s(payload) catch return error.ConstraintViolation;", f.namedType)
				}
			} else {
				b.add("                    _ = payload;")
			}
			b.add("                },")
		}
		b.add("                else => return error.ConstraintViolation,")
		b.add("            }")
		if entry.Criticality != "" {
			_, critConst := criticalityValue(entry.Criticality)
			b.add("            if (v.%s != root.%s) return error.ConstraintViolation;", info.critFieldZig, critConst)
		}
		b.add("            return;")
		b.add("        },")
	}
	b.add("        else => {")
	b.add("            if (v.unknown_value == null) return error.ConstraintViolation;")
	b.add("            return;")
	b.add("        },")
	b.add("    }")
	b.add("}")
	z.files[z.zigFileName(info.varName)] = b.String()
	z.addExportEntry(info.varName)
}

func (z *zigGen) decodeIESetFieldExpr(f zigIESetChoiceField, info *zigIESetInfo, bvar string) (string, bool) {
	if f.usesContaining {
		return "", false
	}
	if f.goType == "runtime.BitString" {
		return fmt.Sprintf("try %s.decodeBitString(%s, %s)", bvar, f.minBits, f.maxBits), true
	}
	if f.fieldType != nil && f.fieldType.Kind == ast.KindInteger {
		return z.decodeValueExpr(*f.fieldType, info.varName, "", bvar)
	}
	switch f.goType {
	case "int64":
		return fmt.Sprintf("try %s.decodeSemiConstrainedInt(0)", bvar), true
	case "bool":
		return fmt.Sprintf("try %s.decodeBoolean()", bvar), true
	case "[]byte":
		return fmt.Sprintf("try %s.decodeOctetString(0, -1)", bvar), true
	case "struct{}":
		return "", false
	}
	if f.namedType != "" {
		return fmt.Sprintf("try internal.decode_%s(%s)", f.namedType, bvar), true
	}
	return "", false
}

func (z *zigGen) namedValidateExists(name string) bool {
	name = strings.TrimPrefix(name, "root.")
	if z.entries[name] != nil {
		return true
	}
	if z.sem.FindAssignment(name) != nil {
		return true
	}
	return false
}

func (z *zigGen) emitZigIESetChoice(e *zigEntry) {
	info := e.ieSetInfo
	if info == nil {
		return
	}
	var b zbuf
	zigHeader(&b)
	tname := zigTypeRef(info.choiceName)
	b.add("// %s is a CHOICE type for %s values", info.choiceName, info.varName)
	b.add("pub const %s = union(enum) {", tname)
	b.add("    none: void,")
	for _, f := range info.choiceFields {
		b.add("    %s: %s,", f.variant, f.storage)
	}
	b.add("")
	z.emitTypeMethodsUnion(&b, tname)
	b.add("};")
	b.add("")
	b.add("pub fn encodeImpl(b: *runtime.Encoder, v: *const %s) runtime.Error!void {", tname)
	b.add("    b.setPath(\"%s\");", info.choiceName)
	b.add("    switch (v.*) {")
	b.add("        .none => return b.fail(error.ConstraintViolation),")
	for i, f := range info.choiceFields {
		b.add("        .%s => |payload| {", f.variant)
		b.add("            try b.encodeEnumerated(%d, %d);", i, len(info.choiceFields))
		if f.isBytes {
			b.add("            try b.encodeOctetString(payload, 0, -1);")
		} else if f.usesContaining {
			b.add("            var child_storage = b.newChild();")
			b.add("            defer child_storage.deinit();")
			b.add("            const child = &child_storage;")
			b.add("            try internal.encode_%s(child, payload);", f.namedType)
			b.add("            try b.encodeOctetString(child.bytes(), 0, -1);")
		} else if f.usesValue {
			if f.goType == "runtime.BitString" {
				b.add("            try b.encodeBitString(payload.data, @intCast(payload.bit_len), %s, %s);", f.minBits, f.maxBits)
			} else if f.fieldType != nil && f.fieldType.Kind == ast.KindInteger {
				z.zigIntEncodeCall(&b, *f.fieldType, "payload", "            ", "b")
			} else {
				z.emitEncodeGoType(&b, f.goType, "payload", "            ", "b")
			}
		} else if f.goType == "runtime.BitString" {
			b.add("            try b.encodeBitString((payload.*).data, @intCast((payload.*).bit_len), %s, %s);", f.minBits, f.maxBits)
		} else if f.fieldType != nil && f.fieldType.Kind == ast.KindInteger {
			z.zigIntEncodeCall(&b, *f.fieldType, "payload.*", "            ", "b")
		} else {
			z.emitEncodeGoTypePtr(&b, f.goType, "payload", "            ", "b")
		}
		b.add("        },")
	}
	b.add("    }")
	b.add("}")
	b.add("")
	b.add("pub fn decodeImpl(b: *runtime.Decoder) runtime.Error!%s {", tname)
	b.add("    try b.enter();")
	b.add("    defer b.leave();")
	b.add("    b.setPath(\"%s\");", info.choiceName)
	b.add("    const idx = try b.decodeEnumerated(%d);", len(info.choiceFields))
	b.add("    switch (idx) {")
	for i, f := range info.choiceFields {
		b.add("        %d => {", i)
		if f.isBytes {
			b.add("            return .{ .%s = try b.decodeOctetString(0, -1) };", f.variant)
		} else if f.usesValue {
			if expr, ok := z.decodeIESetFieldExpr(f, info, "b"); ok {
				b.add("            return .{ .%s = %s };", f.variant, expr)
			} else {
				b.add("            var val_tmp: %s = undefined;", f.zigType)
				if f.goType == "runtime.BitString" {
					b.add("            val_tmp = try b.decodeBitString(%s, %s);", f.minBits, f.maxBits)
				} else if f.fieldType != nil && f.fieldType.Kind == ast.KindInteger {
					z.emitDecodeValueTo(&b, *f.fieldType, "val_tmp", false, "            ", info.varName, "", "b")
				} else {
					z.emitDecodeGoTypeAssign(&b, f.goType, "val_tmp", "            ", "b")
				}
				b.add("            return .{ .%s = val_tmp };", f.variant)
			}
		} else {
			if f.usesContaining {
				b.add("            if (b.encoding == .aper) b.alignToByte();")
				b.add("            const data = try b.decodeOctetString(0, -1);")
				b.add("            var child_storage = b.child(data);")
				b.add("            const child = &child_storage;")
				b.add("            const val = try internal.decode_%s(child);", f.namedType)
				b.add("            const ptr = try b.create(%s);", f.zigType)
				b.add("            ptr.* = val;")
				b.add("            return .{ .%s = ptr };", f.variant)
			} else if expr, ok := z.decodeIESetFieldExpr(f, info, "b"); ok {
				b.add("            const ptr = try b.create(%s);", f.zigType)
				b.add("            ptr.* = %s;", expr)
				b.add("            return .{ .%s = ptr };", f.variant)
			} else {
				b.add("            if (b.encoding == .aper) b.alignToByte();")
				b.add("            var val_tmp: %s = undefined;", f.zigType)
				if f.goType == "runtime.BitString" {
					b.add("            val_tmp = try b.decodeBitString(%s, %s);", f.minBits, f.maxBits)
				} else if f.fieldType != nil && f.fieldType.Kind == ast.KindInteger {
					z.emitDecodeValueTo(&b, *f.fieldType, "val_tmp", false, "            ", info.varName, "", "b")
				} else {
					z.emitDecodeGoTypeAssign(&b, f.goType, "val_tmp", "            ", "b")
				}
				b.add("            const ptr = try b.create(%s);", f.zigType)
				b.add("            ptr.* = val_tmp;")
				b.add("            return .{ .%s = ptr };", f.variant)
			}
		}
		b.add("        },")
	}
	b.add("        else => return b.fail(error.ConstraintViolation),")
	b.add("    }")
	b.add("}")
	b.add("")
	b.add("pub fn validateImpl(v: *const %s) runtime.Error!void { _ = v; }", tname)
	z.files[z.zigFileName(info.choiceName)] = b.String()
	z.addExportEntry(info.choiceName)
}

// zigEntryValueChoice generation lives in protocol file to keep helper near
// procedure open type generation.
func (z *zigGen) emitZigValueChoice(e *zigEntry) {
	var b zbuf
	zigHeader(&b)
	tname := zigTypeRef(e.choiceName)
	b.add("// %s is a CHOICE type", e.choiceName)
	b.add("pub const %s = union(enum) {", tname)
	b.add("    none: void,")
	for _, f := range e.choiceFields {
		if f.isBytes {
			b.add("    %s: []u8,", f.variantName)
		} else {
			b.add("    %s: *%s,", f.variantName, f.zigType)
		}
	}
	b.add("")
	z.emitTypeMethodsUnion(&b, tname)
	b.add("};")
	b.add("")
	b.add("pub fn encodeImpl(b: *runtime.Encoder, v: *const %s) runtime.Error!void {", tname)
	b.add("    b.setPath(\"%s\");", e.choiceName)
	b.add("    switch (v.*) {")
	b.add("        .none => {")
	b.add("            try b.encodeEnumerated(0, %d);", len(e.choiceFields))
	b.add("            return;")
	b.add("        },")
	for i, f := range e.choiceFields {
		b.add("        .%s => |payload| {", f.variantName)
		b.add("            try b.encodeEnumerated(%d, %d);", i, len(e.choiceFields))
		if f.isBytes {
			b.add("            try b.encodeOctetString(payload, 0, -1);")
		} else if f.fieldType != nil && f.fieldType.Kind == ast.KindInteger {
			z.zigIntEncodeCall(&b, *f.fieldType, "payload.*", "            ", "b")
		} else {
			z.emitEncodeGoTypePtr(&b, f.goType, "payload", "            ", "b")
		}
		b.add("        },")
	}
	b.add("    }")
	b.add("}")
	b.add("")
	b.add("pub fn decodeImpl(b: *runtime.Decoder) runtime.Error!%s {", tname)
	b.add("    try b.enter();")
	b.add("    defer b.leave();")
	b.add("    b.setPath(\"%s\");", e.choiceName)
	b.add("    const idx = try b.decodeEnumerated(%d);", len(e.choiceFields))
	b.add("    switch (idx) {")
	for i, f := range e.choiceFields {
		b.add("        %d => {", i)
		if f.isBytes {
			b.add("            return .{ .%s = try b.decodeOctetString(0, -1) };", f.variantName)
		} else {
			if f.fieldType != nil && f.fieldType.Kind == ast.KindInteger {
				if expr, ok := z.decodeValueExpr(*f.fieldType, e.choiceName, "", "b"); ok {
					b.add("            const ptr = try b.create(%s);", f.zigType)
					b.add("            ptr.* = %s;", expr)
					b.add("            return .{ .%s = ptr };", f.variantName)
					b.add("        },")
					continue
				}
			} else if f.goType != "" && f.goType != "any" {
				b.add("            const ptr = try b.create(%s);", f.zigType)
				b.add("            ptr.* = try internal.decode_%s(b);", semantic.SanitizeGoIdent(f.goType))
				b.add("            return .{ .%s = ptr };", f.variantName)
				b.add("        },")
				continue
			}
			b.add("            var val_tmp: %s = undefined;", f.zigType)
			if f.fieldType != nil && f.fieldType.Kind == ast.KindInteger {
				z.emitDecodeValueTo(&b, *f.fieldType, "val_tmp", false, "            ", e.choiceName, "", "b")
			} else {
				z.emitDecodeGoTypeAssign(&b, f.goType, "val_tmp", "            ", "b")
			}
			b.add("            const ptr = try b.create(%s);", f.zigType)
			b.add("            ptr.* = val_tmp;")
			b.add("            return .{ .%s = ptr };", f.variantName)
		}
		b.add("        },")
	}
	b.add("        else => return b.fail(error.ConstraintViolation),")
	b.add("    }")
	b.add("}")
	b.add("")
	b.add("pub fn validateImpl(v: *const %s) runtime.Error!void { _ = v; }", tname)
	z.files[z.zigFileName(e.choiceName)] = b.String()
	z.addExportEntry(e.choiceName)
}

func (z *zigGen) extractProcConstName(expr string) string {
	s := strings.TrimSpace(expr)
	if i := strings.Index(s, "("); i >= 0 {
		j := strings.LastIndex(s, ")")
		if j > i {
			s = s[i+1 : j]
		}
	}
	return zigIdent(semantic.SanitizeGoIdent(s))
}

func (z *zigGen) procAltVariant(typeName string) string {
	return toZigFieldName(semantic.IEFieldName(typeName))
}

func (z *zigGen) emitZigProcedureSequence(b *zbuf, a *ast.Assignment, tname, className, valueField string) {
	var valueTypeGo string
	if len(a.Type.Fields) >= 3 {
		valueTypeGo = z.sem.FieldTypeName(a.Type.Fields[2].Type)
	}
	if valueTypeGo == "" {
		valueTypeGo = semantic.SanitizeGoIdent(valueField) + "Value"
	}
	valueType := z.goTypeStringToZig(valueTypeGo)
	alts := append([]semantic.ClassAlt(nil), z.sem.ClassFieldAlts[className][valueField]...)
	sort.Slice(alts, func(i, j int) bool { return alts[i].ProcConst < alts[j].ProcConst })
	b.add("// %s is a SEQUENCE type", a.Name)
	b.add("pub const %s = struct {", tname)
	b.add("    procedure_code: root.ProcedureCode = %s,", z.defaultForZigEntryBase("root.ProcedureCode"))
	b.add("    criticality: root.Criticality = %s,", z.defaultForZigEntryBase("root.Criticality"))
	b.add("    value: %s = .{ .none = {} },", valueType)
	b.add("")
	z.emitTypeMethodsStruct(b, tname)
	b.add("};")
	b.add("")
	b.add("pub fn encodeImpl(b: *runtime.Encoder, v: *const %s) runtime.Error!void {", tname)
	b.add("    b.setPath(\"%s\");", a.Name)
	b.add("    b.setProcedureContext(%s, %s);", z.toI64Expr("ProcedureCode", "v.procedure_code"), z.toI64Expr("Criticality", "v.criticality"))
	b.add("    try internal.encode_ProcedureCode(b, &v.procedure_code);")
	b.add("    try internal.encode_Criticality(b, &v.criticality);")
	b.add("    if (b.encoding == .aper) b.alignToByte();")
	b.add("    var payload = b.newChild();")
	b.add("    defer payload.deinit();")
	b.add("    switch (v.procedure_code) {")
	seen := map[string]bool{}
	for _, alt := range alts {
		cname := z.extractProcConstName(alt.ProcConst)
		if seen[cname] {
			continue
		}
		seen[cname] = true
		tnameAlt := semantic.SanitizeGoIdent(alt.TypeName)
		variant := z.procAltVariant(alt.TypeName)
		b.add("        root.%s => {", cname)
		b.add("            b.setPath(\"%s.Value.%s\");", a.Name, tnameAlt)
		b.add("            switch (v.value) {")
		b.add("                .%s => |payload_val| {", variant)
		b.add("                    try internal.encode_%s(&payload, payload_val);", tnameAlt)
		b.add("                },")
		b.add("                else => return b.fail(error.ConstraintViolation),")
		b.add("            }")
		b.add("        },")
	}
	b.add("        else => return b.fail(error.ConstraintViolation),")
	b.add("    }")
	b.add("    try b.encodeOctetString(payload.bytes(), 0, -1);")
	b.add("}")
	b.add("")
	b.add("pub fn decodeImpl(b: *runtime.Decoder) runtime.Error!%s {", tname)
	b.add("    try b.enter();")
	b.add("    defer b.leave();")
	b.add("    b.setPath(\"%s\");", a.Name)
	b.add("    var v: %s = .{};", tname)
	b.add("    v.procedure_code = try internal.decode_ProcedureCode(b);")
	b.add("    v.criticality = try internal.decode_Criticality(b);")
	b.add("    b.setProcedureContext(%s, %s);", z.toI64Expr("ProcedureCode", "v.procedure_code"), z.toI64Expr("Criticality", "v.criticality"))
	b.add("    if (b.encoding == .aper) b.alignToByte();")
	b.add("    const data = try b.decodeOctetString(0, -1);")
	b.add("    var payload = b.child(data);")
	b.add("    switch (v.procedure_code) {")
	seen = map[string]bool{}
	for _, alt := range alts {
		cname := z.extractProcConstName(alt.ProcConst)
		if seen[cname] {
			continue
		}
		seen[cname] = true
		tnameAlt := semantic.SanitizeGoIdent(alt.TypeName)
		variant := z.procAltVariant(alt.TypeName)
		b.add("        root.%s => {", cname)
		if alt.Criticality != "" {
			b.add("            if (v.criticality != root.%s) return b.fail(error.ConstraintViolation);", alt.Criticality)
		}
		b.add("            b.setPath(\"%s.Value.%s\");", a.Name, tnameAlt)
		b.add("            const ptr = try b.create(root.%s);", tnameAlt)
		b.add("            ptr.* = try internal.decode_%s(&payload);", tnameAlt)
		b.add("            v.value = .{ .%s = ptr };", variant)
		b.add("        },")
	}
	b.add("        else => return b.fail(error.ConstraintViolation),")
	b.add("    }")
	b.add("    return v;")
	b.add("}")
	b.add("")
	b.add("pub fn validateImpl(v: *const %s) runtime.Error!void { _ = v; }", tname)
}

func (z *zigGen) emitConstantsFile() {
	var b zbuf
	b.add("// Code generated by OpenAirCore Asn1Codec; DO NOT EDIT.")
	b.add("// Copyright 2026 南京锐空达")
	for _, c := range z.consts {
		if c.enumType != "" {
			b.add("pub const %s: @import(\"%s\").%s = .%s;", c.name, z.zigFileName(c.enumType), zigTypeRef(c.enumType), c.enumVariant)
		} else {
			b.add("pub const %s: i64 = %s;", c.name, c.value)
		}
	}
	z.files["zzz_constants.zig"] = b.String()
}

func (z *zigGen) emitRootFile() {
	var b zbuf
	b.add("// Code generated by OpenAirCore Asn1Codec; DO NOT EDIT.")
	b.add("// Copyright 2026 南京锐空达")
	b.add("const std = @import(\"std\");")
	b.add("pub const runtime = @import(\"zigruntime\");")
	b.add("pub const codec = @import(\"codec.zig\");")
	b.add("")
	b.add("pub const default_encoding: runtime.Encoding = .%s;", z.encoding)
	b.add("")
	used := map[string]bool{}
	idx := 0
	for _, name := range z.order {
		e := z.entries[name]
		if e == nil {
			continue
		}
		alias := fmt.Sprintf("_m%d", idx)
		idx++
		fileName := z.zigFileName(name)
		b.add("const %s = @import(\"%s\");", alias, fileName)
		tname := zigTypeRef(name)
		if !used[tname] {
			used[tname] = true
			b.add("pub const %s = %s.%s;", tname, alias, tname)
		}
	}
	b.add("")
	for _, c := range z.consts {
		if used[c.name] {
			continue
		}
		used[c.name] = true
		b.add("pub const %s = @import(\"zzz_constants.zig\").%s;", c.name, c.name)
	}
	z.files["root.zig"] = b.String()
}

func (z *zigGen) emitInternalFile() {
	var b zbuf
	b.add("// Code generated by OpenAirCore Asn1Codec; DO NOT EDIT.")
	b.add("// Copyright 2026 南京锐空达")
	b.add("")
	used := map[string]bool{}
	idx := 0
	for _, name := range z.order {
		e := z.entries[name]
		if e == nil {
			continue
		}
		alias := fmt.Sprintf("_m%d", idx)
		idx++
		fileName := z.zigFileName(name)
		b.add("const %s = @import(\"%s\");", alias, fileName)
		fnEncode := "encode_" + semantic.SanitizeGoIdent(name)
		fnDecode := "decode_" + semantic.SanitizeGoIdent(name)
		fnValidate := "validate_" + semantic.SanitizeGoIdent(name)
		if !used[fnEncode] {
			used[fnEncode] = true
			b.add("pub const %s = %s.encodeImpl;", fnEncode, alias)
		}
		if !used[fnDecode] {
			used[fnDecode] = true
			b.add("pub const %s = %s.decodeImpl;", fnDecode, alias)
		}
		if !used[fnValidate] {
			used[fnValidate] = true
			b.add("pub const %s = %s.validateImpl;", fnValidate, alias)
		}
	}
	z.files["_internal.zig"] = b.String()
}

func (z *zigGen) emitCodecFile() {
	var b zbuf
	b.add("// Code generated by OpenAirCore Asn1Codec; DO NOT EDIT.")
	b.add("// Copyright 2026 南京锐空达")
	b.add("const _internal = @import(\"_internal.zig\");")
	b.add("const _simple = @import(\"simple_codec.zig\");")
	b.add("")
	used := map[string]bool{}
	for _, name := range z.order {
		e := z.entries[name]
		if e == nil {
			continue
		}
		pairs := []struct {
			prefix string
			legacy string
		}{
			{"encode", "encode_"},
			{"decode", "decode_"},
			{"validate", "validate_"},
		}
		for _, pair := range pairs {
			pubName := zigCodecPublicName(pair.prefix, name)
			if used[pubName] {
				continue
			}
			used[pubName] = true
			legacy := pair.legacy + semantic.SanitizeGoIdent(name)
			b.add("pub const %s = _internal.%s;", pubName, legacy)
		}
	}
	b.add("")
	usedTypes := map[string]bool{}
	for _, name := range z.order {
		e := z.entries[name]
		if e == nil || z.entryHasTypeMethods(name) {
			continue
		}
		tname := zigTypeRef(name)
		if usedTypes[tname] {
			continue
		}
		usedTypes[tname] = true
		b.add("pub const %s = _simple.%s;", tname, tname)
	}
	z.files["codec.zig"] = b.String()

	var sb zbuf
	sb.add("// Code generated by OpenAirCore Asn1Codec; DO NOT EDIT.")
	sb.add("// Copyright 2026 南京锐空达")
	sb.add("const std = @import(\"std\");")
	sb.add("const runtime = @import(\"zigruntime\");")
	sb.add("const root = @import(\"root.zig\");")
	sb.add("const _internal = @import(\"_internal.zig\");")
	sb.add("")
	usedTypes = map[string]bool{}
	for _, name := range z.order {
		e := z.entries[name]
		if e == nil || z.entryHasTypeMethods(name) {
			continue
		}
		tname := zigTypeRef(name)
		if usedTypes[tname] {
			continue
		}
		usedTypes[tname] = true
		legacyName := semantic.SanitizeGoIdent(name)
		internalEnc := "encode_" + legacyName
		internalDec := "decode_" + legacyName
		internalVal := "validate_" + legacyName
		sb.add("/// Unified high-level API for simple type `%s`.", tname)
		sb.add("pub const %s = struct {", tname)
		sb.add("    pub const encode = _internal.%s;", internalEnc)
		sb.add("    pub const decode = _internal.%s;", internalDec)
		sb.add("    pub const validate = _internal.%s;", internalVal)
		sb.add("    pub fn encodeAlloc(value: *const root.%s, allocator: std.mem.Allocator, options: runtime.EncodeOptions, diag: ?*runtime.Diagnostic) runtime.Error![]u8 {", tname)
		sb.add("        return runtime.encodeAlloc(root.%s, allocator, root.default_encoding, value, options, diag, _internal.%s);", tname, internalEnc)
		sb.add("    }")
		sb.add("    pub fn encodeInto(value: *const root.%s, out: []u8, options: runtime.EncodeOptions, diag: ?*runtime.Diagnostic) runtime.Error!usize {", tname)
		sb.add("        return runtime.encodeInto(root.%s, root.default_encoding, value, out, options, diag, _internal.%s);", tname, internalEnc)
		sb.add("    }")
		sb.add("    pub fn decodeOwned(backing_allocator: std.mem.Allocator, input: []const u8, options: runtime.DecodeOptions, diag: ?*runtime.Diagnostic) runtime.Error!runtime.Decoded(root.%s) {", tname)
		sb.add("        return runtime.decodeOwned(root.%s, backing_allocator, root.default_encoding, input, options, diag, _internal.%s, _internal.%s);", tname, internalDec, internalVal)
		sb.add("    }")
		sb.add("    pub fn decodeWithArena(arena: *std.heap.ArenaAllocator, input: []const u8, options: runtime.DecodeOptions, diag: ?*runtime.Diagnostic) runtime.Error!root.%s {", tname)
		sb.add("        return runtime.decodeWithArena(root.%s, arena, root.default_encoding, input, options, diag, _internal.%s, _internal.%s);", tname, internalDec, internalVal)
		sb.add("    }")
		sb.add("    pub fn decodeWithAllocator(allocator: std.mem.Allocator, input: []const u8, options: runtime.DecodeOptions, diag: ?*runtime.Diagnostic) runtime.Error!root.%s {", tname)
		sb.add("        return runtime.decodeWithAllocator(root.%s, allocator, root.default_encoding, input, options, diag, _internal.%s, _internal.%s);", tname, internalDec, internalVal)
		sb.add("    }")
		sb.add("};")
	}
	z.files["simple_codec.zig"] = sb.String()
}
