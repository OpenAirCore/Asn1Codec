package parser

import (
	"strings"
	"testing"

	"codeup.aliyun.com/radionxt/Asn1Codec/ast"
)

func TestParseStringMultiReturnsStandaloneModuleParseError(t *testing.T) {
	_, err := ParseStringMulti(`-- ASN1START
BrokenModule DEFINITIONS ::= BEGIN
    Count ::= INTEGER (0..)
END
-- ASN1STOP`)
	if err == nil {
		t.Fatal("expected parse error")
	}
	if !strings.Contains(err.Error(), `module "BrokenModule"`) {
		t.Fatalf("expected module name in error, got %v", err)
	}
}

func TestParseStringMultiDisambiguatesCrossModuleDuplicates(t *testing.T) {
	mod, err := ParseStringMulti(`-- ASN1START
First DEFINITIONS ::= BEGIN
    Shared ::= INTEGER
END
-- ASN1STOP
-- ASN1START
Second DEFINITIONS ::= BEGIN
    Shared ::= BOOLEAN
    Wrapper ::= SEQUENCE { value Shared }
END
-- ASN1STOP`)
	if err != nil {
		t.Fatal(err)
	}
	byName := map[string]ast.Assignment{}
	for _, a := range mod.Assignments {
		byName[a.Name] = a
	}
	if a, ok := byName["Shared"]; !ok || a.Type.Kind != ast.KindInteger {
		t.Fatalf("expected original Shared INTEGER, got %#v", byName["Shared"])
	}
	renamed := "Second.Shared"
	if a, ok := byName[renamed]; !ok || a.Type.Kind != ast.KindBoolean {
		t.Fatalf("expected renamed %s BOOLEAN, got %#v", renamed, byName[renamed])
	}
	wrapper := byName["Wrapper"].Type
	if wrapper == nil || len(wrapper.Fields) != 1 || wrapper.Fields[0].Type.Name != renamed {
		t.Fatalf("expected Wrapper.value to reference %s, got %#v", renamed, wrapper)
	}
}

func TestParseInteger(t *testing.T) {
	mod := mustParse(t, `TestModule DEFINITIONS ::= BEGIN
    Count ::= INTEGER
END
`)
	assertAssignment(t, mod.Assignments[0], "Count", "INTEGER")
}

func TestParseIntegerNamedNumbers(t *testing.T) {
	// INTEGER with a named number list plus range constraint:
	// PriorityLevel ::= INTEGER { spare (0), highest (1), lowest (14), no-priority (15) } (0..15)
	mod := mustParse(t, `TestModule DEFINITIONS ::= BEGIN
    PriorityLevel ::= INTEGER { spare (0), highest (1), lowest (14), no-priority (15) } (0..15)
END
`)
	a := mod.Assignments[0]
	if a.Type == nil || a.Type.Kind != ast.KindInteger {
		t.Fatalf("expected INTEGER, got %#v", a.Type)
	}
	want := []struct {
		name  string
		value int
	}{
		{"spare", 0}, {"highest", 1}, {"lowest", 14}, {"no-priority", 15},
	}
	if len(a.Type.NamedNumbers) != len(want) {
		t.Fatalf("expected %d named numbers, got %#v", len(want), a.Type.NamedNumbers)
	}
	for i, w := range want {
		nn := a.Type.NamedNumbers[i]
		if nn.Name != w.name || nn.Value != w.value {
			t.Errorf("named %d: expected %v, got %#v", i, w, nn)
		}
	}
	if c := a.Type.Constraints; c == nil || c.RangeMin != 0 || c.RangeMax != 15 {
		t.Errorf("expected range (0..15), got %#v", c)
	}
}

func TestParseBoolean(t *testing.T) {
	mod := mustParse(t, `TestModule DEFINITIONS ::= BEGIN
    Enabled ::= BOOLEAN
END
`)
	assertAssignment(t, mod.Assignments[0], "Enabled", "BOOLEAN")
}

func TestParseNull(t *testing.T) {
	mod := mustParse(t, `TestModule DEFINITIONS ::= BEGIN
    Empty ::= NULL
END
`)
	assertAssignment(t, mod.Assignments[0], "Empty", "NULL")
}

func TestParseOctetString(t *testing.T) {
	mod := mustParse(t, `TestModule DEFINITIONS ::= BEGIN
    Data ::= OCTET STRING
END
`)
	assertAssignment(t, mod.Assignments[0], "Data", "OCTET STRING")
}

func TestParseBitString(t *testing.T) {
	mod := mustParse(t, `TestModule DEFINITIONS ::= BEGIN
    Flags ::= BIT STRING
END
`)
	assertAssignment(t, mod.Assignments[0], "Flags", "BIT STRING")
}

func TestParseEnumerated(t *testing.T) {
	mod := mustParse(t, `TestModule DEFINITIONS ::= BEGIN
    Color ::= ENUMERATED { red, green, blue }
END
`)
	a := mod.Assignments[0]
	assertAssignment(t, a, "Color", "ENUMERATED")
	if len(a.Type.EnumValues) != 3 {
		t.Fatalf("expected 3 enum values, got %d", len(a.Type.EnumValues))
	}
}

func TestParseMultipleAssignments(t *testing.T) {
	mod := mustParse(t, `TestModule DEFINITIONS ::= BEGIN
    Count ::= INTEGER
    Name ::= OCTET STRING
    Active ::= BOOLEAN
END
`)
	if len(mod.Assignments) != 3 {
		t.Fatalf("expected 3 assignments, got %d", len(mod.Assignments))
	}
}

func TestParseSequence(t *testing.T) {
	mod := mustParse(t, `TestModule DEFINITIONS ::= BEGIN
    Person ::= SEQUENCE {
        name OCTET STRING,
        age INTEGER
    }
END
`)
	a := mod.Assignments[0]
	assertAssignment(t, a, "Person", "SEQUENCE")
	if len(a.Type.Fields) != 2 {
		t.Fatalf("expected 2 fields, got %d", len(a.Type.Fields))
	}
	if a.Type.Fields[1].Name != "age" || a.Type.Fields[1].Type.Kind != "INTEGER" {
		t.Errorf("field 1: expected name='age' type='INTEGER', got name='%s' type='%s'",
			a.Type.Fields[1].Name, a.Type.Fields[1].Type.Kind)
	}
}

func TestParseChoice(t *testing.T) {
	mod := mustParse(t, `TestModule DEFINITIONS ::= BEGIN
    Option ::= CHOICE {
        intVal INTEGER,
        strVal OCTET STRING
    }
END
`)
	a := mod.Assignments[0]
	assertAssignment(t, a, "Option", "CHOICE")
	if len(a.Type.Fields) != 2 {
		t.Fatalf("expected 2 fields, got %d", len(a.Type.Fields))
	}
}

func TestParseSequenceOf(t *testing.T) {
	mod := mustParse(t, `TestModule DEFINITIONS ::= BEGIN
    List ::= SEQUENCE (SIZE (1..10)) OF INTEGER
END
`)
	a := mod.Assignments[0]
	assertAssignment(t, a, "List", "SEQUENCE OF")
	if a.Type.ElementType == nil || a.Type.ElementType.Kind != "INTEGER" {
		t.Errorf("expected element type INTEGER, got %v", a.Type.ElementType)
	}
}

func TestParseOptional(t *testing.T) {
	mod := mustParse(t, `TestModule DEFINITIONS ::= BEGIN
    Record ::= SEQUENCE {
        name OCTET STRING,
        age INTEGER OPTIONAL
    }
END
`)
	f := mod.Assignments[0].Type.Fields
	if !f[1].Optional {
		t.Error("expected 'age' field to be optional")
	}
}

// ── Layer 2: constraints, named values, defaults, extensions ──

func TestParseIntegerWithRangeConstraint(t *testing.T) {
	mod := mustParse(t, `TestModule DEFINITIONS ::= BEGIN
    Count ::= INTEGER (1..100)
END
`)
	a := mod.Assignments[0]
	if a.Type.Constraints == nil {
		t.Fatal("expected constraints")
	}
	if a.Type.Constraints.RangeMin != 1 || a.Type.Constraints.RangeMax != 100 {
		t.Errorf("expected range 1..100, got %d..%d", a.Type.Constraints.RangeMin, a.Type.Constraints.RangeMax)
	}
}

func TestParseOctetStringWithSizeConstraint(t *testing.T) {
	mod := mustParse(t, `TestModule DEFINITIONS ::= BEGIN
    Data ::= OCTET STRING (SIZE (1..255))
END
`)
	a := mod.Assignments[0]
	if a.Type.Constraints == nil || a.Type.Constraints.SizeMin != 1 || a.Type.Constraints.SizeMax != 255 {
		t.Errorf("expected SIZE 1..255, got %v", a.Type.Constraints)
	}
}

func TestParseOctetStringWithFixedSize(t *testing.T) {
	mod := mustParse(t, `TestModule DEFINITIONS ::= BEGIN
    Id ::= OCTET STRING (SIZE (16))
END
`)
	c := mod.Assignments[0].Type.Constraints
	if c == nil || c.SizeFixed != 16 {
		t.Errorf("expected fixed SIZE 16, got %v", c)
	}
}

func TestParseEnumeratedWithNumbers(t *testing.T) {
	mod := mustParse(t, `TestModule DEFINITIONS ::= BEGIN
    Priority ::= ENUMERATED { low(0), medium(1), high(2) }
END
`)
	a := mod.Assignments[0]
	if len(a.Type.EnumValues) != 3 {
		t.Fatalf("expected 3 values, got %d", len(a.Type.EnumValues))
	}
	if a.Type.EnumValues[0] != "low" || a.Type.EnumValues[2] != "high" {
		t.Errorf("unexpected enum values: %v", a.Type.EnumValues)
	}
}

func TestParseExtensibleEnumerated(t *testing.T) {
	mod := mustParse(t, `TestModule DEFINITIONS ::= BEGIN
    Status ::= ENUMERATED { active, suspended, ..., unknown, deleted }
END
`)
	a := mod.Assignments[0]
	if a.Type.Kind != "ENUMERATED" {
		t.Fatalf("expected ENUMERATED, got %s", a.Type.Kind)
	}
	if !a.Type.Extensible {
		t.Error("expected Extensible=true for enum with ...")
	}
	if a.Type.RootFieldCount != 2 {
		t.Errorf("expected RootFieldCount=2, got %d", a.Type.RootFieldCount)
	}
	if len(a.Type.EnumValues) != 4 {
		t.Fatalf("expected 4 enum values (root + extension), got %d", len(a.Type.EnumValues))
	}
	if a.Type.EnumValues[2] != "unknown" || a.Type.EnumValues[3] != "deleted" {
		t.Errorf("expected extension values parsed, got %v", a.Type.EnumValues)
	}
}

func TestParseExtensibleEnumeratedNoExtensionValues(t *testing.T) {
	mod := mustParse(t, `TestModule DEFINITIONS ::= BEGIN
    Status ::= ENUMERATED { active, suspended, ... }
END
`)
	a := mod.Assignments[0]
	if !a.Type.Extensible {
		t.Error("expected Extensible=true for enum with ...")
	}
	if a.Type.RootFieldCount != 2 {
		t.Errorf("expected RootFieldCount=2, got %d", a.Type.RootFieldCount)
	}
	if len(a.Type.EnumValues) != 2 {
		t.Errorf("expected 2 enum values, got %d", len(a.Type.EnumValues))
	}
}

func TestParseRRCEstablishmentCauseExtensibleEnum(t *testing.T) {
	mod := mustParse(t, `TestModule DEFINITIONS ::= BEGIN
    RRCEstablishmentCause ::= ENUMERATED {
        emergency,
        highPriorityAccess,
        mt-Access,
        mo-Signalling,
        mo-Data,
        mo-VoiceCall,
        mo-VideoCall,
        mo-SMS,
        mps-PriorityAccess,
        mcs-PriorityAccess,
        ...,
        notAvailable,
        mo-ExceptionData
    }
END
`)
	a := mod.Assignments[0]
	if a.Type.Kind != "ENUMERATED" {
		t.Fatalf("expected ENUMERATED, got %s", a.Type.Kind)
	}
	if !a.Type.Extensible {
		t.Fatal("expected Extensible=true")
	}
	if a.Type.RootFieldCount != 10 {
		t.Errorf("expected RootFieldCount=10, got %d", a.Type.RootFieldCount)
	}
	want := []string{
		"emergency", "highPriorityAccess", "mt-Access", "mo-Signalling",
		"mo-Data", "mo-VoiceCall", "mo-VideoCall", "mo-SMS",
		"mps-PriorityAccess", "mcs-PriorityAccess", "notAvailable", "mo-ExceptionData",
	}
	if len(a.Type.EnumValues) != len(want) {
		t.Fatalf("expected %d enum values, got %d: %v", len(want), len(a.Type.EnumValues), a.Type.EnumValues)
	}
	for i, w := range want {
		if a.Type.EnumValues[i] != w {
			t.Errorf("enumValues[%d] = %q, want %q", i, a.Type.EnumValues[i], w)
		}
	}
}

func TestParseTypeReference(t *testing.T) {
	mod := mustParse(t, `TestModule DEFINITIONS ::= BEGIN
    UserId ::= INTEGER
    User ::= SEQUENCE {
        id UserId,
        name OCTET STRING
    }
END
`)
	if len(mod.Assignments) != 2 {
		t.Fatalf("expected 2 assignments, got %d", len(mod.Assignments))
	}
	userType := mod.Assignments[1].Type
	if userType.Fields[0].Type.Kind != "REF" || userType.Fields[0].Type.Name != "UserId" {
		t.Errorf("expected REF to UserId, got Kind=%s Name=%s",
			userType.Fields[0].Type.Kind, userType.Fields[0].Type.Name)
	}
}

func TestParseExtensionMarker(t *testing.T) {
	mod := mustParse(t, `TestModule DEFINITIONS ::= BEGIN
    Message ::= SEQUENCE {
        id INTEGER,
        ...,
        name OCTET STRING OPTIONAL
    }
END
`)
	msg := mod.Assignments[0]
	if !msg.Type.Extensible {
		t.Error("expected extensible SEQUENCE")
	}
	if msg.Type.RootFieldCount != 1 {
		t.Errorf("expected root field count 1, got %d", msg.Type.RootFieldCount)
	}
}

func TestParseDefault(t *testing.T) {
	mod := mustParse(t, `TestModule DEFINITIONS ::= BEGIN
    Config ::= SEQUENCE {
        timeout INTEGER DEFAULT 30
    }
END
`)
	f := mod.Assignments[0].Type.Fields[0]
	if !f.Default {
		t.Error("expected 'timeout' to have DEFAULT")
	}
	if f.DefaultValue != "30" {
		t.Errorf("expected default value 30, got %q", f.DefaultValue)
	}
}

func TestParseWithComponentsConstraint(t *testing.T) {
	mod := mustParse(t, `TestModule DEFINITIONS ::= BEGIN
    Config ::= SEQUENCE {
        sib SystemInformationBlockType1(WITH COMPONENTS {..., nonCriticalExtension ABSENT})
    }
END
`)
	f := mod.Assignments[0].Type.Fields[0]
	if f.Type.Kind != ast.KindRef || f.Type.Name != "SystemInformationBlockType1" {
		t.Fatalf("expected reference SystemInformationBlockType1, got %#v", f.Type)
	}
}

func TestParseBitStringDefault(t *testing.T) {
	mod := mustParse(t, `TestModule DEFINITIONS ::= BEGIN
    Config ::= SEQUENCE {
        ncc-Permitted BIT STRING(SIZE (8)) DEFAULT '11111111'B,
        mask OCTET STRING DEFAULT 'A5'H
    }
END
`)
	fields := mod.Assignments[0].Type.Fields
	if !fields[0].Default || fields[0].DefaultValue != "'11111111'B" {
		t.Errorf("unexpected binary default: %#v", fields[0])
	}
	if !fields[1].Default || fields[1].DefaultValue != "'A5'H" {
		t.Errorf("unexpected hex default: %#v", fields[1])
	}
}

func TestParseChoiceWithExtension(t *testing.T) {
	mod := mustParse(t, `TestModule DEFINITIONS ::= BEGIN
    Value ::= CHOICE {
        intVal INTEGER,
        ...,
        strVal OCTET STRING
    }
END
`)
	if !mod.Assignments[0].Type.Extensible {
		t.Error("expected extensible CHOICE")
	}
	if mod.Assignments[0].Type.RootFieldCount != 1 {
		t.Errorf("expected root field count 1, got %d", mod.Assignments[0].Type.RootFieldCount)
	}
}

func TestParseTableConstraintVariants(t *testing.T) {
	mod := mustParse(t, `TestModule DEFINITIONS ::= BEGIN
    Message ::= SEQUENCE {
        protocolIEs ProtocolIE-Container ({MyIEs}),
        value MY-CLASS.&Value ({MySet}{@id}),
        ext ProtocolExtensionContainer { {MyExts} }
    }
END
`)
	fields := mod.Assignments[0].Type.Fields
	if fields[0].Type.TableConstraint != "{MyIEs}" {
		t.Errorf("expected first table constraint {MyIEs}, got %q", fields[0].Type.TableConstraint)
	}
	if fields[1].Type.TableConstraint != "{MySet}{@id}" {
		t.Errorf("expected second table constraint {MySet}{@id}, got %q", fields[1].Type.TableConstraint)
	}
	if fields[2].Type.TableConstraint != "{MyExts}" {
		t.Errorf("expected third table constraint {MyExts}, got %q", fields[2].Type.TableConstraint)
	}
}

// ── Layer 3: IMPORTS, EXPORTS, nested types ──

func TestParseImports(t *testing.T) {
	mod := mustParse(t, `TestModule DEFINITIONS ::= BEGIN
IMPORTS
    UserId FROM OtherModule
    GroupId FROM AnotherModule;
    Count ::= INTEGER
END
`)
	if len(mod.Imports) != 2 {
		t.Fatalf("expected 2 imports, got %d", len(mod.Imports))
	}
	imp := mod.Imports[0]
	if imp.Name != "UserId" || imp.Module != "OtherModule" {
		t.Errorf("import[0]: expected UserId FROM OtherModule, got %s FROM %s", imp.Name, imp.Module)
	}
	imp = mod.Imports[1]
	if imp.Name != "GroupId" || imp.Module != "AnotherModule" {
		t.Errorf("import[1]: expected GroupId FROM AnotherModule, got %s FROM %s", imp.Name, imp.Module)
	}
}

func TestParseEmptyModule(t *testing.T) {
	mod := mustParse(t, `TestModule DEFINITIONS ::= BEGIN
END
`)
	if mod.Name != "TestModule" {
		t.Errorf("expected 'TestModule', got '%s'", mod.Name)
	}
	if len(mod.Assignments) != 0 {
		t.Errorf("expected 0 assignments, got %d", len(mod.Assignments))
	}
}

// ── Layer 4: Information Object Class, Object Sets ──

func TestParseObjectClass(t *testing.T) {
	mod := mustParse(t, `TestModule DEFINITIONS ::= BEGIN
    MY-CLASS ::= CLASS {
        &id INTEGER,
        &name OCTET STRING,
        &Value,
        &criticality Criticality UNIQUE
    }
    WITH SYNTAX {
        ID          &id
        CRITICALITY &criticality
        TYPE        &Value
        NAME        &name
    }
END
`)
	a := mod.Assignments[0]
	if a.Name != "MY-CLASS" {
		t.Errorf("expected 'MY-CLASS', got '%s'", a.Name)
	}
	if a.ObjectClass == nil {
		t.Fatal("expected ObjectClass to be set")
	}
	oc := a.ObjectClass
	if len(oc.Fields) != 4 {
		t.Fatalf("expected 4 class fields, got %d", len(oc.Fields))
	}
	if oc.Fields[0].Name != "id" || oc.Fields[0].Type.Kind != "INTEGER" {
		t.Errorf("field 0: expected id/INTEGER, got %s/%s", oc.Fields[0].Name, oc.Fields[0].Type.Kind)
	}
	if oc.Fields[3].Name != "criticality" || !oc.Fields[3].Unique {
		t.Errorf("field 3: expected criticality with UNIQUE")
	}
	if len(oc.WithSyntax) != 4 {
		t.Fatalf("expected 4 syntax items, got %d", len(oc.WithSyntax))
	}
	if oc.WithSyntax[0] != "ID(&id)" {
		t.Errorf("syntax[0]: expected 'ID(&id)', got '%s'", oc.WithSyntax[0])
	}
}

func TestParseObjectClassSimple(t *testing.T) {
	mod := mustParse(t, `TestModule DEFINITIONS ::= BEGIN
    SIMPLE-CLASS ::= CLASS {
        &id INTEGER,
        &Value
    }
END
`)
	oc := mod.Assignments[0].ObjectClass
	if oc == nil {
		t.Fatal("expected ObjectClass")
	}
	if len(oc.Fields) != 2 {
		t.Fatalf("expected 2 fields, got %d", len(oc.Fields))
	}
	// field without type should have empty type
	if oc.Fields[1].Name != "Value" {
		t.Errorf("expected 'Value', got '%s'", oc.Fields[1].Name)
	}
}

func TestParseObjectSet(t *testing.T) {
	mod := mustParse(t, `TestModule DEFINITIONS ::= BEGIN
    MySet MY-CLASS ::= {
        { ID 1 CRITICALITY reject TYPE INTEGER NAME "test" } |
        { ID 2 CRITICALITY ignore TYPE BOOLEAN NAME "other" }
    }
END
`)
	a := mod.Assignments[0]
	if a.Name != "MySet" {
		t.Errorf("expected 'MySet', got '%s'", a.Name)
	}
	if a.ObjectSet == nil {
		t.Fatal("expected ObjectSet")
	}
	os := a.ObjectSet
	if os.Class != "MY-CLASS" {
		t.Errorf("expected class 'MY-CLASS', got '%s'", os.Class)
	}
	if len(os.Values) != 2 {
		t.Fatalf("expected 2 object values, got %d", len(os.Values))
	}
}

func TestParseObjectSetWithExtensionElements(t *testing.T) {
	// X.681: an object set may list extension elements after the
	// extension marker, e.g. { alpha | beta, ..., gamma | delta }
	// (as used by S1AP elementary procedure object sets).
	mod := mustParse(t, `TestModule DEFINITIONS ::= BEGIN
    MySet MY-CLASS ::= {
        alpha | beta, ...,
        gamma | delta
    }
END
`)
	os := mod.Assignments[0].ObjectSet
	if os == nil {
		t.Fatal("expected ObjectSet")
	}
	// Ref-style members merge into a single ObjectSetValue whose fields
	// carry every element (extension elements included, in order).
	if len(os.Values) != 1 {
		t.Fatalf("expected 1 object value, got %d", len(os.Values))
	}
	want := []string{"alpha", "beta", "gamma", "delta"}
	if len(os.Values[0].Fields) != len(want) {
		t.Fatalf("expected %d fields, got %d", len(want), len(os.Values[0].Fields))
	}
	for i, w := range want {
		f := os.Values[0].Fields[i]
		if f.Name != "$ref" || f.Value != w {
			t.Errorf("field %d: expected $ref %q, got %#v", i, w, f)
		}
	}
}

func TestParseObjectSetWithExtensionElementsInline(t *testing.T) {
	// Inline-object style object set with extension elements after "...,"
	mod := mustParse(t, `TestModule DEFINITIONS ::= BEGIN
    MySet MY-CLASS ::= {
        { ID 1 CRITICALITY reject } | { ID 2 CRITICALITY ignore }, ...,
        { ID 3 CRITICALITY ignore } | { ID 4 CRITICALITY ignore }
    }
END
`)
	os := mod.Assignments[0].ObjectSet
	if os == nil {
		t.Fatal("expected ObjectSet")
	}
	if len(os.Values) != 4 {
		t.Fatalf("expected 4 object values, got %d", len(os.Values))
	}
	// First extension element must carry the ID 3 field
	f := os.Values[2].Fields[0]
	if f.Name != "ID" || f.Value != "3" {
		t.Errorf("expected extension element ID 3, got %#v", f)
	}
}

func TestParseObjectSetExtensionOnly(t *testing.T) {
	// Object set with bare extension marker: { a | b, ... }
	mod := mustParse(t, `TestModule DEFINITIONS ::= BEGIN
    MySet MY-CLASS ::= {
        alpha | beta, ...
    }
END
`)
	os := mod.Assignments[0].ObjectSet
	if os == nil {
		t.Fatal("expected ObjectSet")
	}
	if len(os.Values) != 1 {
		t.Fatalf("expected 1 object value, got %d", len(os.Values))
	}
	if len(os.Values[0].Fields) != 2 {
		t.Fatalf("expected 2 fields, got %d", len(os.Values[0].Fields))
	}
}

func TestParseObjectSetInlineFieldConstraint(t *testing.T) {
	mod := mustParse(t, `TestModule DEFINITIONS ::= BEGIN
    MY-CLASS ::= CLASS {
        &id INTEGER,
        &Value
    }
    WITH SYNTAX {
        ID &id
        TYPE &Value
    }
    MySet MY-CLASS ::= {
        { ID 1 TYPE OCTET STRING (CONTAINING PayloadType) } |
        { ID 2 TYPE BIT STRING (SIZE (8)) }
    }
END
`)
	os := mod.Assignments[1].ObjectSet
	if os == nil {
		t.Fatal("expected ObjectSet")
	}
	if got := os.Values[0].Fields[1].Value; got != "OCTET STRING (CONTAINING PayloadType)" {
		t.Errorf("expected preserved CONTAINING type, got %q", got)
	}
	if os.Values[0].Fields[1].Type == nil || os.Values[0].Fields[1].Type.Kind != "OCTET STRING" {
		t.Fatalf("expected structured OCTET STRING type, got %#v", os.Values[0].Fields[1].Type)
	}
	if got := os.Values[0].Fields[1].Type.ContainingType; got != "PayloadType" {
		t.Errorf("expected containing type PayloadType, got %q", got)
	}
	if got := os.Values[1].Fields[1].Value; got != "BIT STRING (SIZE(8))" {
		t.Errorf("expected preserved SIZE type, got %q", got)
	}
	if os.Values[1].Fields[1].Type == nil || os.Values[1].Fields[1].Type.Kind != "BIT STRING" {
		t.Fatalf("expected structured BIT STRING type, got %#v", os.Values[1].Fields[1].Type)
	}
	if c := os.Values[1].Fields[1].Type.Constraints; c == nil || c.SizeFixed != 8 {
		t.Errorf("expected fixed BIT STRING size 8, got %#v", os.Values[1].Fields[1].Type.Constraints)
	}
}

func TestParseObjectSetInlineIntegerField(t *testing.T) {
	mod := mustParse(t, `TestModule DEFINITIONS ::= BEGIN
    MY-CLASS ::= CLASS {
        &id INTEGER,
        &Value
    }
    WITH SYNTAX {
        ID &id
        TYPE &Value
    }
    MySet MY-CLASS ::= {
        { ID 1 TYPE INTEGER (1..4095, ...) PRESENCE mandatory } |
        { ID 2 TYPE INTEGER (0..15) PRESENCE optional }
    }
END
`)
	os := mod.Assignments[1].ObjectSet
	if os == nil {
		t.Fatal("expected ObjectSet")
	}
	f := os.Values[0].Fields[1]
	if f.Type == nil || f.Type.Kind != ast.KindInteger {
		t.Fatalf("expected structured INTEGER type, got %#v", f)
	}
	if f.Type.Constraints == nil || !f.Type.Constraints.RangeExtensible || f.Type.Constraints.RangeMin != 1 || f.Type.Constraints.RangeMax != 4095 {
		t.Fatalf("unexpected INTEGER constraints: %#v", f.Type.Constraints)
	}
	if f.Value != "INTEGER (1..4095, ...)" {
		t.Fatalf("unexpected inline type string: %q", f.Value)
	}
}

func TestParseParameterizedType(t *testing.T) {
	mod := mustParse(t, `TestModule DEFINITIONS ::= BEGIN
    Container {MY-CLASS : ParamSet} ::= SEQUENCE {
        id INTEGER,
        value OCTET STRING
    }
END
`)
	a := mod.Assignments[0]
	if a.Name != "Container" {
		t.Errorf("expected 'Container', got '%s'", a.Name)
	}
	if len(a.Type.Parameters) != 1 {
		t.Fatalf("expected 1 parameter, got %d", len(a.Type.Parameters))
	}
	p := a.Type.Parameters[0]
	if p.Name != "ParamSet" || p.Class != "MY-CLASS" {
		t.Errorf("param: expected MY-CLASS:ParamSet, got %s:%s", p.Class, p.Name)
	}
}

func TestParseTypeReferenceActualParamsMixed(t *testing.T) {
	// Parameterized type instance whose arguments are a value, a value
	// ref and an object set — S1AP IE container aliases, e.g.
	//   E-RAB-IE-ContainerList {S1AP-PROTOCOL-IES : P} ::=
	//       ProtocolIE-ContainerList { 1, maxnoofE-RABs, {P} }
	// The numeric/object-set arguments must parse without error; the
	// definition's formal parameters are kept on Type.Parameters.
	mod := mustParse(t, `TestModule DEFINITIONS ::= BEGIN
    Alias {INTEGER : N, MY-CLASS : P} ::= Container { 1, maxN, {P} }
END
`)
	a := mod.Assignments[0]
	if a.Type == nil || a.Type.Name != "Container" {
		t.Fatalf("expected ref to Container, got %#v", a.Type)
	}
	if len(a.Type.Parameters) != 2 {
		t.Fatalf("expected 2 formal parameters, got %d", len(a.Type.Parameters))
	}
	if a.Type.Parameters[0].Name != "N" || a.Type.Parameters[1].Name != "P" {
		t.Errorf("expected formal params N and P, got %#v", a.Type.Parameters)
	}
	if len(a.Type.ActualParameters) != 3 || a.Type.ActualParameters[0].Reference != "1" || a.Type.ActualParameters[1].Name != "maxN" || a.Type.ActualParameters[2].Reference != "{P}" {
		t.Fatalf("reference arguments were overwritten by formal parameters: %#v", a.Type.ActualParameters)
	}
}

func TestParseSingleObjectSetArgIsTableConstraint(t *testing.T) {
	// A lone object set argument keeps being parsed as a table
	// constraint, e.g. ProtocolExtensionContainer { { X } }
	// (NGAP/RRC style), not as an actual parameter list.
	mod := mustParse(t, `TestModule DEFINITIONS ::= BEGIN
    Ext {MY-CLASS : P} ::= SEQUENCE {
        value OCTET STRING
    }
    Holder ::= SEQUENCE {
        ext Ext { { X } }
    }
END
`)
	h := mod.Assignments[1]
	f := h.Type.Fields[0]
	if f.Type.Name != "Ext" {
		t.Fatalf("expected ref to Ext, got %#v", f.Type)
	}
	if f.Type.TableConstraint == "" {
		t.Errorf("expected table constraint { { X } }, got none (params=%#v)", f.Type.Parameters)
	}
	if len(f.Type.Parameters) != 0 {
		t.Errorf("expected no actual params, got %#v", f.Type.Parameters)
	}
}

func TestParseCommentEndsAtClosingHyphens(t *testing.T) {
	// X.680 comments end at a closing "--" or a line break. F1AP uses
	// "OPTIONAL\n-- comment --,\n nextField", where the comma follows the
	// closing hyphens and must still terminate the previous component.
	mod := mustParse(t, `TestModule DEFINITIONS ::= BEGIN
    Item ::= SEQUENCE {
        first INTEGER OPTIONAL
        -- The above IE shall be present if needed --,
        second BOOLEAN OPTIONAL,
        ...
    }
END
`)
	fields := mod.Assignments[0].Type.Fields
	if len(fields) != 2 {
		t.Fatalf("expected 2 fields, got %d: %#v", len(fields), fields)
	}
	if fields[0].Name != "first" || fields[1].Name != "second" {
		t.Fatalf("unexpected fields: %#v", fields)
	}
}

func TestParseRangeConstraintExtensionsAndUnions(t *testing.T) {
	mod := mustParse(t, `TestModule DEFINITIONS ::= BEGIN
    SRBID ::= INTEGER (0..3, ..., 4 | 5 | 6)
    Budget ::= INTEGER (1..30|40|60, ..., 100..200)
END
`)
	srbid := mod.Assignments[0].Type
	if srbid.Constraints == nil || !srbid.Constraints.RangeExtensible || srbid.Constraints.RangeMin != 0 || srbid.Constraints.RangeMax != 3 {
		t.Fatalf("unexpected SRBID constraints: %#v", srbid.Constraints)
	}
	budget := mod.Assignments[1].Type
	if budget.Constraints == nil || !budget.Constraints.RangeExtensible || budget.Constraints.RangeMax != 30 {
		t.Fatalf("unexpected Budget constraints: %#v", budget.Constraints)
	}
}

func TestParseIdentifierBeforeCommentWithoutSpace(t *testing.T) {
	mod := mustParse(t, `TestModule DEFINITIONS ::= BEGIN
    Holder ::= SEQUENCE {
        value Value-Type-r19-- comment immediately after type
    }
END
`)
	fields := mod.Assignments[0].Type.Fields
	if len(fields) != 1 || fields[0].Type.Name != "Value-Type-r19" {
		t.Fatalf("unexpected field parse: %#v", fields)
	}
}

func TestParseExtensibleSizeWithExtensionAdditions(t *testing.T) {
	mod := mustParse(t, `TestModule DEFINITIONS ::= BEGIN
    Bits ::= BIT STRING (SIZE(8, ..., 16))
    Octets ::= OCTET STRING (SIZE(1..4, ..., 8..16))
END
`)
	bits := mod.Assignments[0].Type.Constraints
	if bits == nil || !bits.SizeExtensible || bits.SizeFixed != 8 {
		t.Fatalf("unexpected BIT STRING constraints: %#v", bits)
	}
	octets := mod.Assignments[1].Type.Constraints
	if octets == nil || !octets.SizeExtensible || octets.SizeMin != 1 || octets.SizeMax != 4 {
		t.Fatalf("unexpected OCTET STRING constraints: %#v", octets)
	}
}

func TestParseBitStringNamedBits(t *testing.T) {
	mod := mustParse(t, `TestModule DEFINITIONS ::= BEGIN
    Algorithms ::= BIT STRING { nea1-128(1), nea2-128(2), nea3-128(3) } (SIZE(16, ...))
END
`)
	bits := mod.Assignments[0].Type
	if bits.Kind != ast.KindBitString {
		t.Fatalf("expected BIT STRING, got %s", bits.Kind)
	}
	if len(bits.NamedNumbers) != 3 || bits.NamedNumbers[0].Name != "nea1-128" || bits.NamedNumbers[0].Value != 1 {
		t.Fatalf("unexpected named bits: %#v", bits.NamedNumbers)
	}
	if bits.Constraints == nil || !bits.Constraints.SizeExtensible || bits.Constraints.SizeFixed != 16 {
		t.Fatalf("unexpected constraints: %#v", bits.Constraints)
	}
}

// helpers

func mustParse(t *testing.T, input string) *ast.Module {
	t.Helper()
	mod, err := ParseString(input)
	if err != nil {
		t.Fatalf("ParseString error: %v", err)
	}
	return mod
}

func assertAssignment(t *testing.T, a ast.Assignment, name, kind string) {
	t.Helper()
	if a.Name != name {
		t.Errorf("expected name '%s', got '%s'", name, a.Name)
	}
	if a.Type.Kind != ast.Kind(kind) {
		t.Errorf("expected type '%s', got '%s'", kind, a.Type.Kind)
	}
}
