package semantic

import (
	"fmt"
	"strconv"
	"strings"

	"codeup.aliyun.com/radionxt/Asn1Codec/ast"
)

func Atoi(s string) (int, error) {
	var n int
	for _, c := range s {
		if c < '0' || c > '9' {
			return 0, fmt.Errorf("bad number: %s", s)
		}
		n = n*10 + int(c-'0')
	}
	return n, nil
}

func BuiltinGoType(name string) string {
	switch {
	case strings.HasPrefix(name, "OCTET STRING"):
		return "[]byte"
	case strings.HasPrefix(name, "BIT STRING"):
		return "[]byte"
	case name == "OBJECT IDENTIFIER":
		return "[]byte"
	case name == "PrintableString" || name == "VisibleString" || name == "UTF8String" ||
		name == "IA5String" || name == "NumericString" || name == "UTCTime" || name == "GeneralizedTime":
		return "[]byte"
	}
	return ""
}

func ConstGroupBaseName(typeName string) string {
	return strings.ReplaceAll(SanitizeGoIdent(typeName), "_", "")
}

func ConstValueOrName(v int, ref string) string {
	if ref != "" {
		return ref
	}
	return strconv.Itoa(v)
}

func DeriveContainerName(baseName, tableConstraint string) string {
	return SanitizeGoIdent(baseName) + SanitizeGoIdent(ExtractIESetName(tableConstraint))
}

func ExtractIESetName(tc string) string {
	s := strings.TrimPrefix(tc, "{")
	s = strings.TrimSuffix(s, "}")
	return strings.TrimSpace(s)
}

func IEFieldName(asn1Type string) string {
	switch {
	case strings.HasPrefix(asn1Type, "OCTET STRING (CONTAINING "):
		inner := strings.TrimSuffix(strings.TrimPrefix(asn1Type, "OCTET STRING (CONTAINING "), ")")
		return SanitizeTypeDescriptor(inner)
	case strings.HasPrefix(asn1Type, "OCTET STRING"):
		if asn1Type != "OCTET STRING" {
			return "OctetString" + SanitizeTypeDescriptor(strings.TrimPrefix(asn1Type, "OCTET STRING"))
		}
		return "OctetString"
	case strings.HasPrefix(asn1Type, "BIT STRING (CONTAINING "):
		inner := strings.TrimSuffix(strings.TrimPrefix(asn1Type, "BIT STRING (CONTAINING "), ")")
		return SanitizeTypeDescriptor(inner)
	case strings.HasPrefix(asn1Type, "BIT STRING"):
		if asn1Type != "BIT STRING" {
			return "BitString" + SanitizeTypeDescriptor(strings.TrimPrefix(asn1Type, "BIT STRING"))
		}
		return "BitString"
	case strings.HasPrefix(asn1Type, "INTEGER"):
		body := strings.TrimSpace(strings.TrimPrefix(asn1Type, "INTEGER"))
		body = strings.TrimPrefix(body, "(")
		body = strings.TrimSuffix(body, ")")
		if idx := strings.Index(body, ","); idx >= 0 {
			body = strings.TrimSpace(body[:idx])
		}
		if parts := strings.SplitN(body, "..", 2); len(parts) == 2 {
			min := strings.ReplaceAll(SanitizeGoIdent(strings.TrimSpace(parts[0])), "-", "Neg")
			max := strings.ReplaceAll(SanitizeGoIdent(strings.TrimSpace(parts[1])), "-", "Neg")
			if min == max {
				return "Integer" + min
			}
			return "Integer" + min + "_" + max
		}
		return "Integer"
	case asn1Type == "PrintableString":
		return "PrintableString"
	case asn1Type == "VisibleString":
		return "VisibleString"
	case asn1Type == "UTF8String":
		return "UTF8String"
	case asn1Type == "OBJECT IDENTIFIER":
		return "ObjectIdentifier"
	default:
		return SanitizeGoIdent(asn1Type)
	}
}

func IESetFieldRole(entry SyntaxEntry) string {
	switch {
	case IsIESetIDSyntaxName(entry.SyntaxName):
		return "id"
	case IsIESetCriticalitySyntaxName(entry.SyntaxName):
		return "criticality"
	case IsInlineIEValueSyntaxName(entry.SyntaxName):
		return "value"
	case IsIESetPresenceSyntaxName(entry.SyntaxName):
		return "presence"
	}
	fieldName := strings.TrimPrefix(strings.TrimSpace(entry.Field), "&")
	switch fieldName {
	case "id":
		return "id"
	case "criticality":
		return "criticality"
	case "Value", "Extension", "FirstValue", "SecondValue":
		return "value"
	case "presence":
		return "presence"
	default:
		return ""
	}
}

func InlineObjectSetTypeKey(t *ast.Type) string {
	if t == nil {
		return ""
	}
	key := string(t.Kind)
	if t.ContainingType != "" {
		return key + " (CONTAINING " + t.ContainingType + ")"
	}
	if t.Constraints == nil {
		return key
	}
	c := t.Constraints
	switch {
	case c.SizeFixed > 0:
		return fmt.Sprintf("%s (SIZE(%d))", key, c.SizeFixed)
	case c.SizeMinRef != "" || c.SizeMaxRef != "" || c.SizeMin != 0 || c.SizeMax != 0:
		min := strconv.Itoa(c.SizeMin)
		max := strconv.Itoa(c.SizeMax)
		if c.SizeMinRef != "" {
			min = c.SizeMinRef
		}
		if c.SizeMaxRef != "" {
			max = c.SizeMaxRef
		}
		return fmt.Sprintf("%s (SIZE(%s..%s))", key, min, max)
	case c.RangeExtensible || c.RangeMinSet || c.RangeMin != 0 || c.RangeMax != 0 || c.RangeMinRef != "" || c.RangeMaxRef != "":
		min := strconv.Itoa(c.RangeMin)
		max := strconv.Itoa(c.RangeMax)
		if c.RangeMinRef != "" {
			min = c.RangeMinRef
		}
		if c.RangeMaxRef != "" {
			max = c.RangeMaxRef
		}
		return fmt.Sprintf("%s (%s..%s)", key, min, max)
	default:
		return key
	}
}

func IsIESetCriticalitySyntaxName(name string) bool {
	return strings.EqualFold(strings.TrimSpace(name), "CRITICALITY")
}

func IsIESetIDSyntaxName(name string) bool {
	return strings.EqualFold(strings.TrimSpace(name), "ID")
}

func IsIESetPresenceSyntaxName(name string) bool {
	return strings.EqualFold(strings.TrimSpace(name), "PRESENCE")
}

func IsInlineIEValueSyntaxName(name string) bool {
	switch strings.ToUpper(strings.TrimSpace(name)) {
	case "TYPE", "EXTENSION", "FIRST TYPE", "SECOND TYPE":
		return true
	default:
		return false
	}
}

func IsStringType(kind ast.Kind) bool {
	switch kind {
	case ast.KindPrintableString, ast.KindVisibleString, ast.KindUTF8String,
		ast.KindIA5String, ast.KindNumericString:
		return true
	}
	return false
}

func IsValueAssignment(a ast.Assignment) bool {
	if a.Type == nil {
		return false
	}
	return strings.TrimSpace(a.Value) != ""
}

func MapCriticality(v string) string {
	switch strings.ToLower(v) {
	case "reject":
		return "CriticalityReject"
	case "ignore":
		return "CriticalityIgnore"
	case "notify":
		return "CriticalityNotify"
	default:
		return "CriticalityReject"
	}
}

func MapPresence(v string) string {
	switch strings.ToLower(v) {
	case "mandatory":
		return "PresenceMandatory"
	case "optional":
		return "PresenceOptional"
	case "conditional":
		return "PresenceConditional"
	default:
		return "PresenceOptional"
	}
}

func NeedsEncodeImpl(t *ast.Type) bool {
	if t == nil {
		return false
	}
	switch t.Kind {
	case ast.KindInteger, ast.KindBoolean, ast.KindNull, ast.KindOctetString, ast.KindBitString,
		ast.KindEnumerated, ast.KindRef, ast.KindClassRef, ast.KindObjectIdentifier:
		return true
	}
	return false
}

func ObjectClassLooksLikeInlineIESet(oc *ast.ObjectClass, syntaxMap []SyntaxEntry) bool {
	if oc == nil {
		return false
	}
	hasID := false
	hasValue := false
	for _, entry := range syntaxMap {
		switch IESetFieldRole(entry) {
		case "id":
			hasID = true
		case "value":
			hasValue = true
		}
	}
	if hasID && hasValue {
		return true
	}
	for _, f := range oc.Fields {
		name := strings.ToLower(strings.TrimPrefix(f.Name, "&"))
		if name == "id" || strings.HasSuffix(name, "id") {
			hasID = true
		}
		if strings.Contains(name, "value") || strings.Contains(name, "extension") {
			hasValue = true
		}
	}
	return hasID && hasValue
}

func ObjectSetFieldGoName(fv ast.ObjectSetFieldValue) string {
	if fv.Type != nil {
		switch fv.Type.Kind {
		case ast.KindOctetString:
			if fv.Type.ContainingType != "" {
				return SanitizeTypeDescriptor(fv.Type.ContainingType)
			}
			if fv.Type.Constraints != nil {
				return "OctetString" + SanitizeTypeDescriptor(strings.TrimPrefix(InlineObjectSetTypeKey(fv.Type), "OCTET STRING"))
			}
			return "OctetString"
		case ast.KindBitString:
			if fv.Type.ContainingType != "" {
				return SanitizeTypeDescriptor(fv.Type.ContainingType)
			}
			if fv.Type.Constraints != nil {
				return "BitString" + SanitizeTypeDescriptor(strings.TrimPrefix(InlineObjectSetTypeKey(fv.Type), "BIT STRING"))
			}
			return "BitString"
		case ast.KindInteger:
			if c := fv.Type.Constraints; c != nil {
				min, max := strconv.Itoa(c.RangeMin), strconv.Itoa(c.RangeMax)
				if c.RangeMinRef != "" {
					min = c.RangeMinRef
				}
				if c.RangeMaxRef != "" {
					max = c.RangeMaxRef
				}
				min = strings.ReplaceAll(SanitizeGoIdent(min), "-", "Neg")
				max = strings.ReplaceAll(SanitizeGoIdent(max), "-", "Neg")
				if min == max {
					return "Integer" + min
				}
				return "Integer" + min + "_" + max
			}
			return "Integer"
		default:
			return SanitizeGoIdent(fv.Type.Name)
		}
	}
	return IEFieldName(fv.Value)
}

func ObjectSetFieldTypeKey(fv ast.ObjectSetFieldValue) string {
	if fv.Type != nil {
		return InlineObjectSetTypeKey(fv.Type)
	}
	return fv.Value
}

func ObjectSetFieldUsesContainingType(fv ast.ObjectSetFieldValue) bool {
	return fv.Type != nil && fv.Type.Kind == ast.KindOctetString && fv.Type.ContainingType != ""
}

func ParseSignedIntLiteral(s string) (int, bool) {
	s = strings.TrimSpace(s)
	if s == "" {
		return 0, false
	}
	sign := 1
	if strings.HasPrefix(s, "-") {
		sign = -1
		s = strings.TrimPrefix(s, "-")
	}
	n, err := Atoi(s)
	if err != nil {
		return 0, false
	}
	return sign * n, true
}

func ParseSyntaxItem(item string) *SyntaxEntry {
	optional := false
	s := item
	if strings.HasPrefix(s, "[") && strings.HasSuffix(s, "]") {
		optional = true
		s = s[1 : len(s)-1]
	}
	syntaxName, fieldPart, found := strings.Cut(s, "(&")
	if !found {
		return nil
	}
	syntaxName = strings.TrimSpace(syntaxName)
	fieldPart = strings.TrimSuffix(fieldPart, ")")
	fieldName := strings.TrimSpace(fieldPart)
	return &SyntaxEntry{
		SyntaxName: syntaxName,
		Field:      fieldName,
		Optional:   optional,
	}
}

func ResolveTypeName(asn1Name string) string {
	if goType := BuiltinGoType(asn1Name); goType != "" {
		return goType
	}
	if strings.HasPrefix(asn1Name, "INTEGER") {
		return "int64"
	}
	return SanitizeGoIdent(asn1Name)
}

func SanitizeGoIdent(name string) string {
	result := strings.ReplaceAll(name, "-", "_")
	result = strings.ReplaceAll(result, ".", "_")
	result = strings.ReplaceAll(result, " ", "_")
	result = strings.ReplaceAll(result, "/", "_")
	return result
}

func SanitizePkgName(name string) string {
	return SanitizeGoIdent(strings.ToLower(name))
}

func SanitizeTypeDescriptor(s string) string {
	var b strings.Builder
	lastUnderscore := false
	for _, r := range s {
		isASCIIAlphaNum := (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9')
		if isASCIIAlphaNum {
			b.WriteRune(r)
			lastUnderscore = false
			continue
		}
		if !lastUnderscore {
			b.WriteByte('_')
			lastUnderscore = true
		}
	}
	out := strings.Trim(b.String(), "_")
	if out == "" {
		return "Value"
	}
	parts := strings.Split(out, "_")
	for i, p := range parts {
		if p == "" {
			continue
		}
		parts[i] = strings.ToUpper(p[:1]) + p[1:]
	}
	out = strings.Join(parts, "")
	if out != "" && out[0] >= '0' && out[0] <= '9' {
		out = "Value" + out
	}
	return out
}

func SplitClassRef(name string) (string, string, bool) {
	className, fieldName, found := strings.Cut(name, ".&")
	if !found {
		return "", "", false
	}
	return SanitizeGoIdent(className), SanitizeGoIdent(fieldName), true
}

func SyntaxFieldNameMap(entries []SyntaxEntry) map[string]string {
	m := make(map[string]string, len(entries))
	for _, e := range entries {
		m[e.SyntaxName] = e.Field
	}
	return m
}

func SyntaxNameToFieldName(name string) string {
	parts := strings.Fields(strings.ToLower(name))
	if len(parts) == 0 {
		return ""
	}
	var b strings.Builder
	b.WriteString(parts[0])
	for _, p := range parts[1:] {
		b.WriteString(strings.ToUpper(p[:1]) + p[1:])
	}
	return b.String()
}

func ToGoExportedName(name string) string {
	if name == "" {
		return ""
	}
	safe := SanitizeGoIdent(name)
	return strings.ToUpper(safe[:1]) + safe[1:]
}

func GroupExplicit(flags []bool, i int) bool { return len(flags) == 0 || (i < len(flags) && flags[i]) }
