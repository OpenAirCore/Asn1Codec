package ziggen

import (
	"fmt"
	"strings"

	"github.com/OpenAirCore/Asn1Codec/ast"
	"github.com/OpenAirCore/Asn1Codec/generator/semantic"
)

func (z *zigGen) emitUnsupportedStmt(b *zbuf, indent, bvar string) {
	_ = bvar
	b.add("%stry runtime.unsupported();", indent)
}

func (z *zigGen) zigIntEncodeCall(b *zbuf, t ast.Type, expr, indent, bvar string) {
	kind, min, max, minRef, maxRef := z.sem.IntegerEncoding(t.Constraints)
	minS := z.zigIntBound(min, minRef)
	maxS := z.zigIntBound(max, maxRef)
	switch {
	case t.Constraints != nil && t.Constraints.RangeExtensible && kind == semantic.IntEncodingConstrained:
		b.add("%stry %s.encodeExtensibleInt(%s, %s, %s);", indent, bvar, expr, minS, maxS)
	case kind == semantic.IntEncodingFixed:
		// fixed INTEGER encodes no bits

	case kind == semantic.IntEncodingConstrained:
		b.add("%stry %s.encodeConstrainedInt(%s, %s, %s);", indent, bvar, expr, minS, maxS)
	case kind == semantic.IntEncodingSemiConstrained:
		b.add("%stry %s.encodeSemiConstrainedInt(%s, %s);", indent, bvar, expr, minS)
	default:
		b.add("%stry %s.encodeUnconstrainedInt(%s);", indent, bvar, expr)
	}
}

func (z *zigGen) emitEncodeValueStmts(b *zbuf, t ast.Type, expr, indent, ownerName, synthName string) {
	z.emitEncodeValueWithBuf(b, t, expr, indent, ownerName, synthName, "b")
}

func (z *zigGen) emitEncodeValueWithBuf(b *zbuf, t ast.Type, expr, indent, ownerName, synthName, bvar string) {
	if synthName != "" {
		b.add("%stry internal.encode_%s(%s, &%s);", indent, synthName, bvar, expr)
		return
	}
	switch t.Kind {
	case ast.KindInteger:
		z.zigIntEncodeCall(b, t, expr, indent, bvar)
	case ast.KindBoolean:
		b.add("%stry %s.encodeBoolean(%s);", indent, bvar, expr)
	case ast.KindNull:
		b.add("%stry %s.encodeNull();", indent, bvar)
	case ast.KindOctetString:
		minS, maxS, minRef, maxRef := z.sem.SizeRange(t.Constraints)
		minA := z.zigIntBound(minS, minRef)
		maxA := z.zigIntBound(maxS, maxRef)
		if t.Constraints != nil && t.Constraints.SizeExtensible {
			b.add("%stry %s.encodeExtensibleOctetString(%s, %s, %s);", indent, bvar, expr, minA, maxA)
		} else {
			b.add("%stry %s.encodeOctetString(%s, %s, %s);", indent, bvar, expr, minA, maxA)
		}
	case ast.KindPrintableString, ast.KindVisibleString, ast.KindUTF8String, ast.KindIA5String, ast.KindNumericString:
		minS, maxS, minRef, maxRef := z.sem.SizeRange(t.Constraints)
		minA := z.zigIntBound(minS, minRef)
		maxA := z.zigIntBound(maxS, maxRef)
		if t.Constraints != nil && t.Constraints.SizeExtensible {
			b.add("%stry %s.encodeExtensibleOctetString(%s, %s, %s);", indent, bvar, expr, minA, maxA)
		} else {
			b.add("%stry %s.encodeOctetString(%s, %s, %s);", indent, bvar, expr, minA, maxA)
		}
	case ast.KindBitString:
		minB, maxB, minRef, maxRef := z.sem.SizeRange(t.Constraints)
		minA := z.zigIntBound(minB, minRef)
		maxA := z.zigIntBound(maxB, maxRef)
		if t.Constraints != nil && t.Constraints.SizeExtensible {
			b.add("%stry %s.encodeExtensibleBitString((%s).data, @intCast((%s).bit_len), %s, %s);", indent, bvar, expr, expr, minA, maxA)
		} else if minB == 0 && maxB == -1 {
			b.add("%stry %s.encodeBitString((%s).data, @intCast((%s).bit_len), 0, -1);", indent, bvar, expr, expr)
		} else if minB == maxB && minB >= 0 {
			b.add("%stry %s.encodeBitString((%s).data, %s, %s, %s);", indent, bvar, expr, minA, minA, minA)
		} else {
			b.add("%stry %s.encodeBitString((%s).data, @intCast((%s).bit_len), %s, %s);", indent, bvar, expr, expr, minA, maxA)
		}
	case ast.KindEnumerated:
		intName := z.nextTmp("_enum_int")
		b.add("%sconst %s: i64 = @intFromEnum(%s);", indent, intName, expr)
		if t.Extensible && t.RootFieldCount > 0 {
			rc := t.RootFieldCount
			b.add("%sif (%s < %d) {", indent, intName, rc)
			b.add("%s    try %s.encodeBoolean(false);", indent, bvar)
			b.add("%s    try %s.encodeConstrainedInt(%s, 0, %d);", indent, bvar, intName, rc-1)
			b.add("%s} else {", indent)
			b.add("%s    try %s.encodeBoolean(true);", indent, bvar)
			b.add("%s    try %s.encodeNormallySmallLength(%s - %d);", indent, bvar, intName, rc)
			b.add("%s}", indent)
		} else {
			n := len(t.EnumValues)
			if n == 0 {
				n = 1
			}
			b.add("%stry %s.encodeEnumerated(%s, %d);", indent, bvar, intName, n)
		}
	case ast.KindRef:
		if semantic.BuiltinGoType(t.Name) != "" {
			minS, maxS, minRef, maxRef := z.sem.SizeRange(t.Constraints)
			minA := z.zigIntBound(minS, minRef)
			maxA := z.zigIntBound(maxS, maxRef)
			if t.Constraints != nil && t.Constraints.SizeExtensible {
				b.add("%stry %s.encodeExtensibleOctetString(%s, %s, %s);", indent, bvar, expr, minA, maxA)
			} else {
				b.add("%stry %s.encodeOctetString(%s, %s, %s);", indent, bvar, expr, minA, maxA)
			}
			return
		}
		safe := semantic.SanitizeGoIdent(t.Name)
		if z.sem.ParamNames[safe] {
			z.addUnsupported(ownerName, fmt.Sprintf("parameterized type %s not implemented", safe))
			b.add("%s_ = %s;", indent, expr)
			z.emitUnsupportedStmt(b, indent, bvar)
			return
		}
		if expr == "item_val.*" {
			b.add("%stry internal.encode_%s(%s, item_val);", indent, safe, bvar)
		} else {
			b.add("%stry internal.encode_%s(%s, &%s);", indent, safe, bvar, expr)
		}
	case ast.KindClassRef:
		rt := z.sem.ResolveClassRefType(t.Name)
		switch rt {
		case "":
			z.addUnsupported(ownerName, fmt.Sprintf("ClassRef %s not resolved", t.Name))
			b.add("%s_ = %s;", indent, expr)
			z.emitUnsupportedStmt(b, indent, bvar)
		case "int64":
			b.add("%stry %s.encodeSemiConstrainedInt(%s, 0);", indent, bvar, expr)
		default:
			safe := semantic.SanitizeGoIdent(rt)
			if bvar == "_payload" {
				// handled by caller; still delegate to named type
			}
			b.add("%stry internal.encode_%s(%s, &%s);", indent, safe, bvar, expr)
		}
	case ast.KindChoice, ast.KindSequence:
		// This can only happen when an inline synthetic type name was not
		// supplied by the caller.
		if t.Kind == ast.KindSequence && len(t.Fields) == 0 {
			b.add("%s_ = %s;", indent, expr)
		} else {
			z.addUnsupported(ownerName, fmt.Sprintf("inline %s type not resolved", t.Kind))
			b.add("%s_ = %s;", indent, expr)
			z.emitUnsupportedStmt(b, indent, bvar)
		}
	case ast.KindSequenceOf:
		z.emitEncodeSequenceOfValue(b, t, expr, indent, ownerName, bvar)
	case ast.KindObjectIdentifier:
		z.addUnsupported(ownerName, "OBJECT IDENTIFIER not implemented")
		b.add("%s_ = %s;", indent, expr)
		z.emitUnsupportedStmt(b, indent, bvar)
	default:
		z.addUnsupported(ownerName, fmt.Sprintf("kind=%s not implemented", t.Kind))
		b.add("%s_ = %s;", indent, expr)
		z.emitUnsupportedStmt(b, indent, bvar)
	}
}

func (z *zigGen) listElemInfo(t ast.Type, ownerName, synthName string) (elemZig string, elemAST ast.Type, elemSynth string) {
	if synthName != "" {
		return zigTypeRefQ(synthName), t, synthName
	}
	elemZig = z.zigTypeOfAst(t, ownerName, "Item")
	return elemZig, t, ""
}

func (z *zigGen) emitEncodeSequenceOfValue(b *zbuf, t ast.Type, expr, indent, ownerName, bvar string) {
	if t.ElementType == nil {
		z.addUnsupported(ownerName, "SEQUENCE OF without element type")
		b.add("%s_ = %s;", indent, expr)
		z.emitUnsupportedStmt(b, indent, bvar)
		return
	}
	elem := *t.ElementType
	elemSynth := ""
	var elemZig string
	if elem.Kind == ast.KindChoice || z.sem.NeedsInlineSequenceType(elem) {
		elemSynth = ownerName + "_" + "Item"
		elemZig = zigTypeRefQ(elemSynth)
	} else {
		elemZig = z.zigTypeOfAst(elem, ownerName, "Item")
	}
	c := z.sem.ResolveContainerConstraints(t)
	minS, maxS, minRef, maxRef := z.sem.SizeRange(c)
	minA := z.zigIntBound(minS, minRef)
	maxA := z.zigIntBound(maxS, maxRef)
	ext := c != nil && c.SizeExtensible
	b.add("%stry runtime.encodeList(%s, %s, %s, %s, %s, %t, struct {", indent, bvar, elemZig, expr, minA, maxA, ext)
	b.add("%s    fn item(enc: *runtime.Encoder, item_val: *const %s) runtime.Error!void {", indent, elemZig)
	cbSynth := ""
	if elemSynth != "" {
		cbSynth = elemSynth
	}
	if cbSynth != "" {
		b.add("%s    try internal.encode_%s(enc, item_val);", indent, cbSynth)
	} else {
		z.emitEncodeValueWithBuf(b, elem, "item_val.*", indent+"        ", ownerName, "", "enc")
	}
	b.add("%s    }", indent)
	b.add("%s}.item);", indent)
}

func (z *zigGen) emitDecodeValueReturn(b *zbuf, t ast.Type, indent, ownerName, synthName string) {
	z.emitDecodeValueTo(b, t, "", true, indent, ownerName, synthName, "b")
}

func (z *zigGen) emitDecodeValueAssign(b *zbuf, t ast.Type, target, indent, ownerName, synthName string) {
	z.emitDecodeValueTo(b, t, target, false, indent, ownerName, synthName, "b")
}

func (z *zigGen) emitDecodeValueTo(b *zbuf, t ast.Type, target string, returnMode bool, indent, ownerName, synthName, bvar string) {
	emitAssign := func(expr string) {
		if returnMode {
			b.add("%sreturn %s;", indent, strings.TrimPrefix(expr, "try "))
		} else {
			b.add("%s%s = %s;", indent, target, expr)
		}
	}
	if synthName != "" {
		emitAssign(fmt.Sprintf("try internal.decode_%s(%s)", synthName, bvar))
		return
	}
	switch t.Kind {
	case ast.KindInteger:
		kind, min, max, minRef, maxRef := z.sem.IntegerEncoding(t.Constraints)
		minS := z.zigIntBound(min, minRef)
		maxS := z.zigIntBound(max, maxRef)
		switch {
		case t.Constraints != nil && t.Constraints.RangeExtensible && kind == semantic.IntEncodingConstrained:
			emitAssign(fmt.Sprintf("try %s.decodeExtensibleInt(%s, %s)", bvar, minS, maxS))
		case kind == semantic.IntEncodingFixed:
			emitAssign(minS)
		case kind == semantic.IntEncodingConstrained:
			emitAssign(fmt.Sprintf("try %s.decodeConstrainedInt(%s, %s)", bvar, minS, maxS))
		case kind == semantic.IntEncodingSemiConstrained:
			emitAssign(fmt.Sprintf("try %s.decodeSemiConstrainedInt(%s)", bvar, minS))
		default:
			emitAssign(fmt.Sprintf("try %s.decodeUnconstrainedInt()", bvar))
		}
	case ast.KindBoolean:
		emitAssign(fmt.Sprintf("try %s.decodeBoolean()", bvar))
	case ast.KindNull:
		b.add("%stry %s.decodeNull();", indent, bvar)
		if returnMode {
			b.add("%sreturn {};", indent)
		} else {
			b.add("%s%s = {};", indent, target)
		}
	case ast.KindOctetString:
		minS, maxS, minRef, maxRef := z.sem.SizeRange(t.Constraints)
		minA := z.zigIntBound(minS, minRef)
		maxA := z.zigIntBound(maxS, maxRef)
		if t.Constraints != nil && t.Constraints.SizeExtensible {
			emitAssign(fmt.Sprintf("try %s.decodeExtensibleOctetString(%s, %s)", bvar, minA, maxA))
		} else {
			emitAssign(fmt.Sprintf("try %s.decodeOctetString(%s, %s)", bvar, minA, maxA))
		}
	case ast.KindPrintableString, ast.KindVisibleString, ast.KindUTF8String, ast.KindIA5String, ast.KindNumericString:
		minS, maxS, minRef, maxRef := z.sem.SizeRange(t.Constraints)
		minA := z.zigIntBound(minS, minRef)
		maxA := z.zigIntBound(maxS, maxRef)
		if t.Constraints != nil && t.Constraints.SizeExtensible {
			emitAssign(fmt.Sprintf("try %s.decodeExtensibleOctetString(%s, %s)", bvar, minA, maxA))
		} else {
			emitAssign(fmt.Sprintf("try %s.decodeOctetString(%s, %s)", bvar, minA, maxA))
		}
	case ast.KindBitString:
		minB, maxB, minRef, maxRef := z.sem.SizeRange(t.Constraints)
		minA := z.zigIntBound(minB, minRef)
		maxA := z.zigIntBound(maxB, maxRef)
		if t.Constraints != nil && t.Constraints.SizeExtensible {
			emitAssign(fmt.Sprintf("try %s.decodeExtensibleBitString(%s, %s)", bvar, minA, maxA))
		} else if minB == 0 && maxB == -1 {
			emitAssign(fmt.Sprintf("try %s.decodeBitString(0, -1)", bvar))
		} else {
			emitAssign(fmt.Sprintf("try %s.decodeBitString(%s, %s)", bvar, minA, maxA))
		}
	case ast.KindEnumerated:
		if t.Extensible && t.RootFieldCount > 0 {
			rc := t.RootFieldCount
			extName := z.nextTmp("_ext_val")
			nsName := z.nextTmp("_ns_val")
			rawName := z.nextTmp("_enum_raw")
			b.add("%sconst %s = try %s.decodeBoolean();", indent, extName, bvar)
			b.add("%sif (%s) {", indent, extName)
			b.add("%s    const %s = try %s.decodeNormallySmallLength();", indent, nsName, bvar)
			b.add("%s    const %s = std.math.add(i64, %d, %s) catch return %s.fail(error.ConstraintViolation);", indent, rawName, rc, nsName, bvar)
			if returnMode {
				b.add("%s    return @enumFromInt(%s);", indent, rawName)
			} else {
				b.add("%s    %s = @enumFromInt(%s);", indent, target, rawName)
			}
			b.add("%s} else {", indent)
			if returnMode {
				b.add("%s    return @enumFromInt(try %s.decodeConstrainedInt(0, %d));", indent, bvar, rc-1)
			} else {
				b.add("%s    %s = @enumFromInt(try %s.decodeConstrainedInt(0, %d));", indent, target, bvar, rc-1)
			}
			b.add("%s}", indent)
		} else {
			n := len(t.EnumValues)
			if n == 0 {
				n = 1
			}
			emitAssign(fmt.Sprintf("@enumFromInt(try %s.decodeEnumerated(%d))", bvar, n))
		}
	case ast.KindRef:
		if semantic.BuiltinGoType(t.Name) != "" {
			minS, maxS, minRef, maxRef := z.sem.SizeRange(t.Constraints)
			minA := z.zigIntBound(minS, minRef)
			maxA := z.zigIntBound(maxS, maxRef)
			if t.Constraints != nil && t.Constraints.SizeExtensible {
				emitAssign(fmt.Sprintf("try %s.decodeExtensibleOctetString(%s, %s)", bvar, minA, maxA))
			} else {
				emitAssign(fmt.Sprintf("try %s.decodeOctetString(%s, %s)", bvar, minA, maxA))
			}
			return
		}
		safe := semantic.SanitizeGoIdent(t.Name)
		if z.sem.ParamNames[safe] {
			z.addUnsupported(ownerName, fmt.Sprintf("parameterized type %s not implemented", safe))
			b.add("%stry runtime.unsupported();", indent)
			if returnMode {
				b.add("%sreturn undefined;", indent)
			}
			return
		}
		emitAssign(fmt.Sprintf("try internal.decode_%s(%s)", safe, bvar))
	case ast.KindClassRef:
		rt := z.sem.ResolveClassRefType(t.Name)
		switch rt {
		case "":
			z.addUnsupported(ownerName, fmt.Sprintf("ClassRef %s not resolved", t.Name))
			b.add("%stry runtime.unsupported();", indent)
			if returnMode {
				b.add("%sreturn undefined;", indent)
			}
		case "int64":
			emitAssign(fmt.Sprintf("try %s.decodeSemiConstrainedInt(0)", bvar))
		default:
			emitAssign(fmt.Sprintf("try internal.decode_%s(%s)", semantic.SanitizeGoIdent(rt), bvar))
		}
	case ast.KindChoice, ast.KindSequence:
		if t.Kind == ast.KindSequence && len(t.Fields) == 0 {
			if returnMode {
				b.add("%sreturn {};", indent)
			} else {
				b.add("%s%s = {};", indent, target)
			}
		} else {
			z.addUnsupported(ownerName, fmt.Sprintf("inline %s type not resolved", t.Kind))
			b.add("%stry runtime.unsupported();", indent)
			if returnMode {
				b.add("%sreturn undefined;", indent)
			}
		}
	case ast.KindSequenceOf:
		z.emitDecodeSequenceOfTo(b, t, target, returnMode, indent, ownerName, bvar)
	case ast.KindObjectIdentifier:
		z.addUnsupported(ownerName, "OBJECT IDENTIFIER not implemented")
		b.add("%stry runtime.unsupported();", indent)
		if returnMode {
			b.add("%sreturn undefined;", indent)
		}
	default:
		z.addUnsupported(ownerName, fmt.Sprintf("kind=%s not implemented", t.Kind))
		b.add("%stry runtime.unsupported();", indent)
		if returnMode {
			b.add("%sreturn undefined;", indent)
		}
	}
}

// decodeValueExpr returns a single Zig expression for decoding simple values.
// Complex constructs that require multiple statements return ok=false.
func (z *zigGen) decodeValueExpr(t ast.Type, ownerName, synthName, bvar string) (string, bool) {
	if synthName != "" {
		return fmt.Sprintf("try internal.decode_%s(%s)", synthName, bvar), true
	}
	switch t.Kind {
	case ast.KindInteger:
		kind, min, max, minRef, maxRef := z.sem.IntegerEncoding(t.Constraints)
		minS := z.zigIntBound(min, minRef)
		maxS := z.zigIntBound(max, maxRef)
		switch {
		case t.Constraints != nil && t.Constraints.RangeExtensible && kind == semantic.IntEncodingConstrained:
			return fmt.Sprintf("try %s.decodeExtensibleInt(%s, %s)", bvar, minS, maxS), true
		case kind == semantic.IntEncodingFixed:
			return minS, true
		case kind == semantic.IntEncodingConstrained:
			return fmt.Sprintf("try %s.decodeConstrainedInt(%s, %s)", bvar, minS, maxS), true
		case kind == semantic.IntEncodingSemiConstrained:
			return fmt.Sprintf("try %s.decodeSemiConstrainedInt(%s)", bvar, minS), true
		default:
			return fmt.Sprintf("try %s.decodeUnconstrainedInt()", bvar), true
		}
	case ast.KindBoolean:
		return fmt.Sprintf("try %s.decodeBoolean()", bvar), true
	case ast.KindOctetString:
		minS, maxS, minRef, maxRef := z.sem.SizeRange(t.Constraints)
		minA := z.zigIntBound(minS, minRef)
		maxA := z.zigIntBound(maxS, maxRef)
		if t.Constraints != nil && t.Constraints.SizeExtensible {
			return fmt.Sprintf("try %s.decodeExtensibleOctetString(%s, %s)", bvar, minA, maxA), true
		}
		return fmt.Sprintf("try %s.decodeOctetString(%s, %s)", bvar, minA, maxA), true
	case ast.KindPrintableString, ast.KindVisibleString, ast.KindUTF8String, ast.KindIA5String, ast.KindNumericString:
		minS, maxS, minRef, maxRef := z.sem.SizeRange(t.Constraints)
		minA := z.zigIntBound(minS, minRef)
		maxA := z.zigIntBound(maxS, maxRef)
		if t.Constraints != nil && t.Constraints.SizeExtensible {
			return fmt.Sprintf("try %s.decodeExtensibleOctetString(%s, %s)", bvar, minA, maxA), true
		}
		return fmt.Sprintf("try %s.decodeOctetString(%s, %s)", bvar, minA, maxA), true
	case ast.KindBitString:
		minB, maxB, minRef, maxRef := z.sem.SizeRange(t.Constraints)
		minA := z.zigIntBound(minB, minRef)
		maxA := z.zigIntBound(maxB, maxRef)
		if t.Constraints != nil && t.Constraints.SizeExtensible {
			return fmt.Sprintf("try %s.decodeExtensibleBitString(%s, %s)", bvar, minA, maxA), true
		}
		if minB == 0 && maxB == -1 {
			return fmt.Sprintf("try %s.decodeBitString(0, -1)", bvar), true
		}
		return fmt.Sprintf("try %s.decodeBitString(%s, %s)", bvar, minA, maxA), true
	case ast.KindEnumerated:
		if t.Extensible && t.RootFieldCount > 0 {
			return "", false
		}
		n := len(t.EnumValues)
		if n == 0 {
			n = 1
		}
		return fmt.Sprintf("@enumFromInt(try %s.decodeEnumerated(%d))", bvar, n), true
	case ast.KindRef:
		if semantic.BuiltinGoType(t.Name) != "" {
			minS, maxS, minRef, maxRef := z.sem.SizeRange(t.Constraints)
			minA := z.zigIntBound(minS, minRef)
			maxA := z.zigIntBound(maxS, maxRef)
			if t.Constraints != nil && t.Constraints.SizeExtensible {
				return fmt.Sprintf("try %s.decodeExtensibleOctetString(%s, %s)", bvar, minA, maxA), true
			}
			return fmt.Sprintf("try %s.decodeOctetString(%s, %s)", bvar, minA, maxA), true
		}
		safe := semantic.SanitizeGoIdent(t.Name)
		if z.sem.ParamNames[safe] {
			return "", false
		}
		return fmt.Sprintf("try internal.decode_%s(%s)", safe, bvar), true
	case ast.KindClassRef:
		rt := z.sem.ResolveClassRefType(t.Name)
		switch rt {
		case "":
			return "", false
		case "int64":
			return fmt.Sprintf("try %s.decodeSemiConstrainedInt(0)", bvar), true
		default:
			return fmt.Sprintf("try internal.decode_%s(%s)", semantic.SanitizeGoIdent(rt), bvar), true
		}
	case ast.KindChoice, ast.KindSequence:
		if t.Kind == ast.KindSequence && len(t.Fields) == 0 {
			return "{}", true
		}
		return "", false
	}
	return "", false
}

func (z *zigGen) emitDecodeSequenceOfTo(b *zbuf, t ast.Type, target string, returnMode bool, indent, ownerName, bvar string) {
	if t.ElementType == nil {
		z.addUnsupported(ownerName, "SEQUENCE OF without element type")
		b.add("%stry runtime.unsupported();", indent)
		if returnMode {
			b.add("%sreturn undefined;", indent)
		} else {
			b.add("%s%s = undefined;", indent, target)
		}
		return
	}
	elem := *t.ElementType
	elemZig, elemSynth, isIESet := z.seqOfElem(t, ownerName, "Item")
	c := z.sem.ResolveContainerConstraints(t)
	minS, maxS, minRef, maxRef := z.sem.SizeRange(c)
	minA := z.zigIntBound(minS, minRef)
	maxA := z.zigIntBound(maxS, maxRef)
	ext := c != nil && c.SizeExtensible
	if elemSynth != "" || isIESet {
		name := elemSynth
		if isIESet {
			name = strings.TrimPrefix(elemZig, "root.")
		}
		if returnMode {
			b.add("%sreturn runtime.decodeList(%s, %s, %s, %s, %t, internal.decode_%s);", indent, bvar, elemZig, minA, maxA, ext, name)
		} else {
			b.add("%s%s = try runtime.decodeList(%s, %s, %s, %s, %t, internal.decode_%s);", indent, target, bvar, elemZig, minA, maxA, ext, name)
		}
		return
	}
	if returnMode {
		b.add("%sreturn runtime.decodeList(%s, %s, %s, %s, %t, struct {", indent, bvar, elemZig, minA, maxA, ext)
	} else {
		b.add("%s%s = try runtime.decodeList(%s, %s, %s, %s, %t, struct {", indent, target, bvar, elemZig, minA, maxA, ext)
	}
	b.add("%s    fn item(dec: *runtime.Decoder) runtime.Error!%s {", indent, elemZig)
	z.emitDecodeValueTo(b, elem, "", true, indent+"        ", ownerName, elemSynth, "dec")
	b.add("%s    }", indent)
	b.add("%s}.item);", indent)
}
