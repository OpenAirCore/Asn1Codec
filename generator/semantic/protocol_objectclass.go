package semantic

import (
	"strings"

	"codeup.aliyun.com/radionxt/Asn1Codec/ast"
)

// ── CLASS / ObjectSet / IE set ──

func (r *Resolver) CollectClassFieldAlts(classMaps map[string][]SyntaxEntry) map[string]map[string][]ClassAlt {
	out := make(map[string]map[string][]ClassAlt)
	for _, a := range r.Mod.Assignments {
		if a.ObjectSet == nil {
			continue
		}
		className := SanitizeGoIdent(a.ObjectSet.Class)
		syntaxToField := make(map[string]string)
		for _, e := range classMaps[className] {
			syntaxToField[e.SyntaxName] = e.Field
		}
		for _, val := range a.ObjectSet.Values {
			var (
				procConst   string
				criticality string
				fieldTypes  = make(map[string]string)
			)
			for _, f := range val.Fields {
				actualField := syntaxToField[f.Name]
				if actualField == "" {
					actualField = SyntaxNameToFieldName(f.Name)
				}
				switch actualField {
				case "procedureCode":
					fieldType := r.ClassFieldTypes[className+"."+actualField]
					if expr, ok := r.TypedConstExpr(fieldType, f.Value); ok {
						procConst = expr
					}
				case "criticality":
					criticality = "Criticality" + ToGoExportedName(f.Value)
				default:
					if f.Value != "" && f.Value != strings.ToLower(f.Value) && !r.IsTypedValueConstRef(f.Value) {
						fieldTypes[actualField] = SanitizeGoIdent(f.Value)
					}
				}
			}
			if procConst == "" {
				continue
			}
			if criticality == "" {
				criticality = "CriticalityIgnore"
			}
			for fieldName, typeName := range fieldTypes {
				if out[className] == nil {
					out[className] = make(map[string][]ClassAlt)
				}
				out[className][fieldName] = append(out[className][fieldName], ClassAlt{
					ProcConst:   procConst,
					TypeName:    typeName,
					Criticality: criticality,
				})
			}
		}
	}
	return out
}

func (r *Resolver) CollectClassMaps() map[string][]SyntaxEntry {
	classMaps := make(map[string][]SyntaxEntry)
	classFieldTypes := make(map[string]string)
	for _, a := range r.Mod.Assignments {
		if a.ObjectClass != nil {
			name := SanitizeGoIdent(a.Name)
			classMaps[name] = r.BuildSyntaxMap(a.ObjectClass)
			for _, f := range a.ObjectClass.Fields {
				if f.Type.Kind != "" {
					classFieldTypes[name+"."+f.Name] = r.TypeName(f.Type)
				}
			}
		}
	}
	r.ClassFieldTypes = classFieldTypes
	r.ClassFieldAlts = r.CollectClassFieldAlts(classMaps)
	return classMaps
}

// ── Procedure open type (3GPP-style IE container) ──

func (r *Resolver) ProcedureOpenTypeInfo(a ast.Assignment) (string, string, bool) {
	if a.Type == nil || a.Type.Kind != ast.KindSequence || len(a.Type.Fields) < 3 {
		return "", "", false
	}
	var className string
	hasProcedureCode := false
	hasCriticality := false
	valueField := ""
	for _, field := range a.Type.Fields {
		if field.Type.Kind != ast.KindClassRef {
			return "", "", false
		}
		refClassName, refFieldName, ok := SplitClassRef(field.Type.Name)
		if !ok {
			return "", "", false
		}
		if className == "" {
			className = refClassName
		} else if className != refClassName {
			return "", "", false
		}
		switch refFieldName {
		case "procedureCode":
			hasProcedureCode = true
		case "criticality":
			hasCriticality = true
		default:
			if len(r.ClassFieldAlts[className][refFieldName]) == 0 {
				continue
			}
			if valueField != "" && valueField != refFieldName {
				return "", "", false
			}
			valueField = refFieldName
		}
	}
	if className == "" || !hasProcedureCode || !hasCriticality || valueField == "" {
		return "", "", false
	}
	return className, valueField, true
}

// ── CLASS and ObjectSet ──

type SyntaxEntry struct {
	SyntaxName string
	Field      string
	Optional   bool
}

func (r *Resolver) BuildSyntaxMap(oc *ast.ObjectClass) []SyntaxEntry {
	if len(oc.WithSyntax) == 0 {
		var entries []SyntaxEntry
		for _, f := range oc.Fields {
			entries = append(entries, SyntaxEntry{
				SyntaxName: f.Name,
				Field:      f.Name,
				Optional:   f.Optional,
			})
		}
		return entries
	}

	var entries []SyntaxEntry
	for _, item := range oc.WithSyntax {
		entry := ParseSyntaxItem(item)
		if entry != nil {
			entries = append(entries, *entry)
		}
	}
	return entries
}

// ── IE set detection ──

func (r *Resolver) IsInlineIESet(a ast.Assignment) bool {
	if a.ObjectSet == nil {
		return false
	}
	if classAssign := r.FindAssignment(a.ObjectSet.Class); classAssign != nil && classAssign.ObjectClass != nil {
		if ObjectClassLooksLikeInlineIESet(classAssign.ObjectClass, r.BuildSyntaxMap(classAssign.ObjectClass)) {
			return true
		}
	}
	if len(a.ObjectSet.Values) == 0 {
		return false
	}
	for _, val := range a.ObjectSet.Values {
		for _, f := range val.Fields {
			if IsInlineIEValueSyntaxName(f.Name) {
				return true
			}
		}
	}
	return false
}

type IESetFieldLayout struct {
	IDSyntaxNames          map[string]bool
	CriticalitySyntaxNames map[string]bool
	ValueSyntaxNames       map[string]bool
	PresenceSyntaxNames    map[string]bool
	IDFieldName            string
	IDFieldType            string
	CritFieldName          string
	CritFieldType          string
	ValueFieldName         string
}

func (r *Resolver) ResolveIESetFieldLayout(className string, syntaxMap []SyntaxEntry) IESetFieldLayout {
	layout := IESetFieldLayout{
		IDSyntaxNames:          make(map[string]bool),
		CriticalitySyntaxNames: make(map[string]bool),
		ValueSyntaxNames:       make(map[string]bool),
		PresenceSyntaxNames:    make(map[string]bool),
		IDFieldType:            "int64",
		CritFieldType:          "Criticality",
		IDFieldName:            "Id",
		CritFieldName:          "Criticality",
		ValueFieldName:         "Value",
	}
	for _, entry := range syntaxMap {
		role := IESetFieldRole(entry)
		if role == "" {
			continue
		}
		goFieldName := ToGoExportedName(entry.Field)
		classFieldKey := className + "." + entry.Field
		goType := r.ClassFieldTypes[classFieldKey]
		switch role {
		case "id":
			layout.IDSyntaxNames[entry.SyntaxName] = true
			layout.IDFieldName = goFieldName
			if goType != "" {
				layout.IDFieldType = goType
			}
		case "criticality":
			layout.CriticalitySyntaxNames[entry.SyntaxName] = true
			layout.CritFieldName = goFieldName
			if goType != "" {
				layout.CritFieldType = goType
			}
		case "value":
			layout.ValueSyntaxNames[entry.SyntaxName] = true
			layout.ValueFieldName = goFieldName
		case "presence":
			layout.PresenceSyntaxNames[entry.SyntaxName] = true
		}
	}
	return layout
}

type IESetEntry struct {
	ID, Criticality, Value, Presence string
}

func (r *Resolver) CollectIESetEntries(values []ast.ObjectSetValue, layout IESetFieldLayout) ([]IESetEntry, []string, map[string]ast.ObjectSetFieldValue) {
	var entries []IESetEntry
	var valueTypes []string
	seenTypes := make(map[string]bool)
	valueFields := make(map[string]ast.ObjectSetFieldValue)

	for _, val := range values {
		if len(val.Fields) == 0 || val.Fields[0].Name == "$ref" {
			continue
		}
		var e IESetEntry
		for _, f := range val.Fields {
			switch {
			case layout.IDSyntaxNames[f.Name]:
				e.ID = f.Value
			case layout.CriticalitySyntaxNames[f.Name]:
				e.Criticality = f.Value
			case layout.ValueSyntaxNames[f.Name]:
				typeKey := ObjectSetFieldTypeKey(f)
				e.Value = typeKey
				if _, ok := valueFields[typeKey]; !ok {
					valueFields[typeKey] = f
				}
				if !seenTypes[typeKey] {
					seenTypes[typeKey] = true
					valueTypes = append(valueTypes, typeKey)
				}
			case layout.PresenceSyntaxNames[f.Name]:
				e.Presence = f.Value
			}
		}
		if e.ID != "" {
			entries = append(entries, e)
		}
	}
	return entries, valueTypes, valueFields
}

func (r *Resolver) IDRefToConstName(IDFieldType, idRef string) string {
	return r.ConstRefToConstName(IDFieldType, idRef)
}
