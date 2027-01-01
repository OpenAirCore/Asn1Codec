package gogen

import (
	"strings"

	"codeup.aliyun.com/radionxt/Asn1Codec/ast"
	"codeup.aliyun.com/radionxt/Asn1Codec/generator/semantic"
)

// ── Field-level encode/decode ──

func rawAccess(access string) string {
	// Convert access pattern to unexported raw field name
	// v.MasterCellGroup -> v.masterCellGroup_Raw
	// (*v.Field) -> v.field_Raw (CHOICE context)
	s := access
	if strings.HasPrefix(s, "(*") && strings.HasSuffix(s, ")") {
		s = s[2 : len(s)-1]
	}
	if strings.HasPrefix(s, "v.") && !strings.Contains(s[2:], ".") {
		fieldName := s[2:]
		return "v." + strings.ToLower(fieldName[:1]) + fieldName[1:] + "_Raw"
	}
	if len(s) > 0 {
		return strings.ToLower(s[:1]) + s[1:] + "_Raw"
	}
	return s + "_Raw"
}

func (g *goGen) emitEncodeField(f ast.Field, ownerName string) {
	goName := semantic.ToGoExportedName(f.Name)
	goType, isSlice := g.sem.ContainerFieldTypeName(f, ownerName)
	g.emit("    runtime.Log.Debugf(\"encode field %s bitPos=%%d\", b.BitLen())", goName)
	if isSlice {
		var elemType *ast.Type
		if f.Type.Kind == ast.KindSequenceOf {
			elemType = f.Type.ElementType
		}
		g.emitSequenceOfEncode("v."+goName, goType, elemType, g.sem.ResolveContainerConstraints(f.Type))
	} else {
		g.emitEncodeFieldValue("v."+goName, f.Type)
	}
}

func (g *goGen) emitDecodeField(f ast.Field, ownerName string) {
	goName := semantic.ToGoExportedName(f.Name)
	goType, isSlice := g.sem.ContainerFieldTypeName(f, ownerName)
	g.emit("    runtime.Log.Debugf(\"decode field %s bitPos=%%d\", b.BitLen())", goName)
	if isSlice {
		var elemType *ast.Type
		if f.Type.Kind == ast.KindSequenceOf {
			elemType = f.Type.ElementType
		}
		g.emitSequenceOfDecode("v."+goName, goType, elemType, g.sem.ResolveContainerConstraints(f.Type))
	} else {
		g.emitDecodeFieldValue("v."+goName, f.Type)
	}
}

// ── SequenceOf encode/decode ──

func (g *goGen) emitSequenceOfEncode(access, goType string, elemType *ast.Type, sizeConstraints *ast.Constraints) {
	g.emitSequenceOfEncodeTo(access, goType, elemType, sizeConstraints, "b", "    ")
}

func (g *goGen) legacyEmitSequenceOfEncodeTo(access, goType string, elemType *ast.Type, sizeConstraints *ast.Constraints, bufVar, indent string) {
	_ = goType
	minS, maxS, minRef, maxRef := g.sem.SizeRange(sizeConstraints)
	if minS >= 0 && maxS >= 0 {
		g.emit("%sif err := %s.EncodeConstrainedInt(int64(len(%s)), %s, %s); err != nil {", indent, bufVar, access, semantic.ConstValueOrName(minS, minRef), semantic.ConstValueOrName(maxS, maxRef))
		g.emit("%s    return err", indent)
		g.emit("%s}", indent)
	} else if sizeConstraints != nil && minS >= 0 {
		g.emit("%sif err := %s.EncodeSemiConstrainedInt(int64(len(%s)-%s), 0); err != nil {", indent, bufVar, access, semantic.ConstValueOrName(minS, minRef))
		g.emit("%s    return err", indent)
		g.emit("%s}", indent)
	} else {
		g.emit("%sif err := %s.EncodeLengthDeterminant(int64(len(%s))); err != nil {", indent, bufVar, access)
		g.emit("%s    return err", indent)
		g.emit("%s}", indent)
	}
	g.emit("%sfor i := range %s {", indent, access)
	if elemType != nil {
		g.emitEncodeFieldValueTo("("+access+")[i]", *elemType, bufVar, indent+"    ")
	} else {
		g.emit("%s    if err := (%s)[i].Encode(%s); err != nil {", indent, access, bufVar)
		g.emit("%s        return err", indent)
		g.emit("%s    }", indent)
	}
	g.emit("%s}", indent)
}

func (g *goGen) emitSequenceOfDecode(access, goType string, elemType *ast.Type, sizeConstraints *ast.Constraints) {
	g.emitSequenceOfDecodeFrom(access, goType, elemType, sizeConstraints, "b", "    ")
}

func (g *goGen) legacyEmitSequenceOfDecodeFrom(access, goType string, elemType *ast.Type, sizeConstraints *ast.Constraints, bufVar, indent string) {
	isPtrSlice := strings.HasPrefix(goType, "[]*")
	elemGoType := strings.TrimPrefix(goType, "[]*")
	if !isPtrSlice {
		elemGoType = strings.TrimPrefix(goType, "[]")
	}
	minS, maxS, minRef, maxRef := g.sem.SizeRange(sizeConstraints)
	if minS >= 0 && maxS >= 0 {
		g.emit("%sn, _err := %s.DecodeConstrainedInt(%s, %s)", indent, bufVar, semantic.ConstValueOrName(minS, minRef), semantic.ConstValueOrName(maxS, maxRef))
		g.emit("%sif _err != nil { return _err }", indent)
	} else if sizeConstraints != nil && minS >= 0 {
		g.emit("%s_tmp, _err := %s.DecodeSemiConstrainedInt(0)", indent, bufVar)
		g.emit("%sif _err != nil { return _err }", indent)
		g.emit("%sn := _tmp + %s", indent, semantic.ConstValueOrName(minS, minRef))
	} else {
		g.emit("%sn, _, _err := %s.DecodeLengthDeterminant()", indent, bufVar)
		g.emit("%sif _err != nil { return _err }", indent)
	}
	g.emit("%sif err := runtime.CheckSliceAllocation[%s](%s, n); err != nil { return err }", indent, strings.TrimPrefix(goType, "[]"), bufVar)
	g.emit("%s%s = make(%s, int(n))", indent, access, goType)
	if elemType != nil {
		g.emit("%sfor i := 0; i < int(n); i++ {", indent)
		g.emitDecodeFieldValueFrom("("+access+")[i]", *elemType, bufVar, indent+"    ")
		g.emit("%s}", indent)
	} else if isPtrSlice {
		g.emit("%sfor i := 0; i < int(n); i++ {", indent)
		g.emit("%s    %s[i] = new(%s)", indent, access, elemGoType)
		g.emit("%s    if err := (%s)[i].Decode(%s); err != nil { return err }", indent, access, bufVar)
		g.emit("%s}", indent)
	} else {
		g.emit("%sfor i := 0; i < int(n); i++ {", indent)
		g.emit("%s    if err := (%s)[i].Decode(%s); err != nil { return err }", indent, access, bufVar)
		g.emit("%s}", indent)
	}
}

// ── Encode field value ──

func (g *goGen) emitEncodeFieldValue(access string, t ast.Type) {
	g.emitEncodeFieldValueTo(access, t, "b", "    ")
}

func (g *goGen) emitEncodeFieldValueTo(access string, t ast.Type, bufVar, indent string) {
	if g.sem.ParamNames[semantic.SanitizeGoIdent(t.Name)] {
		g.emit("%s// encode %s: parameterized type not implemented", indent, access)
		g.emit("%sif err := runtime.Unsupported(); err != nil { return err }", indent)
		return
	}
	switch t.Kind {
	case ast.KindInteger:
		kind, min, max, minRef, maxRef := g.sem.IntegerEncoding(t.Constraints)
		if t.Constraints != nil && t.Constraints.RangeExtensible && kind == semantic.IntEncodingConstrained {
			g.emit("%sif err := %s.EncodeExtensibleInt(int64(%s), %s, %s); err != nil { return err }", indent, bufVar, access, semantic.ConstValueOrName(min, minRef), semantic.ConstValueOrName(max, maxRef))
			return
		}
		switch kind {
		case semantic.IntEncodingFixed:
			g.emit("%s// fixed INTEGER %s with value %s encodes no bits", indent, access, semantic.ConstValueOrName(min, minRef))
		case semantic.IntEncodingConstrained:
			g.emit("%sruntime.Log.Debugf(\"  encode %s val=%%d\", int64(%s))", indent, access, access)
			g.emit("%sif err := %s.EncodeConstrainedInt(int64(%s), %s, %s); err != nil {", indent, bufVar, access, semantic.ConstValueOrName(min, minRef), semantic.ConstValueOrName(max, maxRef))
			g.emit("%s    return err", indent)
			g.emit("%s}", indent)
		case semantic.IntEncodingSemiConstrained:
			g.emit("%sruntime.Log.Debugf(\"  encode %s val=%%d\", int64(%s))", indent, access, access)
			g.emit("%sif err := %s.EncodeSemiConstrainedInt(int64(%s), %s); err != nil {", indent, bufVar, access, semantic.ConstValueOrName(min, minRef))
			g.emit("%s    return err", indent)
			g.emit("%s}", indent)
		default:
			g.emit("%sruntime.Log.Debugf(\"  encode %s val=%%d\", int64(%s))", indent, access, access)
			g.emit("%sif err := %s.EncodeUnconstrainedInt(int64(%s)); err != nil {", indent, bufVar, access)
			g.emit("%s    return err", indent)
			g.emit("%s}", indent)
		}
	case ast.KindBoolean:
		g.emit("%sruntime.Log.Debugf(\"  encode %s val=%%t\", bool(%s))", indent, access, access)
		g.emit("%sif err := %s.EncodeBoolean(bool(%s)); err != nil {", indent, bufVar, access)
		g.emit("%s    return err", indent)
		g.emit("%s}", indent)
	case ast.KindNull:
		g.emit("%sif err := %s.EncodeNull(); err != nil {", indent, bufVar)
		g.emit("%s    return err", indent)
		g.emit("%s}", indent)
	case ast.KindOctetString:
		if t.ContainingType != "" {
			g.emit("%sruntime.Log.Debugf(\"  encode %s (CONTAINING %s)\")", indent, access, semantic.SanitizeGoIdent(t.ContainingType))
			nilCheck := access
			if strings.HasPrefix(access, "(*") && strings.HasSuffix(access, ")") {
				nilCheck = access[2 : len(access)-1]
			}
			rawAccessStr := rawAccess(access)
			g.emit("%sif %s == nil && %s != nil {", indent, nilCheck, rawAccessStr)
			g.emit("%sif err := %s.EncodeOctetString(%s, 0, -1); err != nil {", indent, bufVar, rawAccessStr)
			g.emit("%s    return err", indent)
			g.emit("%s}", indent)
			g.emit("%s} else if %s != nil {", indent, nilCheck)
			if bufVar == "_payload" || bufVar == "payload" {
				g.emit("%sif err := %s.Encode(%s); err != nil {", indent, access, bufVar)
				g.emit("%s    return err", indent)
				g.emit("%s}", indent)
			} else {
				g.emit("%s_payload := runtime.NewBitBuffer(%s.Codec())", indent, bufVar)
				g.emit("%sif err := %s.Encode(_payload); err != nil {", indent, access)
				g.emit("%s    return err", indent)
				g.emit("%s}", indent)
				g.emit("%sif err := _payload.Err(); err != nil {", indent)
				g.emit("%s    return err", indent)
				g.emit("%s}", indent)
				g.emit("%sif err := %s.EncodeOctetString(_payload.Bytes(), 0, -1); err != nil {", indent, bufVar)
				g.emit("%s    return err", indent)
				g.emit("%s}", indent)
			}
			g.emit("%s} else {", indent)
			g.emit("%s    return runtime.ErrConstraintViolation", indent)
			g.emit("%s}", indent)
			break
		}
		minS, maxS, minRef, maxRef := g.sem.SizeRange(t.Constraints)
		if t.Constraints != nil && t.Constraints.SizeExtensible {
			g.emit("%sif err := %s.EncodeExtensibleOctetString([]byte(%s), %s, %s); err != nil { return err }", indent, bufVar, access, semantic.ConstValueOrName(minS, minRef), semantic.ConstValueOrName(maxS, maxRef))
			return
		}
		g.emit("%sruntime.Log.Debugf(\"  encode %s len=%%d\", len(%s))", indent, access, access)
		g.emit("%sif err := %s.EncodeOctetString([]byte(%s), %s, %s); err != nil {", indent, bufVar, access, semantic.ConstValueOrName(minS, minRef), semantic.ConstValueOrName(maxS, maxRef))
		g.emit("%s    return err", indent)
		g.emit("%s}", indent)
	case ast.KindBitString:
		minB, maxB, minRef, maxRef := g.sem.SizeRange(t.Constraints)
		if t.Constraints != nil && t.Constraints.SizeExtensible {
			g.emit("%sif err := %s.EncodeExtensibleBitString(%s.Data, %s.BitLen, %s, %s); err != nil { return err }", indent, bufVar, access, access, semantic.ConstValueOrName(minB, minRef), semantic.ConstValueOrName(maxB, maxRef))
			return
		}
		g.emit("%sruntime.Log.Debugf(\"  encode %s bits=%%d\", %s.BitLen)", indent, access, access)
		if minB == 0 && maxB == -1 {
			g.emit("%sif err := %s.EncodeBitString(%s.Data, %s.BitLen, 0, -1); err != nil {", indent, bufVar, access, access)
			g.emit("%s    return err", indent)
			g.emit("%s}", indent)
		} else {
			g.emit("%sif err := %s.EncodeBitString(%s.Data, %s.BitLen, %s, %s); err != nil {", indent, bufVar, access, access, semantic.ConstValueOrName(minB, minRef), semantic.ConstValueOrName(maxB, maxRef))
			g.emit("%s    return err", indent)
			g.emit("%s}", indent)
		}
	case ast.KindEnumerated:
		if t.Extensible && t.RootFieldCount > 0 {
			rc := t.RootFieldCount
			g.emit("%sif %s < %d {", indent, access, rc)
			g.emit("%s    if err := %s.EncodeBoolean(false); err != nil {", indent, bufVar)
			g.emit("%s    return err", indent)
			g.emit("%s}", indent)
			g.emit("%sruntime.Log.Debugf(\"  encode %s val=%%d\", int64(%s))", indent, access, access)
			g.emit("%s    if err := %s.EncodeConstrainedInt(int64(%s), 0, %d); err != nil {", indent, bufVar, access, rc-1)
			g.emit("%s    return err", indent)
			g.emit("%s}", indent)
			g.emit("%s} else {", indent)
			g.emit("%s    if err := %s.EncodeBoolean(true); err != nil {", indent, bufVar)
			g.emit("%s    return err", indent)
			g.emit("%s}", indent)
			g.emit("%sruntime.Log.Debugf(\"  encode %s val=%%d\", int64(%s))", indent, access, access)
			g.emit("%s    if err := %s.EncodeNormallySmallLength(int64(%s) - %d); err != nil {", indent, bufVar, access, rc)
			g.emit("%s    return err", indent)
			g.emit("%s}", indent)
			g.emit("%s}", indent)
		} else {
			n := len(t.EnumValues)
			if n == 0 {
				n = 1
			}
			g.emit("%sruntime.Log.Debugf(\"  encode %s val=%%d\", int64(%s))", indent, access, access)
			g.emit("%sif err := %s.EncodeEnumerated(int64(%s), %d); err != nil {", indent, bufVar, access, n)
			g.emit("%s    return err", indent)
			g.emit("%s}", indent)
		}
	case ast.KindRef:
		if semantic.BuiltinGoType(t.Name) != "" {
			minS, maxS, minRef, maxRef := g.sem.SizeRange(t.Constraints)
			if t.Constraints != nil && t.Constraints.SizeExtensible {
				g.emit("%sif err := %s.EncodeExtensibleOctetString([]byte(%s), %s, %s); err != nil { return err }", indent, bufVar, access, semantic.ConstValueOrName(minS, minRef), semantic.ConstValueOrName(maxS, maxRef))
				return
			}
			g.emit("%sif err := %s.EncodeOctetString([]byte(%s), %s, %s); err != nil {", indent, bufVar, access, semantic.ConstValueOrName(minS, minRef), semantic.ConstValueOrName(maxS, maxRef))
			g.emit("%s    return err", indent)
			g.emit("%s}", indent)
			return
		}
		g.emit("%sif err := %s.Encode(%s); err != nil {", indent, access, bufVar)
		g.emit("%s    return err", indent)
		g.emit("%s}", indent)
	case ast.KindChoice:
		g.emit("%sif err := %s.Encode(%s); err != nil {", indent, access, bufVar)
		g.emit("%s    return err", indent)
		g.emit("%s}", indent)
	case ast.KindSequence:
		if goType := g.sem.TypeName(t); goType == "struct{}" {
			g.emit("%s// empty SEQUENCE, no bits to encode", indent)
		} else {
			g.emit("%sif err := %s.Encode(%s); err != nil {", indent, access, bufVar)
			g.emit("%s    return err", indent)
			g.emit("%s}", indent)
		}
	case ast.KindSequenceOf:
		g.emitSequenceOfEncodeTo(access, g.sem.TypeName(t), t.ElementType, g.sem.ResolveContainerConstraints(t), bufVar, indent)
	case ast.KindClassRef:
		switch resolvedType := g.sem.ResolveClassRefType(t.Name); resolvedType {
		case "int64":
			g.emit("%sif err := %s.EncodeSemiConstrainedInt(int64(%s), 0); err != nil {", indent, bufVar, access)
			g.emit("%s    return err", indent)
			g.emit("%s}", indent)
		case "":
			g.emit("%s// encode %s: ClassRef %s not resolved", indent, access, t.Name)
			g.emit("%sif err := runtime.Unsupported(); err != nil { return err }", indent)
		default:
			g.emit("%sif err := %s.Encode(%s); err != nil {", indent, access, bufVar)
			g.emit("%s    return err", indent)
			g.emit("%s}", indent)
		}
	default:
		g.emit("%s// encode %s: kind=%s not implemented", indent, access, t.Kind)
		g.emit("%sif err := runtime.Unsupported(); err != nil { return err }", indent)
	}
}

// ── Decode field value ──

func (g *goGen) emitDecodeFieldValue(access string, t ast.Type) {
	g.emitDecodeFieldValueFrom(access, t, "b", "    ")
}

func (g *goGen) emitDecodeFieldValueFrom(access string, t ast.Type, bufVar, indent string) {
	if g.sem.ParamNames[semantic.SanitizeGoIdent(t.Name)] {
		g.emit("%s// decode %s: parameterized type not implemented", indent, access)
		g.emit("%sif err := runtime.Unsupported(); err != nil { return err }", indent)
		return
	}
	goType := g.sem.TypeName(t)
	switch t.Kind {
	case ast.KindInteger:
		kind, min, max, minRef, maxRef := g.sem.IntegerEncoding(t.Constraints)
		if t.Constraints != nil && t.Constraints.RangeExtensible && kind == semantic.IntEncodingConstrained {
			g.emit("%s_tmp, _err := %s.DecodeExtensibleInt(%s, %s)", indent, bufVar, semantic.ConstValueOrName(min, minRef), semantic.ConstValueOrName(max, maxRef))
			g.emit("%sif _err != nil { return _err }; %s = %s(_tmp)", indent, access, goType)
			return
		}
		switch kind {
		case semantic.IntEncodingFixed:
			g.emit("%s%s = %s(%s)", indent, access, goType, semantic.ConstValueOrName(min, minRef))
			g.emit("%sruntime.Log.Debugf(\"  decode %s done val=%%d\", int64(%s))", indent, access, access)
		case semantic.IntEncodingConstrained:
			g.emit("%s_tmp, _err := %s.DecodeConstrainedInt(%s, %s)", indent, bufVar, semantic.ConstValueOrName(min, minRef), semantic.ConstValueOrName(max, maxRef))
			g.emit("%sif _err != nil { return _err }", indent)
			g.emit("%s%s = %s(_tmp)", indent, access, goType)
			g.emit("%sruntime.Log.Debugf(\"  decode %s done val=%%d\", int64(%s))", indent, access, access)
		case semantic.IntEncodingSemiConstrained:
			g.emit("%s_tmp, _err := %s.DecodeSemiConstrainedInt(%s)", indent, bufVar, semantic.ConstValueOrName(min, minRef))
			g.emit("%sif _err != nil { return _err }", indent)
			g.emit("%s%s = %s(_tmp)", indent, access, goType)
			g.emit("%sruntime.Log.Debugf(\"  decode %s done val=%%d\", int64(%s))", indent, access, access)
		default:
			g.emit("%s_tmp, _err := %s.DecodeUnconstrainedInt()", indent, bufVar)
			g.emit("%sif _err != nil { return _err }", indent)
			g.emit("%s%s = %s(_tmp)", indent, access, goType)
			g.emit("%sruntime.Log.Debugf(\"  decode %s done val=%%d\", int64(%s))", indent, access, access)
		}
	case ast.KindBoolean:
		g.emit("%s_tmp, _err := %s.DecodeBoolean()", indent, bufVar)
		g.emit("%sif _err != nil { return _err }", indent)
		g.emit("%s%s = %s(_tmp)", indent, access, goType)
		g.emit("%sruntime.Log.Debugf(\"  decode %s done val=%%t\", bool(%s))", indent, access, access)
	case ast.KindNull:
		g.emit("%s// NULL field, nothing to decode", indent)
	case ast.KindOctetString:
		if t.ContainingType != "" {
			containedType := semantic.SanitizeGoIdent(t.ContainingType)
			pointerAccess := access
			if strings.HasPrefix(access, "(*") && strings.HasSuffix(access, ")") {
				pointerAccess = access[2 : len(access)-1]
			}
			if bufVar == "_payload" || bufVar == "payload" {
				if !(strings.HasPrefix(access, "(*") && strings.HasSuffix(access, ")")) {
					g.emit("%s%s = new(%s)", indent, access, containedType)
				}
				g.emit("%sif err := %s.Decode(%s); err != nil { return err }", indent, access, bufVar)
				g.emit("%sif err := %s.Err(); err != nil { return err }", indent, bufVar)
				g.emit("%sruntime.Log.Debugf(\"  decode %s done as %s\")", indent, access, containedType)
			} else {
				g.emit("%s_data, _err := %s.DecodeOctetString(0, -1)", indent, bufVar)
				g.emit("%sif _err != nil { return _err }", indent)
				g.emit("%s%s = _data", indent, rawAccess(access))
				g.emit("%s%s_DecodeError = nil", indent, rawAccess(access))
				g.emit("%s_payload := runtime.NewBitBufferFromBytes(_data, %s.Codec())", indent, bufVar)
				if strings.HasPrefix(access, "(*") && strings.HasSuffix(access, ")") {
				} else {
					g.emit("%s%s = new(%s)", indent, access, containedType)
				}
				g.emit("%sif err := %s.Decode(_payload); err != nil {", indent, access)
				g.emit("%s    runtime.Log.Debugf(\"  decode %s failed: %%v (keeping raw)\", err)", indent, containedType)
				g.emit("%s    %s = nil", indent, pointerAccess)
				g.emit("%s    %s_DecodeError = err", indent, rawAccess(access))
				g.emit("%s} else if err := _payload.Err(); err != nil {", indent)
				g.emit("%s    runtime.Log.Debugf(\"  decode %s payload error: %%v (keeping raw)\", err)", indent, containedType)
				g.emit("%s    %s = nil", indent, pointerAccess)
				g.emit("%s    %s_DecodeError = err", indent, rawAccess(access))
				g.emit("%s}", indent)
				g.emit("%sruntime.Log.Debugf(\"  decode %s done as %s\")", indent, access, containedType)
			}
			break
		}
		minS, maxS, minRef, maxRef := g.sem.SizeRange(t.Constraints)
		if t.Constraints != nil && t.Constraints.SizeExtensible {
			g.emit("%s_tmp, _err := %s.DecodeExtensibleOctetString(%s, %s)", indent, bufVar, semantic.ConstValueOrName(minS, minRef), semantic.ConstValueOrName(maxS, maxRef))
			g.emit("%sif _err != nil { return _err }; %s = %s(_tmp)", indent, access, goType)
			return
		}
		g.emit("%s_tmp, _err := %s.DecodeOctetString(%s, %s)", indent, bufVar, semantic.ConstValueOrName(minS, minRef), semantic.ConstValueOrName(maxS, maxRef))
		g.emit("%sif _err != nil { return _err }", indent)
		g.emit("%s%s = %s(_tmp)", indent, access, goType)
		g.emit("%sruntime.Log.Debugf(\"  decode %s done len=%%d\", len(%s))", indent, access, access)
	case ast.KindBitString:
		minB, maxB, minRef, maxRef := g.sem.SizeRange(t.Constraints)
		if t.Constraints != nil && t.Constraints.SizeExtensible {
			g.emit("%s_data, _bitLen, _err := %s.DecodeExtensibleBitString(%s, %s)", indent, bufVar, semantic.ConstValueOrName(minB, minRef), semantic.ConstValueOrName(maxB, maxRef))
			g.emit("%sif _err != nil { return _err }; %s.Data, %s.BitLen = _data, _bitLen", indent, access, access)
			return
		}
		g.emit("%s_data, _bitLen, _err := %s.DecodeBitString(%s, %s)", indent, bufVar, semantic.ConstValueOrName(minB, minRef), semantic.ConstValueOrName(maxB, maxRef))
		g.emit("%sif _err != nil { return _err }", indent)
		g.emit("%s%s.Data, %s.BitLen = _data, _bitLen", indent, access, access)
		g.emit("%sruntime.Log.Debugf(\"  decode %s done bits=%%d\", %s.BitLen)", indent, access, access)
	case ast.KindEnumerated:
		if t.Extensible && t.RootFieldCount > 0 {
			rc := t.RootFieldCount
			g.emit("%s_ext, _err := %s.DecodeBoolean()", indent, bufVar)
			g.emit("%sif _err != nil { return _err }", indent)
			g.emit("%sif _ext {", indent)
			g.emit("%s    _ns, _err := %s.DecodeNormallySmallLength()", indent, bufVar)
			g.emit("%s    if _err != nil { return _err }", indent)
			g.emit("%s    %s = %s(%d + _ns)", indent, access, goType, rc)
			g.emit("%s    runtime.Log.Debugf(\"  decode %s done val=%%d\", int64(%s))", indent, access, access)
			g.emit("%s} else {", indent)
			g.emit("%s    _ci, _err := %s.DecodeConstrainedInt(0, %d)", indent, bufVar, rc-1)
			g.emit("%s    if _err != nil { return _err }", indent)
			g.emit("%s    %s = %s(_ci)", indent, access, goType)
			g.emit("%s    runtime.Log.Debugf(\"  decode %s done val=%%d\", int64(%s))", indent, access, access)
			g.emit("%s}", indent)
		} else {
			n := len(t.EnumValues)
			if n == 0 {
				n = 1
			}
			g.emit("%s_tmp, _err := %s.DecodeEnumerated(%d)", indent, bufVar, n)
			g.emit("%sif _err != nil { return _err }", indent)
			g.emit("%s%s = %s(_tmp)", indent, access, goType)
			g.emit("%sruntime.Log.Debugf(\"  decode %s done val=%%d\", int64(%s))", indent, access, access)
		}
	case ast.KindRef:
		if semantic.BuiltinGoType(t.Name) != "" {
			minS, maxS, minRef, maxRef := g.sem.SizeRange(t.Constraints)
			if t.Constraints != nil && t.Constraints.SizeExtensible {
				g.emit("%s_tmp, _err := %s.DecodeExtensibleOctetString(%s, %s)", indent, bufVar, semantic.ConstValueOrName(minS, minRef), semantic.ConstValueOrName(maxS, maxRef))
				g.emit("%sif _err != nil { return _err }; %s = _tmp", indent, access)
				return
			}
			g.emit("%s_tmp, _err := %s.DecodeOctetString(%s, %s)", indent, bufVar, semantic.ConstValueOrName(minS, minRef), semantic.ConstValueOrName(maxS, maxRef))
			g.emit("%sif _err != nil { return _err }", indent)
			g.emit("%s%s = _tmp", indent, access)
			return
		}
		g.emit("%sif err := %s.Decode(%s); err != nil { return err }", indent, access, bufVar)
	case ast.KindChoice:
		g.emit("%sif err := %s.Decode(%s); err != nil { return err }", indent, access, bufVar)
	case ast.KindSequence:
		if goType := g.sem.TypeName(t); goType == "struct{}" {
			g.emit("%s// empty SEQUENCE, nothing to decode", indent)
		} else {
			g.emit("%sif err := %s.Decode(%s); err != nil { return err }", indent, access, bufVar)
		}
	case ast.KindSequenceOf:
		g.emitSequenceOfDecodeFrom(access, goType, t.ElementType, g.sem.ResolveContainerConstraints(t), bufVar, indent)
	case ast.KindClassRef:
		switch resolvedType := g.sem.ResolveClassRefType(t.Name); resolvedType {
		case "int64":
			g.emit("%s_tmp, _err := %s.DecodeSemiConstrainedInt(0)", indent, bufVar)
			g.emit("%sif _err != nil { return _err }", indent)
			g.emit("%s%s = %s(_tmp)", indent, access, goType)
		case "":
			g.emit("%s// decode %s: ClassRef %s not resolved", indent, access, t.Name)
			g.emit("%sif err := runtime.Unsupported(); err != nil { return err }", indent)
		default:
			g.emit("%sif err := %s.Decode(%s); err != nil { return err }", indent, access, bufVar)
		}
	default:
		g.emit("%s// decode %s: kind=%s not implemented", indent, access, t.Kind)
		g.emit("%sif err := runtime.Unsupported(); err != nil { return err }", indent)
	}
}

// ── Choice field value encode/decode ──

func (g *goGen) emitChoiceFieldValue(access string, t ast.Type) {
	g.emitEncodeFieldValueTo(access, t, "b", "        ")
}

func (g *goGen) emitChoiceDecodeFieldValue(access string, t ast.Type) {
	g.emitDecodeFieldValueFrom(access, t, "b", "        ")
}
