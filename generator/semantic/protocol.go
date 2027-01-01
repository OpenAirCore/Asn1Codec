package semantic

import (
	"strings"

	"codeup.aliyun.com/radionxt/Asn1Codec/ast"
)

// ── Value constants ──

func (r *Resolver) TypedValueConstSpec(a ast.Assignment) (fileName, prefix string, ok bool) {
	if a.Type == nil || strings.TrimSpace(a.Value) == "" || a.Type.Name == "" {
		return "", "", false
	}
	return SanitizeGoIdent(a.Type.Name) + "_Values", ConstGroupBaseName(a.Type.Name) + "_", true
}

func (r *Resolver) TypedValueConstRef(refName string) (typeBase, constName string, ok bool) {
	a := r.FindAssignment(refName)
	if a == nil {
		return "", "", false
	}
	_, prefix, ok := r.TypedValueConstSpec(*a)
	if !ok {
		return "", "", false
	}
	return strings.TrimSuffix(prefix, "_"), prefix + SanitizeGoIdent(a.Name), true
}

func (r *Resolver) IsTypedValueConstRef(refName string) bool {
	_, _, ok := r.TypedValueConstRef(refName)
	return ok
}

func (r *Resolver) TypedConstExpr(typeName, refName string) (string, bool) {
	_, constName, ok := r.TypedValueConstRef(refName)
	if !ok {
		return "", false
	}
	goType := SanitizeGoIdent(typeName)
	if goType == "" || goType == "int64" {
		return constName, true
	}
	return goType + "(" + constName + ")", true
}

func (r *Resolver) ConstRefToConstName(typeName, refName string) string {
	if _, constName, ok := r.TypedValueConstRef(refName); ok {
		return constName
	}
	return ConstGroupBaseName(typeName) + "_" + SanitizeGoIdent(refName)
}

// ── Table constraint helpers ──

// Resolve aliases such as List{P} ::= Container{1,maxItems,{P}} at the
// concrete object-set use. Both SIZE bounds and the specific IE element type
// must survive the alias chain; delegating to a generic container loses them.
func (r *Resolver) ResolveParameterizedContainerList(t ast.Type, bindings map[string]string, depth int) *ast.Type {
	if depth > 32 {
		return nil
	}
	resolve := func(name string) string {
		if value, ok := bindings[name]; ok {
			return value
		}
		return name
	}
	if t.Kind == ast.KindSequenceOf {
		if t.ElementType == nil || t.Constraints == nil {
			return nil
		}
		elem := *t.ElementType
		set := resolve(ExtractIESetName(elem.TableConstraint))
		if set == "" || r.ParamNames[SanitizeGoIdent(set)] {
			return nil
		}
		elem.TableConstraint = "{" + set + "}"
		constraints := *t.Constraints
		constraints.SizeMinRef = resolve(constraints.SizeMinRef)
		constraints.SizeMaxRef = resolve(constraints.SizeMaxRef)
		if value, ok := ParseSignedIntLiteral(constraints.SizeMinRef); ok {
			constraints.SizeMin, constraints.SizeMinRef = value, ""
		}
		if value, ok := ParseSignedIntLiteral(constraints.SizeMaxRef); ok {
			constraints.SizeMax, constraints.SizeMaxRef = value, ""
		}
		t.ElementType, t.Constraints = &elem, &constraints
		return &t
	}
	if t.Kind != ast.KindRef {
		return nil
	}
	base := r.FindAssignment(t.Name)
	if base == nil || base.Type == nil {
		return nil
	}
	args := t.ActualParameters
	if len(args) == 0 && t.TableConstraint != "" {
		args = []ast.Parameter{{Name: ExtractIESetName(t.TableConstraint)}}
	}
	if len(args) != len(base.Type.Parameters) || len(args) == 0 {
		return nil
	}
	next := make(map[string]string, len(bindings)+len(args))
	for key, value := range bindings {
		next[key] = value
	}
	for i, arg := range args {
		value := arg.Name
		if value == "" {
			value = strings.Trim(arg.Reference, "{} ")
		}
		next[base.Type.Parameters[i].Name] = resolve(value)
	}
	return r.ResolveParameterizedContainerList(*base.Type, next, depth+1)
}

func (r *Resolver) IsTableConstrainedContainer(t ast.Type) bool {
	if t.TableConstraint == "" {
		return false
	}
	return t.Kind == ast.KindRef
}

func (r *Resolver) IsSliceContainer(t ast.Type) bool {
	if t.Kind == ast.KindSequenceOf {
		return true
	}
	return r.IsTableConstrainedContainer(t)
}

func (r *Resolver) ContainerFieldTypeName(f ast.Field, ownerName string) (goType string, isSlice bool) {
	goType = r.FieldTypeName(f.Type)
	isSlice = r.IsSliceContainer(f.Type)
	if !r.IsTableConstrainedContainer(f.Type) && ownerName != "" {
		goType = r.InlineFieldTypeName(ownerName, f)
	}
	if f.Optional && r.IsTableConstrainedContainer(f.Type) && isSlice && strings.HasPrefix(goType, "[]") && !strings.HasPrefix(goType, "[]*") {
		goType = "[]*" + strings.TrimPrefix(goType, "[]")
	}
	if f.Type.Kind == ast.KindOctetString && f.Type.ContainingType != "" && !strings.HasPrefix(goType, "*") {
		goType = "*" + goType
	}
	return
}

func (r *Resolver) FieldTypeName(t ast.Type) string {
	if r.IsTableConstrainedContainer(t) {
		iesName := ExtractIESetName(t.TableConstraint)
		if iesName != "" {
			return "[]" + SanitizeGoIdent(iesName)
		}
	}
	return r.TypeName(t)
}

// SequenceOfElemType resolves the Go element type of a SEQUENCE OF. When the
// element is a table-constrained container reference such as
//
//	E-RABToBeSetupListCtxtSUReq ::= SEQUENCE (SIZE(1.. maxnoofE-RABs)) OF
//	    ProtocolIE-SingleContainer { {E-RABToBeSetupItemCtxtSUReqIEs} }
//
// the element type is the IE-set specific type, not the generic parameterized
// reference: the generic ProtocolIE_SingleContainer carries a value CHOICE over
// every IE in the specification, which encodes an index that the wire format
// does not have.
//
// A constraint naming a formal parameter (the body of ProtocolIE-Container
// itself: `... OF ProtocolIE-Field {{IEsSetParam}}`) is not an instantiation and
// keeps resolving to the element's own type.
func (r *Resolver) SequenceOfElemType(t ast.Type) string {
	if r.IsTableConstrainedContainer(t) {
		iesName := SanitizeGoIdent(ExtractIESetName(t.TableConstraint))
		if iesName != "" && !r.ParamNames[iesName] {
			return iesName
		}
	}
	return r.TypeName(t)
}

func (r *Resolver) NeedsInlineSequenceType(t ast.Type) bool {
	return t.Kind == ast.KindSequence && r.TypeName(t) != "struct{}"
}

func (r *Resolver) InlineFieldTypeName(ownerName string, f ast.Field) string {
	goName := ToGoExportedName(f.Name)
	switch {
	case f.Type.Kind == ast.KindChoice:
		return ownerName + "_" + goName
	case r.NeedsInlineSequenceType(f.Type):
		return ownerName + "_" + goName
	case f.Type.Kind == ast.KindSequenceOf && f.Type.ElementType != nil:
		elem := f.Type.ElementType
		if elem.Kind == ast.KindChoice || r.NeedsInlineSequenceType(*elem) {
			return "[]" + ownerName + "_" + goName
		}
		return r.FieldTypeName(f.Type)
	default:
		return r.FieldTypeName(f.Type)
	}
}

func (r *Resolver) GoTypeForValue(asn1Type string) string {
	if goType := BuiltinGoType(asn1Type); goType != "" {
		return goType
	}
	return SanitizeGoIdent(asn1Type)
}

func (r *Resolver) ObjectSetFieldGoType(fv ast.ObjectSetFieldValue) string {
	if fv.Type != nil {
		if fv.Type.Kind == ast.KindOctetString && fv.Type.ContainingType != "" {
			return SanitizeGoIdent(fv.Type.ContainingType)
		}
		return r.TypeName(*fv.Type)
	}
	return r.GoTypeForValue(fv.Value)
}

// ── ClassRef resolution / value CHOICE helpers ──

func (r *Resolver) ResolveClassRefType(classRef string) string {
	if r.ClassFieldTypes == nil {
		return ""
	}
	className, fieldName, ok := SplitClassRef(classRef)
	if !ok {
		return ""
	}
	key := className + "." + fieldName
	if goType, ok := r.ClassFieldTypes[key]; ok {
		return goType
	}
	if r.ClassValueTypes != nil {
		if fieldTypes, ok := r.ClassValueTypes[className]; ok {
			if types, ok := fieldTypes[fieldName]; ok && len(types) > 0 {
				choiceName := SanitizeGoIdent(fieldName) + "Value"
				return choiceName
			}
		}
	}
	return ""
}

func (r *Resolver) FilterValueChoiceTypes(types []string) []string {
	var realTypes []string
	for _, t := range types {
		if t == "OCTET STRING" {
			realTypes = append(realTypes, t)
			continue
		}
		if r.IsTypedValueConstRef(t) {
			continue
		}
		if t == strings.ToLower(t) {
			continue
		}
		realTypes = append(realTypes, t)
	}
	return realTypes
}
