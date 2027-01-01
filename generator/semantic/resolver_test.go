package semantic

import (
	"testing"

	"codeup.aliyun.com/radionxt/Asn1Codec/ast"
)

func TestTypedConstExprUsesUnifiedReferenceResolution(t *testing.T) {
	g := &Resolver{
		AssignmentByName: map[string]*ast.Assignment{
			"My_Code": {
				Name: "My-Code",
				Type: &ast.Type{
					Kind: ast.KindInteger,
					Constraints: &ast.Constraints{
						RangeMax: 255,
					},
				},
			},
			"id_First": {
				Name:  "id-First",
				Value: "1",
				Type: &ast.Type{
					Kind: ast.KindRef,
					Name: "My-Code",
				},
			},
		},
	}

	expr, ok := g.TypedConstExpr("My-Code", "id-First")
	if !ok {
		t.Fatal("expected typedConstExpr to resolve named INTEGER typed const reference")
	}
	if expr != "My_Code(MyCode_id_First)" {
		t.Fatalf("typedConstExpr() = %q, want %q", expr, "My_Code(MyCode_id_First)")
	}
}

func TestResolveClassRefTypeRequiresExactValueFieldMatch(t *testing.T) {
	g := &Resolver{
		ClassFieldTypes: map[string]string{
			"MyClass.id": "MyCode",
		},
		ClassValueTypes: map[string]map[string][]string{
			"MyClass": {
				"InitiatingMessage": {"FooType"},
			},
		},
	}

	if got := g.ResolveClassRefType("MyClass.&InitiatingMessage"); got != "InitiatingMessageValue" {
		t.Fatalf("resolveClassRefType exact match = %q, want %q", got, "InitiatingMessageValue")
	}
	if got := g.ResolveClassRefType("MyClass.&SuccessfulOutcome"); got != "" {
		t.Fatalf("resolveClassRefType should not use fuzzy fallback, got %q", got)
	}
}

func TestProcedureOpenTypeInfoIgnoresFieldOrder(t *testing.T) {
	g := &Resolver{
		ClassFieldAlts: map[string]map[string][]ClassAlt{
			"NGAP_ELEMENTARY_PROCEDURE": {
				"InitiatingMessage": {{TypeName: "FooType"}},
			},
		},
	}
	a := ast.Assignment{
		Name: "InitiatingMessage",
		Type: &ast.Type{
			Kind: ast.KindSequence,
			Fields: []ast.Field{
				{Name: "value", Type: ast.Type{Kind: ast.KindClassRef, Name: "NGAP-ELEMENTARY-PROCEDURE.&InitiatingMessage"}},
				{Name: "criticality", Type: ast.Type{Kind: ast.KindClassRef, Name: "NGAP-ELEMENTARY-PROCEDURE.&criticality"}},
				{Name: "procedureCode", Type: ast.Type{Kind: ast.KindClassRef, Name: "NGAP-ELEMENTARY-PROCEDURE.&procedureCode"}},
			},
		},
	}

	className, valueField, ok := g.ProcedureOpenTypeInfo(a)
	if !ok {
		t.Fatalf("procedureOpenTypeInfo() = not ok, want ok")
	}
	if className != "NGAP_ELEMENTARY_PROCEDURE" {
		t.Fatalf("procedureOpenTypeInfo className = %q, want %q", className, "NGAP_ELEMENTARY_PROCEDURE")
	}
	if valueField != "InitiatingMessage" {
		t.Fatalf("procedureOpenTypeInfo valueField = %q, want %q", valueField, "InitiatingMessage")
	}
}

func TestDeriveContainerName(t *testing.T) {
	tests := []struct {
		baseName   string
		constraint string
		want       string
	}{
		{"ProtocolIE-Container", "{NGSetupRequestIEs}", "ProtocolIE_ContainerNGSetupRequestIEs"},
		{"ProtocolExtensionContainer", "{MyExtIEs}", "ProtocolExtensionContainerMyExtIEs"},
		{"PrivateIE-Container", "{PrivateIEs}", "PrivateIE_ContainerPrivateIEs"},
		{"ProtocolIE-ContainerList", "{MyList}", "ProtocolIE_ContainerListMyList"},
		{"ProtocolIE-ContainerPair", "{PairIES}", "ProtocolIE_ContainerPairPairIES"},
		{"ProtocolIE-SingleContainer", "{Single}", "ProtocolIE_SingleContainerSingle"},
	}
	for _, tt := range tests {
		got := DeriveContainerName(tt.baseName, tt.constraint)
		if got != tt.want {
			t.Errorf("DeriveContainerName(%q, %q) = %q, want %q", tt.baseName, tt.constraint, got, tt.want)
		}
	}
}

func TestExtractIESetName(t *testing.T) {
	tests := []struct {
		tc   string
		want string
	}{
		{"{NGSetupRequestIEs}", "NGSetupRequestIEs"},
		{"{ MySet }", "MySet"},
		{"{PDUSessionResourceSetupRequestIEs}", "PDUSessionResourceSetupRequestIEs"},
	}
	for _, tt := range tests {
		got := ExtractIESetName(tt.tc)
		if got != tt.want {
			t.Errorf("ExtractIESetName(%q) = %q, want %q", tt.tc, got, tt.want)
		}
	}
}

func TestIsTableConstrainedContainer(t *testing.T) {
	g := &Resolver{}
	// Container type names match
	if !g.IsTableConstrainedContainer(ast.Type{Kind: ast.KindRef, Name: "ProtocolIE-Container", TableConstraint: "{MyIEs}"}) {
		t.Error("expected ProtocolIE-Container with table constraint to be recognized")
	}
	// Direct SEQUENCE OF with table constraint → not a container (SEQUENCE OF never has tableConstraint in real AST)
	if g.IsTableConstrainedContainer(ast.Type{Kind: "SEQUENCE OF", TableConstraint: "{MyIEs}"}) {
		t.Error("expected SEQUENCE OF with table constraint to NOT be recognized")
	}
	// No table constraint → not a container
	if g.IsTableConstrainedContainer(ast.Type{Name: "ProtocolIE-Container"}) {
		t.Error("expected ProtocolIE-Container without table constraint to NOT be recognized")
	}
	// Regular type with table constraint → not a container
	if g.IsTableConstrainedContainer(ast.Type{Name: "INTEGER", TableConstraint: "{MyIEs}"}) {
		t.Error("expected INTEGER with table constraint to NOT be recognized")
	}
}

func TestSequenceOfElemTypeResolvesIESpecificContainer(t *testing.T) {
	g := &Resolver{}
	// E-RABToBeSetupListCtxtSUReq ::= SEQUENCE (SIZE(1.. maxnoofE-RABs)) OF
	//     ProtocolIE-SingleContainer { {E-RABToBeSetupItemCtxtSUReqIEs} }
	// The element type must be the IE-set specific container; the generic
	// ProtocolIE_SingleContainer carries a value CHOICE over every IE in the
	// specification, which would read an index that is not on the wire.
	elem := ast.Type{
		Kind:            ast.KindRef,
		Name:            "ProtocolIE-SingleContainer",
		TableConstraint: "{E-RABToBeSetupItemCtxtSUReqIEs}",
	}
	if got, want := g.SequenceOfElemType(elem), "E_RABToBeSetupItemCtxtSUReqIEs"; got != want {
		t.Errorf("sequenceOfElemType(%s) = %q, want %q", elem.Name, got, want)
	}

	// The slice variant used for struct fields keeps its existing meaning.
	containerField := ast.Type{
		Kind:            ast.KindRef,
		Name:            "ProtocolIE-Container",
		TableConstraint: "{NGSetupRequestIEs}",
	}
	if got, want := g.SequenceOfElemType(containerField), "NGSetupRequestIEs"; got != want {
		t.Errorf("sequenceOfElemType(%s) = %q, want %q", containerField.Name, got, want)
	}

	// A plain element type is untouched.
	plain := ast.Type{Kind: ast.KindRef, Name: "ProtocolIE-Field"}
	if got, want := g.SequenceOfElemType(plain), "ProtocolIE_Field"; got != want {
		t.Errorf("sequenceOfElemType(%s) = %q, want %q", plain.Name, got, want)
	}
}

func TestSequenceOfElemTypeKeepsFormalParameter(t *testing.T) {
	g := &Resolver{ParamNames: map[string]bool{"IEsSetParam": true}}
	// ProtocolIE-Container ::= SEQUENCE (SIZE(0..maxProtocolIEs)) OF
	//     ProtocolIE-Field {{IEsSetParam}}
	elem := ast.Type{
		Kind:            ast.KindRef,
		Name:            "ProtocolIE-Field",
		TableConstraint: "{IEsSetParam}",
	}
	if got, want := g.SequenceOfElemType(elem), "ProtocolIE_Field"; got != want {
		t.Errorf("sequenceOfElemType(%s) = %q, want %q", elem.Name, got, want)
	}
}
