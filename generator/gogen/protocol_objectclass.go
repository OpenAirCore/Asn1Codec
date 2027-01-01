package gogen

import (
	"fmt"
	"sort"
	"strings"

	"codeup.aliyun.com/radionxt/Asn1Codec/ast"
	"codeup.aliyun.com/radionxt/Asn1Codec/generator/semantic"
)

func (g *goGen) emitProcedureOpenTypeSequence(a ast.Assignment, className, valueField string) {
	valueType := g.sem.FieldTypeName(a.Type.Fields[2].Type)
	alts := append([]semantic.ClassAlt(nil), g.sem.ClassFieldAlts[className][valueField]...)
	sort.Slice(alts, func(i, j int) bool { return alts[i].ProcConst < alts[j].ProcConst })

	altData := make([]openTypeAltData, len(alts))
	for i, alt := range alts {
		altData[i] = openTypeAltData{
			ProcConst:   alt.ProcConst,
			TypeName:    alt.TypeName,
			Criticality: alt.Criticality,
		}
	}

	g.emitTemplate(g.renderOpenTypeSeq(openTypeSeqData{
		TypeName:  a.Name,
		ValueType: valueType,
		Alts:      altData,
	}))
}

func (g *goGen) emitObjectClass(a ast.Assignment) {
	name := semantic.SanitizeGoIdent(a.Name)
	oc := a.ObjectClass
	syntaxMap := g.sem.BuildSyntaxMap(oc)

	var fields []string
	for _, entry := range syntaxMap {
		fields = append(fields, semantic.ToGoExportedName(entry.Field))
	}
	g.emitTemplate(g.renderObjectClass(objectClassData{
		Name:   name,
		Fields: fields,
	}))
}

func (g *goGen) emitObjectSet(a ast.Assignment, classMaps map[string][]semantic.SyntaxEntry, emitted map[string]bool) {
	name := semantic.SanitizeGoIdent(a.Name)
	className := semantic.SanitizeGoIdent(a.ObjectSet.Class)
	syntaxMap := classMaps[className]

	var allItems []ast.ObjectSetValue
	allRefs := true
	for _, val := range a.ObjectSet.Values {
		if len(val.Fields) == 0 {
			continue
		}
		allItems = append(allItems, val)
		for _, f := range val.Fields {
			if f.Name != "$ref" {
				allRefs = false
			}
		}
	}

	if len(allItems) == 0 {
		varName := name
		if emitted[varName] {
			return
		}
		emitted[varName] = true
		g.emitTemplate(g.renderObjectSet(objectSetData{
			VarName:   varName,
			ClassName: className,
			IsEmpty:   true,
		}))
		return
	}

	varName := name
	if emitted[varName] {
		suffix := 2
		for emitted[varName] {
			varName = fmt.Sprintf("%s_%d", name, suffix)
			suffix++
		}
	}
	emitted[varName] = true

	if allRefs {
		var refs []string
		for _, item := range allItems {
			for _, f := range item.Fields {
				refs = append(refs, f.Value)
			}
		}
		g.emitTemplate(g.renderObjectSet(objectSetData{
			VarName:   varName,
			ClassName: className,
			AllRefs:   true,
			Refs:      refs,
		}))
	} else {
		var items [][]objectSetFieldItem
		for _, item := range allItems {
			var fields []objectSetFieldItem
			for _, f := range item.Fields {
				fields = append(fields, objectSetFieldItem{
					GoField: g.syntaxNameToField(f.Name, syntaxMap),
					Value:   f.Value,
				})
			}
			items = append(items, fields)
		}
		g.emitTemplate(g.renderObjectSet(objectSetData{
			VarName:   varName,
			ClassName: className,
			IsMulti:   len(items) > 1,
			Items:     items,
		}))
	}
}

func (g *goGen) syntaxNameToField(syntaxName string, syntaxMap []semantic.SyntaxEntry) string {
	for _, entry := range syntaxMap {
		if entry.SyntaxName == syntaxName {
			return semantic.ToGoExportedName(entry.Field)
		}
	}
	return semantic.ToGoExportedName(strings.ReplaceAll(syntaxName, " ", "_"))
}

func (g *goGen) emitObjectSetAsIEs(a ast.Assignment, classMaps map[string][]semantic.SyntaxEntry, emitted map[string]bool) {
	g.ensureRuntimeImport()
	name := semantic.SanitizeGoIdent(a.Name)
	className := semantic.SanitizeGoIdent(a.ObjectSet.Class)
	syntaxMap := classMaps[className]
	layout := g.sem.ResolveIESetFieldLayout(className, syntaxMap)

	entries, valueTypes, valueFields := g.sem.CollectIESetEntries(a.ObjectSet.Values, layout)

	if len(entries) == 0 {
		varName := name
		if emitted[varName] {
			return
		}
		emitted[varName] = true
		g.emit("// %s is an empty IE set of CLASS %s", varName, className)
		g.emit("type %s struct {}", varName)
		g.emit("")
		g.emit("func (v *%s) Encode(b *runtime.BitBuffer) error {", varName)
		g.emit("    return nil")
		g.emit("}")
		g.emit("")
		g.emit("func (v *%s) Decode(b *runtime.BitBuffer) error {", varName)
		g.emit("    return nil")
		g.emit("}")
		g.emit("")
		return
	}

	varName := name
	if emitted[varName] {
		suffix := 2
		for emitted[varName] {
			varName = fmt.Sprintf("%s_%d", name, suffix)
			suffix++
		}
	}
	emitted[varName] = true

	choiceName := varName + "Value"
	typeList := make([]string, 0, len(valueTypes))
	typeList = append(typeList, valueTypes...)

	fields := make([]objectSetChoiceFieldData, len(typeList))
	for i, t := range typeList {
		fv := valueFields[t]
		field := objectSetChoiceFieldData{
			GoName:         semantic.ObjectSetFieldGoName(fv),
			GoType:         g.sem.ObjectSetFieldGoType(fv),
			UsesContaining: semantic.ObjectSetFieldUsesContainingType(fv),
			IsBytes:        g.sem.ObjectSetFieldGoType(fv) == "[]byte",
		}
		if fv.Type != nil && fv.Type.Kind == ast.KindBitString {
			field.IsBitString = true
			field.MinBits, field.MaxBits, field.MinBitsRef, field.MaxBitsRef = g.sem.SizeRange(fv.Type.Constraints)
		}
		if fv.Type != nil && fv.Type.Kind == ast.KindInteger {
			field.IsInteger = true
			field.IntegerEncode = g.captureEmit(func() {
				g.emitEncodeFieldValueTo("(*v."+field.GoName+")", *fv.Type, "b", "            ")
			})
			field.IntegerDecode = g.captureEmit(func() {
				g.emitDecodeFieldValueFrom("(*v."+field.GoName+")", *fv.Type, "b", "        ")
			})
		}
		fields[i] = field
	}
	g.emitTemplate(g.renderObjectSetChoice(objectSetChoiceData{
		ChoiceName: choiceName,
		VarName:    varName,
		N:          len(typeList),
		Fields:     fields,
	}))
	g.emit("")

	idFieldName := layout.IDFieldName
	idFieldType := layout.IDFieldType
	critFieldName := layout.CritFieldName
	critFieldType := layout.CritFieldType
	valueFieldName := layout.ValueFieldName

	g.emitIESetFieldConstants(entries, choiceName, valueFields, func(e semantic.IESetEntry) string { return e.Criticality }, semantic.MapCriticality, "Criticality")
	g.emitIESetFieldConstants(entries, choiceName, valueFields, func(e semantic.IESetEntry) string { return e.Presence }, semantic.MapPresence, "Presence")

	g.emit("// %s is an IE type of CLASS %s", varName, className)
	g.emit("type %s struct {", varName)
	g.emit("    %s %s", idFieldName, idFieldType)
	g.emit("    %s %s", critFieldName, critFieldType)
	g.emit("    %s %s", valueFieldName, choiceName)
	g.emit("    UnknownValue []byte")
	g.emit("}")
	g.emit("")

	g.emitIESetEncode(varName, choiceName, idFieldName, critFieldName, valueFieldName, typeList, valueFields)

	g.emit("")

	g.emitIESetDecode(varName, choiceName, idFieldName, idFieldType, critFieldName, valueFieldName, entries, valueFields)
	g.emitIEValidator(varName, choiceName, layout, entries, valueFields)

	g.emit("")
}

func (g *goGen) emitIESetFieldConstants(entries []semantic.IESetEntry, choiceName string, valueFields map[string]ast.ObjectSetFieldValue, getter func(semantic.IESetEntry) string, mapper func(string) string, suffix string) {
	seen := make(map[string]bool)
	has := false
	for _, e := range entries {
		val := getter(e)
		if val != "" {
			goName := semantic.ObjectSetFieldGoName(valueFields[e.Value])
			if !seen[goName] {
				seen[goName] = true
				if !has {
					g.emit("const (")
					has = true
				}
				g.emit("    %s%s%s = %s", choiceName, goName, suffix, mapper(val))
			}
		}
	}
	if has {
		g.emit(")")
		g.emit("")
	}
}

func (g *goGen) emitIESetEncode(varName, choiceName, idFieldName, critFieldName, valueFieldName string, typeList []string, valueFields map[string]ast.ObjectSetFieldValue) {
	g.emit("func (v *%s) Encode(b *runtime.BitBuffer) error {", varName)
	g.emit("    runtime.Log.Debugf(\"Encode %s bitPos=%%d\", b.BitLen())", varName)
	g.emit("    if err := v.%s.Encode(b); err != nil {", idFieldName)
	g.emit("        return err")
	g.emit("    }")
	g.emit("    if err := v.%s.Encode(b); err != nil {", critFieldName)
	g.emit("        return err")
	g.emit("    }")
	g.emit("    if v.UnknownValue != nil { return b.EncodeOctetString(v.UnknownValue, 0, -1) }")
	g.emit("    switch v.%s.Present {", valueFieldName)
	seenIEEncode := make(map[string]bool)
	for _, t := range typeList {
		fv := valueFields[t]
		fldName := semantic.ObjectSetFieldGoName(fv)
		if seenIEEncode[fldName] {
			continue
		}
		seenIEEncode[fldName] = true
		goType := g.sem.ObjectSetFieldGoType(fv)
		g.emit("    case %sPresent%s:", choiceName, fldName)
		if semantic.ObjectSetFieldUsesContainingType(fv) {
			g.emit("        if v.%s.%s == nil {", valueFieldName, fldName)
			g.emit("            return runtime.ErrConstraintViolation")
			g.emit("        }")
			g.emit("        _payload := runtime.NewBitBuffer(b.Codec())")
			g.emit("        if err := (*v.%s.%s).Encode(_payload); err != nil {", valueFieldName, fldName)
			g.emit("            return err")
			g.emit("        }")
			g.emit("        if err := _payload.Err(); err != nil {")
			g.emit("            return err")
			g.emit("        }")
			g.emit("        if b.Codec() == runtime.APER {")
			g.emit("            b.AlignToByte()")
			g.emit("        }")
			g.emit("        if err := b.EncodeOctetString(_payload.Bytes(), 0, -1); err != nil {")
			g.emit("            return err")
			g.emit("        }")
		} else if goType == "[]byte" {
			g.emit("        if b.Codec() == runtime.APER {")
			g.emit("            b.AlignToByte()")
			g.emit("        }")
			g.emit("        if err := b.EncodeOctetString([]byte((*v.%s.%s)), 0, -1); err != nil {", valueFieldName, fldName)
			g.emit("            return err")
			g.emit("        }")
		} else if goType == "runtime.BitString" {
			minB, maxB, minRef, maxRef := g.sem.SizeRange(fv.Type.Constraints)
			g.emit("        if v.%s.%s != nil {", valueFieldName, fldName)
			g.emit("            _payload := runtime.NewBitBuffer(b.Codec())")
			g.emit("            if err := _payload.EncodeBitString(v.%s.%s.Data, v.%s.%s.BitLen, %s, %s); err != nil {", valueFieldName, fldName, valueFieldName, fldName, semantic.ConstValueOrName(minB, minRef), semantic.ConstValueOrName(maxB, maxRef))
			g.emit("                return err")
			g.emit("            }")
			g.emit("            if err := _payload.Err(); err != nil {")
			g.emit("                return err")
			g.emit("            }")
			g.emit("            if b.Codec() == runtime.APER {")
			g.emit("                b.AlignToByte()")
			g.emit("            }")
			g.emit("            if err := b.EncodeOctetString(_payload.Bytes(), 0, -1); err != nil {")
			g.emit("                return err")
			g.emit("            }")
			g.emit("        }")
		} else if goType == "int64" && fv.Type != nil && fv.Type.Kind == ast.KindInteger {
			g.emit("        if v.%s.%s != nil {", valueFieldName, fldName)
			g.emit("            _payload := runtime.NewBitBuffer(b.Codec())")
			g.emitEncodeFieldValueTo("(*v."+valueFieldName+"."+fldName+")", *fv.Type, "_payload", "            ")
			g.emit("            if err := _payload.Err(); err != nil {")
			g.emit("                return err")
			g.emit("            }")
			g.emit("            if b.Codec() == runtime.APER {")
			g.emit("                b.AlignToByte()")
			g.emit("            }")
			g.emit("            if err := b.EncodeOctetString(_payload.Bytes(), 0, -1); err != nil {")
			g.emit("                return err")
			g.emit("            }")
			g.emit("        }")
		} else {
			g.emit("        if v.%s.%s != nil {", valueFieldName, fldName)
			g.emit("            _payload := runtime.NewBitBuffer(b.Codec())")
			g.emit("            if err := (*v.%s.%s).Encode(_payload); err != nil {", valueFieldName, fldName)
			g.emit("                return err")
			g.emit("            }")
			g.emit("            if err := _payload.Err(); err != nil {")
			g.emit("                return err")
			g.emit("            }")
			g.emit("            if b.Codec() == runtime.APER {")
			g.emit("                b.AlignToByte()")
			g.emit("            }")
			g.emit("            if err := b.EncodeOctetString(_payload.Bytes(), 0, -1); err != nil {")
			g.emit("                return err")
			g.emit("            }")
			g.emit("        }")
		}
	}
	g.emit("    }")
	g.emit("    return nil")
	g.emit("}")
	g.emit("")
}

func (g *goGen) emitIESetDecode(varName, choiceName, idFieldName, idFieldType, critFieldName, valueFieldName string, entries []semantic.IESetEntry, valueFields map[string]ast.ObjectSetFieldValue) {
	g.emit("func (v *%s) Decode(b *runtime.BitBuffer) error {", varName)
	g.emit("    runtime.Log.Debugf(\"Decode %s bitPos=%%d\", b.BitLen())", varName)
	g.emit("    if err := v.%s.Decode(b); err != nil { return err }", idFieldName)
	g.emit("    if err := v.%s.Decode(b); err != nil { return err }", critFieldName)
	g.emit("    v.%s = %s{}", valueFieldName, choiceName)
	g.emit("    v.UnknownValue = nil")
	g.emit("    switch int64(v.%s) {", idFieldName)
	seenIEDecode := make(map[string]bool)
	for _, e := range entries {
		idConstName := g.sem.IDRefToConstName(idFieldType, e.ID)
		if seenIEDecode[idConstName] {
			continue
		}
		seenIEDecode[idConstName] = true
		fv, ok := valueFields[e.Value]
		if !ok {
			continue
		}
		fldName := semantic.ObjectSetFieldGoName(fv)
		goType := g.sem.ObjectSetFieldGoType(fv)
		g.emit("    case %s:", idConstName)
		g.emit("        v.%s.Present = %sPresent%s", valueFieldName, choiceName, fldName)
		if semantic.ObjectSetFieldUsesContainingType(fv) {
			g.emit("        if b.Codec() == runtime.APER {")
			g.emit("            b.AlignToByte()")
			g.emit("        }")
			g.emit("        _data, _err := b.DecodeOctetString(0, -1)")
			g.emit("        if _err != nil { return _err }")
			g.emit("        _payload := runtime.NewBitBufferFromBytes(_data, b.Codec())")
			g.emit("        v.%s.%s = new(%s)", valueFieldName, fldName, goType)
			g.emit("        if err := (*v.%s.%s).Decode(_payload); err != nil { return err }", valueFieldName, fldName)
			g.emit("        if err := _payload.Err(); err != nil {")
			g.emit("            return err")
			g.emit("        }")
		} else if goType == "[]byte" {
			g.emit("        if b.Codec() == runtime.APER {")
			g.emit("            b.AlignToByte()")
			g.emit("        }")
			g.emit("        v.%s.%s = new(%s)", valueFieldName, fldName, goType)
			g.emit("        _tmp, _err := b.DecodeOctetString(0, -1)")
			g.emit("        if _err != nil { return _err }")
			g.emit("        (*v.%s.%s) = _tmp", valueFieldName, fldName)
		} else if goType == "runtime.BitString" {
			minB, maxB, minRef, maxRef := g.sem.SizeRange(fv.Type.Constraints)
			g.emit("        if b.Codec() == runtime.APER {")
			g.emit("            b.AlignToByte()")
			g.emit("        }")
			g.emit("        _data, _err := b.DecodeOctetString(0, -1)")
			g.emit("        if _err != nil { return _err }")
			g.emit("        _payload := runtime.NewBitBufferFromBytes(_data, b.Codec())")
			g.emit("        _bits, _bitLen, _err := _payload.DecodeBitString(%s, %s)", semantic.ConstValueOrName(minB, minRef), semantic.ConstValueOrName(maxB, maxRef))
			g.emit("        if _err != nil { return _err }")
			g.emit("        if err := _payload.Err(); err != nil { return err }")
			g.emit("        v.%s.%s = new(runtime.BitString)", valueFieldName, fldName)
			g.emit("        (*v.%s.%s).Data = _bits", valueFieldName, fldName)
			g.emit("        (*v.%s.%s).BitLen = _bitLen", valueFieldName, fldName)
		} else if goType == "int64" && fv.Type != nil && fv.Type.Kind == ast.KindInteger {
			g.emit("        if b.Codec() == runtime.APER {")
			g.emit("            b.AlignToByte()")
			g.emit("        }")
			g.emit("        _data, _err := b.DecodeOctetString(0, -1)")
			g.emit("        if _err != nil { return _err }")
			g.emit("        _payload := runtime.NewBitBufferFromBytes(_data, b.Codec())")
			g.emit("        v.%s.%s = new(int64)", valueFieldName, fldName)
			g.emitDecodeFieldValueFrom("(*v."+valueFieldName+"."+fldName+")", *fv.Type, "_payload", "        ")
			g.emit("        if err := _payload.Err(); err != nil { return err }")
		} else {
			g.emit("        if b.Codec() == runtime.APER {")
			g.emit("            b.AlignToByte()")
			g.emit("        }")
			g.emit("        _data, _err := b.DecodeOctetString(0, -1)")
			g.emit("        if _err != nil { return _err }")
			g.emit("        _payload := runtime.NewBitBufferFromBytes(_data, b.Codec())")
			g.emit("        v.%s.%s = new(%s)", valueFieldName, fldName, goType)
			g.emit("        if err := (*v.%s.%s).Decode(_payload); err != nil { return err }", valueFieldName, fldName)
		}
	}
	g.emit("    default:")
	g.emit("        data, err := b.DecodeOctetString(0, -1)")
	g.emit("        if err != nil { return err }")
	g.emit("        v.UnknownValue = data")
	g.emit("    }")
	g.emit("    return b.Err()")
	g.emit("}")
	g.emit("")
}
