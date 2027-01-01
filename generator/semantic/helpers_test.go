package semantic

import (
	"testing"

	"codeup.aliyun.com/radionxt/Asn1Codec/ast"
)

func TestInlineBuiltinObjectSetValueHelpers(t *testing.T) {
	if got := ResolveTypeName("OCTET STRING (CONTAINING PayloadType)"); got != "[]byte" {
		t.Fatalf("expected []byte for constrained OCTET STRING, got %q", got)
	}
	if got := ResolveTypeName("BIT STRING (SIZE(8))"); got != "[]byte" {
		t.Fatalf("expected []byte for constrained BIT STRING, got %q", got)
	}
	if got := IEFieldName("OCTET STRING (CONTAINING PayloadType)"); got != "PayloadType" {
		t.Fatalf("expected containing type field name PayloadType, got %q", got)
	}
	if got := IEFieldName("BIT STRING (SIZE(8))"); got != "BitStringSIZE8" {
		t.Fatalf("expected unique bit string field name, got %q", got)
	}
	fv := ast.ObjectSetFieldValue{Type: &ast.Type{Kind: ast.KindInteger, Constraints: &ast.Constraints{RangeMin: 1, RangeMax: 4095, RangeExtensible: true}}}
	if got := ObjectSetFieldGoName(fv); got != "Integer1_4095" {
		t.Fatalf("expected inline integer field name Integer1_4095, got %q", got)
	}
}
