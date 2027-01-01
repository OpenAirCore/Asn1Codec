package semantic

import (
	"slices"
	"strings"

	"codeup.aliyun.com/radionxt/Asn1Codec/ast"
)

// ClassAlt is one alternative of a procedure/class field, used to generate
// table-constrained open-type sequences and value CHOICE types.
type ClassAlt struct {
	ProcConst   string
	TypeName    string
	Criticality string
}

// Resolver owns the language-neutral semantic view of an ASN.1 module.
type Resolver struct {
	Mod              *ast.Module
	AssignmentByName map[string]*ast.Assignment // sanitized name -> assignment
	ConstByName      map[string]int             // assignment name -> integer value

	ParamNames       map[string]bool
	ClassMaps        map[string][]SyntaxEntry
	ClassFieldTypes  map[string]string // "ClassName.fieldName" -> canonical type name
	ClassFieldAlts   map[string]map[string][]ClassAlt
	ClassValueTypes  map[string]map[string][]string // "ClassName" -> {"fieldName" -> []typeKey}
	InlineValueTypes map[string]ast.Type            // inline object-set type key -> AST type
}

func New(mod *ast.Module) *Resolver {
	r := &Resolver{
		Mod:              mod,
		AssignmentByName: make(map[string]*ast.Assignment),
		ConstByName:      make(map[string]int),
		InlineValueTypes: make(map[string]ast.Type),
	}
	r.initLookupMaps()
	r.ClassMaps = r.CollectClassMaps()
	r.CollectClassValueTypes(r.ClassMaps)
	r.ParamNames = r.collectParamNames()
	return r
}

func (r *Resolver) initLookupMaps() {
	for i := range r.Mod.Assignments {
		a := &r.Mod.Assignments[i]
		r.AssignmentByName[SanitizeGoIdent(a.Name)] = a
		if a.Value != "" {
			if val, ok := ParseSignedIntLiteral(a.Value); ok {
				r.ConstByName[a.Name] = val
			}
		}
	}
}

func (r *Resolver) collectParamNames() map[string]bool {
	paramNames := make(map[string]bool)
	for _, a := range r.Mod.Assignments {
		if a.Type != nil {
			for _, p := range a.Type.Parameters {
				paramNames[SanitizeGoIdent(p.Name)] = true
			}
		}
	}
	return paramNames
}

func (r *Resolver) FindAssignment(name string) *ast.Assignment {
	return r.AssignmentByName[SanitizeGoIdent(name)]
}

func (r *Resolver) TypeName(t ast.Type) string {
	switch t.Kind {
	case ast.KindInteger:
		return "int64"
	case ast.KindBoolean:
		return "bool"
	case ast.KindNull:
		return "struct{}"
	case ast.KindOctetString:
		if t.ContainingType != "" {
			return SanitizeGoIdent(t.ContainingType)
		}
		return "[]byte"
	case ast.KindBitString:
		return "runtime.BitString"
	case ast.KindEnumerated:
		return "int64"
	case ast.KindRef:
		safe := SanitizeGoIdent(t.Name)
		if r.ParamNames[safe] {
			return "any"
		}
		if goType := BuiltinGoType(t.Name); goType != "" {
			return goType
		}
		return safe
	case ast.KindClassRef:
		if goType := r.ResolveClassRefType(t.Name); goType != "" {
			return goType
		}
		return "any"
	case ast.KindSequenceOf:
		if t.ElementType != nil {
			return "[]" + r.TypeName(*t.ElementType)
		}
		return "[]any"
	case ast.KindObjectIdentifier:
		return "[]byte"
	case ast.KindSequence:
		if len(t.Fields) == 0 {
			return "struct{}"
		}
		return "any"
	default:
		if IsStringType(t.Kind) {
			return "[]byte"
		}
		return "any"
	}
}

func (r *Resolver) ResolveGoType(asn1Name string) string {
	if goType := BuiltinGoType(asn1Name); goType != "" {
		return goType
	}
	return asn1Name
}

func (r *Resolver) ResolveContainerConstraints(t ast.Type) *ast.Constraints {
	if t.Constraints != nil {
		return t.Constraints
	}
	if t.Kind == ast.KindRef || t.Kind != "" {
		if a := r.FindAssignment(t.Name); a != nil && a.Type != nil {
			return a.Type.Constraints
		}
	}
	return nil
}

func (r *Resolver) CollectClassValueTypes(classMaps map[string][]SyntaxEntry) {
	classValueTypes := make(map[string]map[string][]string)
	for _, a := range r.Mod.Assignments {
		if a.ObjectSet == nil {
			continue
		}
		className := SanitizeGoIdent(a.ObjectSet.Class)
		syntaxToField := SyntaxFieldNameMap(classMaps[className])
		for _, val := range a.ObjectSet.Values {
			for _, f := range val.Fields {
				if f.Name == "$ref" {
					continue
				}
				typeKey := ObjectSetFieldTypeKey(f)
				if f.Type != nil {
					if _, exists := r.InlineValueTypes[typeKey]; !exists {
						r.InlineValueTypes[typeKey] = *f.Type
					}
				}
				if r.IsTypedValueConstRef(typeKey) {
					continue
				}
				if typeKey == strings.ToLower(typeKey) {
					continue
				}
				if classValueTypes[className] == nil {
					classValueTypes[className] = make(map[string][]string)
				}
				fieldName := syntaxToField[f.Name]
				if fieldName == "" {
					fieldName = SyntaxNameToFieldName(f.Name)
				}
				if !slices.Contains(classValueTypes[className][fieldName], typeKey) {
					classValueTypes[className][fieldName] = append(classValueTypes[className][fieldName], typeKey)
				}
			}
		}
	}
	r.ClassValueTypes = classValueTypes
}

func (r *Resolver) CollectContainerTypes() map[string]string {
	containerTypes := make(map[string]string)
	for _, a := range r.Mod.Assignments {
		if a.Type == nil {
			continue
		}
		for _, f := range a.Type.Fields {
			if r.IsTableConstrainedContainer(f.Type) {
				specificName := DeriveContainerName(f.Type.Name, f.Type.TableConstraint)
				containerTypes[specificName] = f.Type.Name
			}
		}
	}
	return containerTypes
}
