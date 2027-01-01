package gogen

import (
	"fmt"
	"strings"

	"codeup.aliyun.com/radionxt/Asn1Codec/ast"
	"codeup.aliyun.com/radionxt/Asn1Codec/generator/semantic"
)

func (g *goGen) emitType(a ast.Assignment) {
	a.Name = semantic.SanitizeGoIdent(a.Name)
	if a.Type != nil {
		t := *a.Type
		a.Type = &t
		a.Type.Name = semantic.SanitizeGoIdent(a.Type.Name)
	}
	g.ensureRuntimeImport()

	if className, valueField, ok := g.sem.ProcedureOpenTypeInfo(a); ok {
		g.emitProcedureOpenTypeSequence(a, className, valueField)
		return
	}

	switch a.Type.Kind {
	case ast.KindInteger:
		g.emitInteger(a)
	case ast.KindBoolean:
		g.emitBoolean(a)
	case ast.KindNull:
		g.emitNull(a)
	case ast.KindOctetString:
		g.emitOctetString(a)
	case ast.KindBitString:
		g.emitBitString(a)
	case ast.KindEnumerated:
		g.emitEnumerated(a)
	case ast.KindSequence:
		g.emitSequence(a)
	case ast.KindChoice:
		g.emitChoice(a)
	case ast.KindSequenceOf:
		g.emitSequenceOf(a)
	case ast.KindRef:
		g.emitRef(a)
	case ast.KindClassRef:
		g.emitClassRef(a)
	default:
		g.emit("// type %s (kind=%s not yet implemented)", a.Name, a.Type.Kind)
	}
}

// ── Integer ──

func (g *goGen) emitInteger(a ast.Assignment) {
	kind, min, max, minRef, maxRef := g.sem.IntegerEncoding(a.Type.Constraints)
	isExtensible := a.Type.Constraints != nil && a.Type.Constraints.RangeExtensible
	g.emitTemplate(g.renderInteger(integerData{
		TypeName:          a.Name,
		Min:               min,
		Max:               max,
		MinRef:            minRef,
		MaxRef:            maxRef,
		IsConstrainedExt:  kind == semantic.IntEncodingConstrained && isExtensible,
		IsConstrained:     kind == semantic.IntEncodingConstrained && !isExtensible,
		IsSemiConstrained: kind == semantic.IntEncodingSemiConstrained,
		IsFixed:           kind == semantic.IntEncodingFixed,
	}))
	g.emit("")
}

func (g *goGen) emitBoolean(a ast.Assignment) {
	g.emitTemplate(g.renderBoolean(booleanData{TypeName: a.Name}))
	g.emit("")
}

func (g *goGen) emitNull(a ast.Assignment) {
	g.emitTemplate(g.renderNull(nullData{TypeName: a.Name}))
	g.emit("")
}

// ── OctetString / BitString ──

func (g *goGen) emitOctetString(a ast.Assignment) {
	minS, maxS, minRef, maxRef := g.sem.SizeRange(a.Type.Constraints)
	g.emitTemplate(g.renderOctetString(octetStringData{
		TypeName:   a.Name,
		MinSize:    minS,
		MaxSize:    maxS,
		MinSizeRef: minRef,
		MaxSizeRef: maxRef,
		Extensible: a.Type.Constraints != nil && a.Type.Constraints.SizeExtensible,
	}))
	g.emit("")
}

func (g *goGen) emitBitString(a ast.Assignment) {
	minB, maxB, minRef, maxRef := g.sem.SizeRange(a.Type.Constraints)
	g.emitTemplate(g.renderBitString(bitStringData{
		TypeName:        a.Name,
		MinB:            minB,
		MaxB:            maxB,
		MinBRef:         minRef,
		MaxBRef:         maxRef,
		IsUnconstrained: minB == 0 && maxB == -1,
		IsFixed:         minB == maxB && minB >= 0,
		IsExtensible:    a.Type.Constraints != nil && a.Type.Constraints.SizeExtensible,
	}))
	g.emit("")
}

// ── Enumerated ──

func (g *goGen) emitEnumerated(a ast.Assignment) {
	g.emit("// %s is an ENUMERATED type", a.Name)
	g.emit("type %s int64", a.Name)
	g.emit("")
	if len(a.Type.EnumValues) > 0 {
		g.emit("const (")
		for i, name := range a.Type.EnumValues {
			g.emit("    %s %s = %d", g.enumConstName(a.Name, name), a.Name, i)
		}
		g.emit(")")
		g.emit("")
	}
	n := len(a.Type.EnumValues)
	rootCount := n
	if a.Type.Extensible && a.Type.RootFieldCount > 0 {
		rootCount = a.Type.RootFieldCount
	}
	g.emitTemplate(g.renderEnumEncode(enumEncodeData{
		TypeName:   a.Name,
		Extensible: a.Type.Extensible,
		RootCount:  rootCount,
		RootMax:    rootCount - 1,
	}))
	g.emit("")
	g.emitTemplate(g.renderEnumDecode(enumDecodeData{
		TypeName:   a.Name,
		Extensible: a.Type.Extensible,
		RootCount:  rootCount,
		RootMax:    rootCount - 1,
	}))
}

// ── Sequence ──

func (g *goGen) emitSequence(a ast.Assignment) {
	rootFields := g.sem.SequenceRootFields(a.Type)
	extFields := g.sem.SequenceExtensionFields(a.Type)
	extGroups := a.Type.ExtensionGroups
	useExtGroups := len(extGroups) > 0
	preserveUnknownExtRaw := g.sem.SequencePreservesUnknownExtensionRaw(a)

	// Generate inline types for anonymous CHOICE/SEQUENCE fields.
	for i := range a.Type.Fields {
		prefix := a.Name + "_" + semantic.ToGoExportedName(a.Type.Fields[i].Name)
		switch {
		case a.Type.Fields[i].Type.Kind == ast.KindChoice:
			g.emitInlineChoiceType(prefix, a.Type.Fields[i].Type)
		case g.sem.NeedsInlineSequenceType(a.Type.Fields[i].Type):
			g.emitInlineSequenceType(prefix, a.Type.Fields[i].Type)
		case a.Type.Fields[i].Type.Kind == ast.KindSequenceOf && a.Type.Fields[i].Type.ElementType != nil:
			elem := a.Type.Fields[i].Type.ElementType
			switch {
			case elem.Kind == ast.KindChoice:
				g.emitInlineChoiceType(prefix, *elem)
			case g.sem.NeedsInlineSequenceType(*elem):
				g.emitInlineSequenceType(prefix, *elem)
			}
		}
	}

	g.emit("// %s is a SEQUENCE type", a.Name)
	g.emit("type %s struct {", a.Name)
	for _, f := range a.Type.Fields {
		goName := semantic.ToGoExportedName(f.Name)
		goType, _ := g.sem.ContainerFieldTypeName(f, a.Name)
		isTableConstrained := g.sem.IsTableConstrainedContainer(f.Type)
		if f.Optional && !(isTableConstrained && strings.HasPrefix(goType, "[]*")) {
			g.emit("    %sPresent bool", goName)
		}
		g.emit("    %s %s", goName, goType)
		if f.Type.Kind == ast.KindOctetString && f.Type.ContainingType != "" {
			rawFieldName := strings.ToLower(goName[:1]) + goName[1:] + "_Raw"
			g.emit("    %s []byte", rawFieldName)
			g.emit("    %s_DecodeError error", rawFieldName)
		}
		if g.sem.SequenceHasTrailingRawField(a, f) {
			g.emit("    %s runtime.BitString", g.sequenceTrailingRawFieldName(f))
		}
	}
	if a.Type.Extensible {
		g.emit("    UnknownExtensionPayloads [][]byte")
		g.emit("    UnknownExtensionRaw runtime.BitString")
	}
	g.emit("}")
	g.emit("")

	// Encode (X.691 Section 18.1: ext-bit, root bitmap, root values, ext group)
	{
		rootEncodeFields := make([]encodeFieldData, len(rootFields))
		for i, f := range rootFields {
			body := g.rootFieldEncodeBody(f, a.Name)
			if g.sem.SequenceHasTrailingRawField(a, f) {
				body = g.trailingRawFieldEncodeBody(f)
			}
			rootEncodeFields[i] = encodeFieldData{
				Body:         body,
				HasPresence:  g.sequenceFieldHasPresenceBit(f),
				PresenceCond: g.sequenceFieldPresenceCondition(f),
			}
		}
		extEncBody := ""
		extEncodeFields := make([]encodeFieldData, 0)
		if useExtGroups {
			extEncBody = g.renderExtEncodeGroups(extGroups, a.Type.ExtensionGroupExplicit, a.Type.Fields, a.Name)
			for _, group := range extGroups {
				for _, idx := range group {
					f := a.Type.Fields[idx]
					extEncodeFields = append(extEncodeFields, encodeFieldData{
						Body:         "",
						PresenceCond: g.sequenceFieldPresenceCondition(f),
					})
				}
			}
		} else {
			extEncodeFields = make([]encodeFieldData, len(extFields))
			for i, f := range extFields {
				extEncodeFields[i] = encodeFieldData{
					Body:         g.extFieldEncodeBody(f, a.Name),
					PresenceCond: g.sequenceFieldPresenceCondition(f),
				}
			}
		}
		g.emitTemplate(g.renderSeqEncode(seqEncodeData{
			TypeName:              a.Name,
			Extensible:            a.Type.Extensible,
			HasExt:                len(extFields) > 0 || useExtGroups,
			ExtFieldCount:         len(extFields),
			PreserveUnknownExtRaw: preserveUnknownExtRaw,
			UseExtGroups:          useExtGroups,
			RootFields:            rootEncodeFields,
			ExtFields:             extEncodeFields,
			ExtEncBody:            extEncBody,
		}))
	}
	g.emit("")

	// Decode
	{
		rootDecodeFields := make([]decodeFieldData, len(rootFields))
		for i, f := range rootFields {
			body := g.rootFieldDecodeBody(f, a.Name)
			if g.sem.SequenceHasTrailingRawField(a, f) {
				body = g.trailingRawFieldDecodeBody(f)
			}
			defaultExpr := ""
			if f.Default {
				defaultExpr = g.defaultCaseBody(f)
			}
			rootDecodeFields[i] = decodeFieldData{
				Body:             body,
				Name:             semantic.ToGoExportedName(f.Name),
				HasPresence:      g.sequenceFieldHasPresenceBit(f),
				PresenceVar:      g.sequencePresenceVarName(f),
				Optional:         f.Optional,
				Default:          f.Default,
				DefaultExpr:      defaultExpr,
				UsesPresenceFlag: g.sequenceFieldUsesPresenceFlag(f),
			}
		}
		extDecode := ""
		extDecBody := ""
		if a.Type.Extensible {
			if useExtGroups {
				extDecBody = g.renderExtDecodeGroups(extGroups, a.Type.ExtensionGroupExplicit, a.Type.Fields, a.Name)
			} else {
				extDecode = g.renderExtDecode(extFields, preserveUnknownExtRaw, a.Name)
			}
		}
		g.emitTemplate(g.renderSeqDecode(seqDecodeData{
			TypeName:              a.Name,
			Extensible:            a.Type.Extensible,
			HasExt:                len(extFields) > 0 || useExtGroups,
			PreserveUnknownExtRaw: preserveUnknownExtRaw,
			UseExtGroups:          useExtGroups,
			RootFields:            rootDecodeFields,
			ExtDecode:             extDecode,
			ExtDecBody:            extDecBody,
			ExtReset:              g.resetExtensionFields(extFields),
		}))
	}
	g.emit("")
	g.emitContainingAccessors(a)
	g.emitSequenceValidator(a)
}

// ── Sequence field helpers ──

func (g *goGen) sequenceFieldHasPresenceBit(f ast.Field) bool {
	return f.Optional || f.Default
}

func (g *goGen) sequenceFieldUsesPresenceFlag(f ast.Field) bool {
	goType := g.sem.FieldTypeName(f.Type)
	return f.Optional && !(g.sem.IsTableConstrainedContainer(f.Type) && strings.HasPrefix(goType, "[]"))
}

func (g *goGen) sequencePresenceVarName(f ast.Field) string {
	return "_" + strings.ToLower(semantic.ToGoExportedName(f.Name)) + "Present"
}

func (g *goGen) sequenceFieldPresenceCondition(f ast.Field) string {
	goName := semantic.ToGoExportedName(f.Name)
	if f.Optional {
		if g.sequenceFieldUsesPresenceFlag(f) {
			return "v." + goName + "Present"
		}
		return "v." + goName + " != nil"
	}
	if f.Default {
		if expr, ok := g.defaultValueExpr(f); ok {
			if f.Type.Kind == ast.KindBitString {
				return fmt.Sprintf("!v.%s.Equal(%s)", goName, expr)
			}
			return fmt.Sprintf("v.%s != %s", goName, expr)
		}
	}
	return "true"
}

func (g *goGen) defaultValueExpr(f ast.Field) (string, bool) {
	val := strings.TrimSpace(f.DefaultValue)
	goType := g.sem.FieldTypeName(f.Type)
	switch f.Type.Kind {
	case ast.KindInteger:
		if n, ok := semantic.ParseSignedIntLiteral(val); ok {
			return fmt.Sprintf("%s(%d)", goType, n), true
		}
		if n, ok := g.sem.LookupConst(val); ok {
			return fmt.Sprintf("%s(%d)", goType, n), true
		}
	case ast.KindBoolean:
		switch strings.ToUpper(val) {
		case "TRUE":
			return "true", true
		case "FALSE":
			return "false", true
		}
	case ast.KindEnumerated:
		for i, name := range f.Type.EnumValues {
			if name == val {
				return fmt.Sprintf("%s(%d)", goType, i), true
			}
		}
	case ast.KindBitString:
		if data, bitLen, ok := semantic.ParseBitStringLiteral(val); ok {
			if len(data) == 0 {
				return fmt.Sprintf("runtime.BitString{Data: nil, BitLen: int64(%d)}", bitLen), true
			}
			parts := make([]string, len(data))
			for i, b := range data {
				parts[i] = fmt.Sprintf("0x%02x", b)
			}
			return fmt.Sprintf("runtime.BitString{Data: []byte{%s}, BitLen: int64(%d)}", strings.Join(parts, ", "), bitLen), true
		}
	case ast.KindNull:
		return "struct{}{}", true
	case ast.KindRef:
		ref := g.sem.FindAssignment(f.Type.Name)
		if ref == nil || ref.Type == nil {
			return "", false
		}
		switch ref.Type.Kind {
		case ast.KindEnumerated:
			return g.enumConstName(semantic.SanitizeGoIdent(f.Type.Name), val), true
		case ast.KindInteger:
			if n, ok := semantic.ParseSignedIntLiteral(val); ok {
				return fmt.Sprintf("%s(%d)", goType, n), true
			}
			if n, ok := g.sem.LookupConst(val); ok {
				return fmt.Sprintf("%s(%d)", goType, n), true
			}
		case ast.KindBoolean:
			switch strings.ToUpper(val) {
			case "TRUE":
				return fmt.Sprintf("%s(true)", goType), true
			case "FALSE":
				return fmt.Sprintf("%s(false)", goType), true
			}
		}
	case ast.KindClassRef:
		if resolvedType := g.sem.ResolveClassRefType(f.Type.Name); resolvedType == "int64" {
			if n, ok := semantic.ParseSignedIntLiteral(val); ok {
				return fmt.Sprintf("%s(%d)", goType, n), true
			}
			if n, ok := g.sem.LookupConst(val); ok {
				return fmt.Sprintf("%s(%d)", goType, n), true
			}
		}
	}
	return "", false
}

// ── Choice ──

func (g *goGen) choiceRootEncCase(f ast.Field, typeName string) string {
	return g.captureEmit(func() {
		goName := semantic.ToGoExportedName(f.Name)
		isSlice := g.sem.IsTableConstrainedContainer(f.Type)
		g.emit("    case %sPresent%s:", typeName, goName)
		if isSlice {
			goType := g.sem.InlineFieldTypeName(typeName, f)
			if strings.HasPrefix(goType, "[]") && !strings.HasPrefix(goType, "[]*") {
				goType = "[]*" + strings.TrimPrefix(goType, "[]")
			}
			g.emitSequenceOfEncode("v."+goName, goType, nil, g.sem.ResolveContainerConstraints(f.Type))
		} else {
			g.emit("        if v.%s == nil { return runtime.ErrConstraintViolation }", goName)
			g.emitChoiceFieldValue("(*v."+goName+")", f.Type)
		}
	})
}

func (g *goGen) choiceExtEncCase(f ast.Field, typeName string) string {
	return g.captureEmit(func() {
		goName := semantic.ToGoExportedName(f.Name)
		isSlice := g.sem.IsTableConstrainedContainer(f.Type)
		g.emit("    case %sPresent%s:", typeName, goName)
		if isSlice {
			goType := g.sem.InlineFieldTypeName(typeName, f)
			if strings.HasPrefix(goType, "[]") && !strings.HasPrefix(goType, "[]*") {
				goType = "[]*" + strings.TrimPrefix(goType, "[]")
			}
			g.emitSequenceOfEncodeTo("v."+goName, goType, nil, g.sem.ResolveContainerConstraints(f.Type), "_payload", "            ")
		} else {
			g.emit("        if v.%s == nil { return runtime.ErrConstraintViolation }", goName)
			g.emitEncodeFieldValueTo("(*v."+goName+")", f.Type, "_payload", "            ")
		}
	})
}

func (g *goGen) choiceRootDecCase(f ast.Field, typeName string) string {
	return g.captureEmit(func() {
		goName := semantic.ToGoExportedName(f.Name)
		isSlice := g.sem.IsTableConstrainedContainer(f.Type)
		g.emit("    case %sPresent%s:", typeName, goName)
		if isSlice {
			goType := g.sem.InlineFieldTypeName(typeName, f)
			elemType := strings.TrimPrefix(goType, "[]")
			constraints := g.sem.ResolveContainerConstraints(f.Type)
			if minS, maxS, minRef, maxRef := g.sem.SizeRange(constraints); minS >= 0 && maxS >= 0 {
				g.emit("        n, _err := b.DecodeConstrainedInt(%s, %s)", semantic.ConstValueOrName(minS, minRef), semantic.ConstValueOrName(maxS, maxRef))
				g.emit("        if _err != nil { return _err }")
			} else if constraints != nil && minS >= 0 {
				g.emit("        _tmp, _err := b.DecodeSemiConstrainedInt(0)")
				g.emit("        if _err != nil { return _err }")
				g.emit("        n := _tmp + %s", semantic.ConstValueOrName(minS, minRef))
			} else {
				g.emit("        n, _, _err := b.DecodeLengthDeterminant()")
				g.emit("        if _err != nil { return _err }")
			}
			g.emit("        if err := runtime.CheckSliceAllocation[*%s](b, n); err != nil { return err }", elemType)
			g.emit("        v.%s = make([]*%s, int(n))", goName, elemType)
			g.emit("        for i := 0; i < int(n); i++ {")
			g.emit("            v.%s[i] = new(%s)", goName, elemType)
			g.emit("            if err := v.%s[i].Decode(b); err != nil { return err }", goName)
			g.emit("        }")
		} else {
			goType := g.sem.InlineFieldTypeName(typeName, f)
			g.emit("        v.%s = new(%s)", goName, goType)
			g.emitChoiceDecodeFieldValue("(*v."+goName+")", f.Type)
		}
	})
}

func (g *goGen) choiceExtDecCase(f ast.Field, typeName string, idx int) string {
	return g.captureEmit(func() {
		goName := semantic.ToGoExportedName(f.Name)
		isSlice := g.sem.IsTableConstrainedContainer(f.Type)
		g.emit("    case %d:", idx)
		g.emit("        v.Present = %sPresent%s", typeName, goName)
		if isSlice {
			goType := g.sem.InlineFieldTypeName(typeName, f)
			if strings.HasPrefix(goType, "[]") && !strings.HasPrefix(goType, "[]*") {
				goType = "[]*" + strings.TrimPrefix(goType, "[]")
			}
			g.emitSequenceOfDecodeFrom("v."+goName, goType, nil, g.sem.ResolveContainerConstraints(f.Type), "_payload", "            ")
		} else {
			goType := g.sem.InlineFieldTypeName(typeName, f)
			g.emit("        v.%s = new(%s)", goName, goType)
			g.emitDecodeFieldValueFrom("(*v."+goName+")", f.Type, "_payload", "            ")
		}
	})
}

func (g *goGen) emitChoice(a ast.Assignment) {
	rootCount := len(a.Type.Fields)
	if a.Type.Extensible && a.Type.RootFieldCount > 0 && a.Type.RootFieldCount <= len(a.Type.Fields) {
		rootCount = a.Type.RootFieldCount
	}
	rootFields := a.Type.Fields[:rootCount]
	extFields := a.Type.Fields[rootCount:]
	n := len(rootFields)

	// Generate inline types for anonymous CHOICE/SEQUENCE fields within this CHOICE.
	for i := range a.Type.Fields {
		prefix := a.Name + "_" + semantic.ToGoExportedName(a.Type.Fields[i].Name)
		switch {
		case a.Type.Fields[i].Type.Kind == ast.KindChoice:
			g.emitInlineChoiceType(prefix, a.Type.Fields[i].Type)
		case g.sem.NeedsInlineSequenceType(a.Type.Fields[i].Type):
			g.emitInlineSequenceType(prefix, a.Type.Fields[i].Type)
		case a.Type.Fields[i].Type.Kind == ast.KindSequenceOf && a.Type.Fields[i].Type.ElementType != nil:
			elem := a.Type.Fields[i].Type.ElementType
			switch {
			case elem.Kind == ast.KindChoice:
				g.emitInlineChoiceType(prefix, *elem)
			case g.sem.NeedsInlineSequenceType(*elem):
				g.emitInlineSequenceType(prefix, *elem)
			}
		}
	}

	g.emit("// %s is a CHOICE type", a.Name)
	g.emit("type %sPresent int", a.Name)
	g.emit("")
	g.emit("const (")
	g.emit("    %sPresentNothing %sPresent = iota", a.Name, a.Name)
	for _, f := range a.Type.Fields {
		goName := semantic.ToGoExportedName(f.Name)
		g.emit("    %sPresent%s", a.Name, goName)
	}
	g.emit(")")
	g.emit("")
	g.emit("type %s struct {", a.Name)
	g.emit("    Present %sPresent", a.Name)
	for _, f := range a.Type.Fields {
		goType := g.sem.InlineFieldTypeName(a.Name, f)
		goName := semantic.ToGoExportedName(f.Name)
		if g.sem.IsTableConstrainedContainer(f.Type) {
			elemType := strings.TrimPrefix(goType, "[]")
			g.emit("    %s []*%s", goName, elemType)
		} else {
			g.emit("    %s *%s", goName, goType)
			if f.Type.Kind == ast.KindOctetString && f.Type.ContainingType != "" {
				rawFieldName := strings.ToLower(goName[:1]) + goName[1:] + "_Raw"
				g.emit("    %s []byte", rawFieldName)
				g.emit("    %s_DecodeError error", rawFieldName)
			}
		}
	}
	if a.Type.Extensible {
		g.emit("    UnknownExtensionIndex int64")
		g.emit("    UnknownExtensionValue []byte")
	}
	g.emit("}")
	g.emit("")

	// Encode / Decode using templates
	if a.Type.Extensible && len(extFields) > 0 {
		rootEncCases := make([]string, len(rootFields))
		for i, f := range rootFields {
			rootEncCases[i] = g.choiceRootEncCase(f, a.Name)
		}
		extEncCases := make([]string, len(extFields))
		for i, f := range extFields {
			extEncCases[i] = g.choiceExtEncCase(f, a.Name)
		}
		g.emitTemplate(g.renderChoiceEncExt(choiceEncExtData{
			TypeName:  a.Name,
			RootCount: rootCount,
			N:         n,
			ExtCount:  len(extFields),
			RootCases: rootEncCases,
			ExtCases:  extEncCases,
		}))
		g.emit("")
		g.emit("")

		rootDecCases := make([]string, len(rootFields))
		for i, f := range rootFields {
			rootDecCases[i] = g.choiceRootDecCase(f, a.Name)
		}
		extDecCases := make([]string, len(extFields))
		for i, f := range extFields {
			extDecCases[i] = g.choiceExtDecCase(f, a.Name, i)
		}
		g.emitTemplate(g.renderChoiceDecExt(choiceDecExtData{
			TypeName:  a.Name,
			RootCount: rootCount,
			N:         n,
			ExtCount:  len(extFields),
			RootCases: rootDecCases,
			ExtCases:  extDecCases,
		}))
	} else {
		encCases := make([]string, len(rootFields))
		for i, f := range rootFields {
			encCases[i] = g.choiceRootEncCase(f, a.Name)
		}
		g.emitTemplate(g.renderChoiceEncSimple(choiceEncData{
			TypeName:    a.Name,
			Extensible:  a.Type.Extensible,
			TotalCount:  len(a.Type.Fields),
			N:           n,
			EncodeCases: encCases,
		}))
		g.emit("")
		g.emit("")

		decCases := make([]string, len(rootFields))
		for i, f := range rootFields {
			decCases[i] = g.choiceRootDecCase(f, a.Name)
		}
		g.emitTemplate(g.renderChoiceDecSimple(choiceDecData{
			TypeName:    a.Name,
			Extensible:  a.Type.Extensible,
			N:           n,
			DecodeCases: decCases,
		}))
	}
	g.emit("")
	g.emitContainingAccessors(a)
}

// emitInlineChoiceType generates a CHOICE type definition and encode/decode methods
// for an inline CHOICE field within a SEQUENCE. The prefix is the synthesized type name.
func (g *goGen) emitInlineChoiceType(prefix string, choiceType ast.Type) {
	for i := range choiceType.Fields {
		fieldPrefix := prefix + "_" + semantic.ToGoExportedName(choiceType.Fields[i].Name)
		switch {
		case choiceType.Fields[i].Type.Kind == ast.KindChoice:
			g.emitInlineChoiceType(fieldPrefix, choiceType.Fields[i].Type)
		case g.sem.NeedsInlineSequenceType(choiceType.Fields[i].Type):
			g.emitInlineSequenceType(fieldPrefix, choiceType.Fields[i].Type)
		}
	}
	rootCount := len(choiceType.Fields)
	if choiceType.Extensible && choiceType.RootFieldCount > 0 && choiceType.RootFieldCount <= len(choiceType.Fields) {
		rootCount = choiceType.RootFieldCount
	}
	rootFields := choiceType.Fields[:rootCount]
	extFields := choiceType.Fields[rootCount:]
	n := len(rootFields)
	g.emit("// %s is a CHOICE type", prefix)
	g.emit("type %sPresent int", prefix)
	g.emit("")
	g.emit("const (")
	g.emit("    %sPresentNothing %sPresent = iota", prefix, prefix)
	for _, f := range choiceType.Fields {
		goName := semantic.ToGoExportedName(f.Name)
		g.emit("    %sPresent%s", prefix, goName)
	}
	g.emit(")")
	g.emit("")
	g.emit("type %s struct {", prefix)
	g.emit("    Present %sPresent", prefix)
	for _, f := range choiceType.Fields {
		goType := g.sem.InlineFieldTypeName(prefix, f)
		goName := semantic.ToGoExportedName(f.Name)
		if g.sem.IsTableConstrainedContainer(f.Type) {
			elemType := strings.TrimPrefix(goType, "[]")
			g.emit("    %s []*%s", goName, elemType)
		} else {
			g.emit("    %s *%s", goName, goType)
			if f.Type.Kind == ast.KindOctetString && f.Type.ContainingType != "" {
				rawFieldName := strings.ToLower(goName[:1]) + goName[1:] + "_Raw"
				g.emit("    %s []byte", rawFieldName)
				g.emit("    %s_DecodeError error", rawFieldName)
			}
		}
	}
	if choiceType.Extensible {
		g.emit("    UnknownExtensionIndex int64")
		g.emit("    UnknownExtensionValue []byte")
	}
	g.emit("}")
	g.emit("")

	if choiceType.Extensible && len(extFields) > 0 {
		rootEncCases := make([]string, len(rootFields))
		for i, f := range rootFields {
			rootEncCases[i] = g.choiceRootEncCase(f, prefix)
		}
		extEncCases := make([]string, len(extFields))
		for i, f := range extFields {
			extEncCases[i] = g.choiceExtEncCase(f, prefix)
		}
		g.emitTemplate(g.renderChoiceEncExt(choiceEncExtData{
			TypeName:  prefix,
			RootCount: rootCount,
			N:         n,
			ExtCount:  len(extFields),
			RootCases: rootEncCases,
			ExtCases:  extEncCases,
		}))
		g.emit("")
		g.emit("")

		rootDecCases := make([]string, len(rootFields))
		for i, f := range rootFields {
			rootDecCases[i] = g.choiceRootDecCase(f, prefix)
		}
		extDecCases := make([]string, len(extFields))
		for i, f := range extFields {
			extDecCases[i] = g.choiceExtDecCase(f, prefix, i)
		}
		g.emitTemplate(g.renderChoiceDecExt(choiceDecExtData{
			TypeName:  prefix,
			RootCount: rootCount,
			N:         n,
			ExtCount:  len(extFields),
			RootCases: rootDecCases,
			ExtCases:  extDecCases,
		}))
	} else {
		encCases := make([]string, len(rootFields))
		for i, f := range rootFields {
			encCases[i] = g.choiceRootEncCase(f, prefix)
		}
		g.emitTemplate(g.renderChoiceEncSimple(choiceEncData{
			TypeName:    prefix,
			Extensible:  choiceType.Extensible,
			TotalCount:  len(choiceType.Fields),
			N:           n,
			EncodeCases: encCases,
		}))
		g.emit("")
		g.emit("")

		decCases := make([]string, len(rootFields))
		for i, f := range rootFields {
			decCases[i] = g.choiceRootDecCase(f, prefix)
		}
		g.emitTemplate(g.renderChoiceDecSimple(choiceDecData{
			TypeName:    prefix,
			Extensible:  choiceType.Extensible,
			N:           n,
			DecodeCases: decCases,
		}))
	}
	g.emit("")
}

func (g *goGen) emitInlineSequenceType(prefix string, seqType ast.Type) {
	g.emitSequence(ast.Assignment{
		Name: prefix,
		Type: &seqType,
	})
}

// ── SequenceOf ──

func (g *goGen) emitSequenceOf(a ast.Assignment) {
	elemType := g.sem.SequenceOfElemType(*a.Type.ElementType)
	inline := a.Type.ElementType.Kind == ast.KindChoice || g.sem.NeedsInlineSequenceType(*a.Type.ElementType)
	if inline {
		elemType = a.Name + "_Item"
		if a.Type.ElementType.Kind == ast.KindChoice {
			g.emitInlineChoiceType(elemType, *a.Type.ElementType)
		} else {
			g.emitInlineSequenceType(elemType, *a.Type.ElementType)
		}
	}
	minS, maxS, minRef, maxRef := g.sem.SizeRange(a.Type.Constraints)

	encBody := g.captureEmit(func() {
		if inline {
			g.emit("if err := item.Encode(b); err != nil { return err }")
		} else if semantic.NeedsEncodeImpl(a.Type.ElementType) {
			g.emitEncodeFieldValue("(*item)", *a.Type.ElementType)
		} else {
			g.emit("        _ = item")
			g.emit("        // encode (*v)[i]: kind=%s not implemented", a.Type.ElementType.Kind)
			g.emit("        if err := runtime.Unsupported(); err != nil { return err }")
		}
	})
	decBody := g.captureEmit(func() {
		if inline {
			g.emit("if err := item.Decode(b); err != nil { return err }")
		} else if semantic.NeedsEncodeImpl(a.Type.ElementType) {
			g.emitDecodeFieldValue("(*item)", *a.Type.ElementType)
		} else {
			g.emit("        _ = item")
			g.emit("        // decode (*v)[i]: kind=%s not implemented", a.Type.ElementType.Kind)
			g.emit("        if err := runtime.Unsupported(); err != nil { return err }")
		}
	})

	g.emitTemplate(g.renderSeqOf(sequenceOfData{
		TypeName:   a.Name,
		ElemType:   elemType,
		SliceType:  "[]" + elemType,
		MinS:       minS,
		MaxS:       maxS,
		MinSRef:    minRef,
		MaxSRef:    maxRef,
		HasRange:   minS >= 0 && maxS >= 0,
		HasMin:     a.Type.Constraints != nil && minS >= 0,
		EncBody:    encBody,
		DecBody:    decBody,
		Extensible: a.Type.Constraints != nil && a.Type.Constraints.SizeExtensible,
	}))
	g.emit("")
}

// ── Ref ──

func (g *goGen) emitRef(a ast.Assignment) {
	if concrete := g.sem.ResolveParameterizedContainerList(*a.Type, nil, 0); concrete != nil {
		a.Type = concrete
		g.emitSequenceOf(a)
		return
	}
	baseName := a.Type.Name
	safeName := semantic.SanitizeGoIdent(baseName)
	goBase := g.sem.ResolveGoType(baseName)
	isBuiltin := goBase != baseName

	if g.sem.ParamNames[safeName] {
		g.emitTemplate(g.renderRefParam(refData{
			TypeName: a.Name,
			BaseName: baseName,
		}))
		return
	}

	var params string
	if len(a.Type.Parameters) > 0 {
		var parts []string
		for _, p := range a.Type.Parameters {
			parts = append(parts, p.Name)
		}
		params = strings.Join(parts, ", ")
	}

	if isBuiltin {
		minS, maxS, minRef, maxRef := g.sem.SizeRange(a.Type.Constraints)
		g.emitTemplate(g.renderRefBuiltin(refData{
			TypeName:   a.Name,
			BaseName:   baseName,
			GoBase:     goBase,
			Params:     params,
			HasSizeExt: a.Type.Constraints != nil && a.Type.Constraints.SizeExtensible,
			MinSize:    minS,
			MaxSize:    maxS,
			MinSizeRef: minRef,
			MaxSizeRef: maxRef,
		}))
	} else {
		g.emitTemplate(g.renderRefDelegate(refData{
			TypeName: a.Name,
			BaseName: baseName,
			GoBase:   goBase,
			SafeName: safeName,
			Params:   params,
		}))
	}
	g.emit("")
}

func (g *goGen) resolveGoType(asn1Name string) string {
	if goType := semantic.BuiltinGoType(asn1Name); goType != "" {
		return goType
	}
	return asn1Name
}

// ── ClassRef ──

func (g *goGen) emitClassRef(a ast.Assignment) {
	g.emitTemplate(g.renderClassRef(classRefData{
		TypeName: a.Name,
		BaseName: a.Type.Name,
	}))
	g.emit("")
}

// ── Resolve / constraint helpers ──

func (g *goGen) resolveContainerConstraints(t ast.Type) *ast.Constraints {
	if t.Constraints != nil {
		return t.Constraints
	}
	if t.Kind == ast.KindRef || t.Kind != "" {
		if a := g.sem.FindAssignment(t.Name); a != nil && a.Type != nil {
			return a.Type.Constraints
		}
	}
	return nil
}
