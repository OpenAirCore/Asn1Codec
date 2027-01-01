package gogen

import (
	"strings"
	"testing"

	"codeup.aliyun.com/radionxt/Asn1Codec/ast"
)

func TestGenerateSimpleTypes(t *testing.T) {
	mod := &ast.Module{
		Name: "TestModule",
		Assignments: []ast.Assignment{
			{Name: "Count", Type: &ast.Type{Kind: "INTEGER", Constraints: &ast.Constraints{RangeMin: 0, RangeMax: 255}}},
			{Name: "Active", Type: &ast.Type{Kind: "BOOLEAN"}},
			{Name: "Empty", Type: &ast.Type{Kind: "NULL"}},
		},
	}

	code, err := GenerateGo(mod)
	if err != nil {
		t.Fatalf("GenerateGo error: %v", err)
	}

	// Verify the generated code contains expected type definitions
	assertContains(t, code, "type Count int64")
	assertContains(t, code, "type Active bool")
	assertContains(t, code, "type Empty struct{}")
	assertContains(t, code, "func (v *Count) Encode(b *runtime.BitBuffer)")
	assertContains(t, code, "func (v *Count) Decode(b *runtime.BitBuffer)")
}

func TestGenerateGoFilesWithOptionsUsesEncoding(t *testing.T) {
	mod := &ast.Module{
		Name: "TestModule",
		Assignments: []ast.Assignment{
			{Name: "Count", Type: &ast.Type{Kind: "INTEGER", Constraints: &ast.Constraints{RangeMin: 0, RangeMax: 255}}},
		},
	}

	files, err := GenerateGoFilesWithOptions(mod, Options{PackageName: "testmod", Encoding: "aper"})
	if err != nil {
		t.Fatalf("GenerateGoFilesWithOptions error: %v", err)
	}

	codecFile := files["codec.go"]
	assertContains(t, codecFile, `const DefaultEncoding = "aper"`)
	assertContains(t, codecFile, "var DefaultCodec runtime.Codec = runtime.APER")
	assertContains(t, codecFile, "func NewEncoderBuffer() *runtime.BitBuffer")
	assertContains(t, codecFile, "func NewDecoderBuffer(data []byte) *runtime.BitBuffer")
}

func TestGenerateGoFilesAvoidCaseInsensitiveFileCollision(t *testing.T) {
	mod := &ast.Module{
		Name: "TestModule",
		Assignments: []ast.Assignment{
			{Name: "QoSFLowsToBeForwarded-Item", Type: &ast.Type{Kind: ast.KindInteger}},
			{Name: "QoSFlowsToBeForwarded-Item", Type: &ast.Type{Kind: ast.KindInteger}},
		},
	}
	files, err := GenerateGoFilesWithOptions(mod, Options{PackageName: "xnap", Encoding: "aper"})
	if err != nil {
		t.Fatalf("GenerateGoFilesWithOptions error: %v", err)
	}
	seen := map[string]string{}
	for name := range files {
		lower := strings.ToLower(name)
		if prev, ok := seen[lower]; ok {
			t.Fatalf("case-insensitive file collision: %s vs %s", prev, name)
		}
		seen[lower] = name
	}
}

func TestGenerateGoFilesWithOptionsRejectsInvalidEncoding(t *testing.T) {
	mod := &ast.Module{Name: "TestModule"}
	_, err := GenerateGoFilesWithOptions(mod, Options{Encoding: "xer"})
	if err == nil {
		t.Fatal("expected invalid encoding error")
	}
	assertContains(t, err.Error(), "unsupported encoding")
}

func TestGenerateUnconstrainedIntegerUsesRuntimePrimitive(t *testing.T) {
	mod := &ast.Module{
		Name: "TestModule",
		Assignments: []ast.Assignment{
			{Name: "FreeInt", Type: &ast.Type{Kind: "INTEGER"}},
		},
	}

	code, err := GenerateGo(mod)
	if err != nil {
		t.Fatalf("GenerateGo error: %v", err)
	}

	assertContains(t, code, "b.EncodeUnconstrainedInt(int64(*v))")
	assertContains(t, code, "_tmp, _err := b.DecodeUnconstrainedInt()")
	assertContains(t, code, "*v = FreeInt(_tmp)")
}

func TestGenerateZeroBoundConstrainedIntegerUsesConstrainedPrimitive(t *testing.T) {
	mod := &ast.Module{
		Name: "TestModule",
		Assignments: []ast.Assignment{
			{
				Name: "ProcedureCode",
				Type: &ast.Type{
					Kind:        "INTEGER",
					Constraints: &ast.Constraints{RangeMin: 0, RangeMax: 255},
				},
			},
		},
	}

	code, err := GenerateGo(mod)
	if err != nil {
		t.Fatalf("GenerateGo error: %v", err)
	}

	assertContains(t, code, "b.EncodeConstrainedInt(int64(*v), 0, 255)")
	assertContains(t, code, "_tmp, _err := b.DecodeConstrainedInt(0, 255)")
	assertContains(t, code, "*v = ProcedureCode(_tmp)")
	assertNotContains(t, code, "EncodeUnconstrainedInt")
}

func TestGenerateSequence(t *testing.T) {
	mod := &ast.Module{
		Name: "TestModule",
		Assignments: []ast.Assignment{
			{
				Name: "Person",
				Type: &ast.Type{
					Kind: "SEQUENCE",
					Fields: []ast.Field{
						{Name: "Name", Type: ast.Type{Kind: "OCTET STRING", Constraints: &ast.Constraints{SizeMin: 1, SizeMax: 100}}},
						{Name: "Age", Type: ast.Type{Kind: "INTEGER", Constraints: &ast.Constraints{RangeMin: 0, RangeMax: 150}}},
						{Name: "Active", Type: ast.Type{Kind: "BOOLEAN"}},
					},
				},
			},
		},
	}

	code, err := GenerateGo(mod)
	if err != nil {
		t.Fatalf("GenerateGo error: %v", err)
	}

	assertContains(t, code, "type Person struct")
	assertContains(t, code, "Name []byte")
	assertContains(t, code, "Age int64")
	assertContains(t, code, "Active bool")
	assertContains(t, code, "func (v *Person) Encode(b *runtime.BitBuffer)")
	assertContains(t, code, "func (v *Person) Decode(b *runtime.BitBuffer)")
}

func TestGenerateOptional(t *testing.T) {
	mod := &ast.Module{
		Name: "TestModule",
		Assignments: []ast.Assignment{
			{
				Name: "Record",
				Type: &ast.Type{
					Kind: "SEQUENCE",
					Fields: []ast.Field{
						{Name: "Name", Type: ast.Type{Kind: "OCTET STRING"}},
						{Name: "Age", Type: ast.Type{Kind: "INTEGER"}, Optional: true},
					},
				},
			},
		},
	}

	code, err := GenerateGo(mod)
	if err != nil {
		t.Fatalf("GenerateGo error: %v", err)
	}

	assertContains(t, code, "AgePresent bool")
	assertContains(t, code, "Age int64")
	assertContains(t, code, "b.EncodeBoolean(v.AgePresent)")
	assertNotContains(t, code, "b.EncodeBoolean(true)")
}

func TestGenerateDefaultUsesPresenceBitmap(t *testing.T) {
	mod := &ast.Module{
		Name: "TestModule",
		Assignments: []ast.Assignment{
			{
				Name: "Color",
				Type: &ast.Type{
					Kind:       "ENUMERATED",
					EnumValues: []string{"red", "green"},
				},
			},
			{
				Name: "Palette",
				Type: &ast.Type{
					Kind: "SEQUENCE",
					Fields: []ast.Field{
						{Name: "Tone", Type: ast.Type{Kind: "REF", Name: "Color"}, Default: true, DefaultValue: "red"},
					},
				},
			},
		},
	}

	code, err := GenerateGo(mod)
	if err != nil {
		t.Fatalf("GenerateGo error: %v", err)
	}

	assertContains(t, code, "b.EncodeBoolean(v.Tone != ColorRed)")
	assertContains(t, code, "v.Tone = ColorRed")
}

func TestGenerateInlineEnumeratedAndBitStringDefaults(t *testing.T) {
	mod := &ast.Module{
		Name: "TestModule",
		Assignments: []ast.Assignment{
			{
				Name: "Config",
				Type: &ast.Type{
					Kind: "SEQUENCE",
					Fields: []ast.Field{
						{
							Name:         "Mode",
							Type:         ast.Type{Kind: "ENUMERATED", EnumValues: []string{"a", "b", "c"}},
							Default:      true,
							DefaultValue: "b",
						},
						{
							Name:         "Mask",
							Type:         ast.Type{Kind: "BIT STRING"},
							Default:      true,
							DefaultValue: "'101010'B",
						},
					},
				},
			},
		},
	}

	code, err := GenerateGo(mod)
	if err != nil {
		t.Fatalf("GenerateGo error: %v", err)
	}

	assertContains(t, code, "b.EncodeBoolean(v.Mode != int64(1))")
	assertContains(t, code, "v.Mode = int64(1)")
	assertContains(t, code, "!v.Mask.Equal(runtime.BitString{Data: []byte{0xa8}, BitLen: int64(6)})")
	assertContains(t, code, "v.Mask = runtime.BitString{Data: []byte{0xa8}, BitLen: int64(6)}")
	assertContains(t, code, "_modePresent, _err := b.DecodeBoolean()")
	assertContains(t, code, "_maskPresent, _err := b.DecodeBoolean()")
}

func TestGenerateChoice(t *testing.T) {
	mod := &ast.Module{
		Name: "TestModule",
		Assignments: []ast.Assignment{
			{
				Name: "Option",
				Type: &ast.Type{
					Kind: "CHOICE",
					Fields: []ast.Field{
						{Name: "IntVal", Type: ast.Type{Kind: "INTEGER"}},
						{Name: "StrVal", Type: ast.Type{Kind: "OCTET STRING"}},
					},
				},
			},
		},
	}

	code, err := GenerateGo(mod)
	if err != nil {
		t.Fatalf("GenerateGo error: %v", err)
	}

	assertContains(t, code, "OptionPresent int")
	assertContains(t, code, "OptionPresentIntVal")
	assertContains(t, code, "OptionPresentStrVal")
}

func TestGenerateEnumerated(t *testing.T) {
	mod := &ast.Module{
		Name: "TestModule",
		Assignments: []ast.Assignment{
			{
				Name: "Color",
				Type: &ast.Type{
					Kind:       "ENUMERATED",
					EnumValues: []string{"red", "green", "blue"},
				},
			},
		},
	}

	code, err := GenerateGo(mod)
	if err != nil {
		t.Fatalf("GenerateGo error: %v", err)
	}

	assertContains(t, code, "type Color int64")
	assertContains(t, code, "ColorRed")
	assertContains(t, code, "ColorGreen")
	assertContains(t, code, "ColorBlue")
}

func TestGenerateSequenceOf(t *testing.T) {
	mod := &ast.Module{
		Name: "TestModule",
		Assignments: []ast.Assignment{
			{
				Name: "List",
				Type: &ast.Type{
					Kind:        "SEQUENCE OF",
					ElementType: &ast.Type{Kind: "INTEGER", Constraints: &ast.Constraints{RangeMin: 0, RangeMax: 255}},
				},
			},
		},
	}
	code, err := GenerateGo(mod)
	if err != nil {
		t.Fatalf("GenerateGo error: %v", err)
	}
	assertContains(t, code, "type List []int64")
	assertContains(t, code, "func (v *List) Encode")
	assertContains(t, code, "func (v *List) Decode")
	assertContains(t, code, "len(*v)")
}

func TestGenerateSequenceOfWithConstraint(t *testing.T) {
	mod := &ast.Module{
		Name: "TestModule",
		Assignments: []ast.Assignment{
			{
				Name: "List",
				Type: &ast.Type{
					Kind:        "SEQUENCE OF",
					ElementType: &ast.Type{Kind: "INTEGER"},
					Constraints: &ast.Constraints{SizeMin: 1, SizeMax: 10},
				},
			},
		},
	}
	code, err := GenerateGo(mod)
	if err != nil {
		t.Fatalf("GenerateGo error: %v", err)
	}
	assertContains(t, code, "1, 10")
}

func TestGenerateSequenceOfWithoutConstraintUsesLengthDeterminant(t *testing.T) {
	mod := &ast.Module{
		Name: "TestModule",
		Assignments: []ast.Assignment{
			{
				Name: "List",
				Type: &ast.Type{
					Kind:        "SEQUENCE OF",
					ElementType: &ast.Type{Kind: "INTEGER"},
				},
			},
		},
	}
	code, err := GenerateGo(mod)
	if err != nil {
		t.Fatalf("GenerateGo error: %v", err)
	}
	assertContains(t, code, "runtime.EncodeList(b, []int64(*v), 0, -1, false")
	assertContains(t, code, "runtime.DecodeList(b, 0, -1, false")
}

func TestGenerateInlineSequenceOfField(t *testing.T) {
	mod := &ast.Module{
		Name: "TestModule",
		Assignments: []ast.Assignment{
			{
				Name: "Item",
				Type: &ast.Type{
					Kind:        "INTEGER",
					Constraints: &ast.Constraints{RangeMin: 0, RangeMax: 63},
				},
			},
			{
				Name: "Message",
				Type: &ast.Type{
					Kind: "SEQUENCE",
					Fields: []ast.Field{
						{
							Name:     "items",
							Optional: true,
							Type: ast.Type{
								Kind:        "SEQUENCE OF",
								ElementType: &ast.Type{Kind: "REF", Name: "Item"},
								Constraints: &ast.Constraints{SizeMin: 1, SizeMax: 4},
							},
						},
					},
				},
			},
		},
	}
	code, err := GenerateGo(mod)
	if err != nil {
		t.Fatalf("GenerateGo error: %v", err)
	}
	assertContains(t, code, "ItemsPresent bool")
	assertContains(t, code, "Items []Item")
	assertContains(t, code, "runtime.EncodeList(b, v.Items, 1, 4, false")
	assertContains(t, code, "runtime.DecodeList(b, 1, 4, false")
	assertContains(t, code, "(*item).Decode(b)")
	assertNotContains(t, code, "kind=SEQUENCE OF not implemented")
}

func TestGenerateClassRef(t *testing.T) {
	mod := &ast.Module{
		Name: "TestModule",
		Assignments: []ast.Assignment{
			{
				Name: "ProcCode",
				Type: &ast.Type{Kind: "CLASSREF", Name: "NGAP-ELEMENTARY-PROCEDURE.&procedureCode"},
			},
		},
	}
	code, err := GenerateGo(mod)
	if err != nil {
		t.Fatalf("GenerateGo error: %v", err)
	}
	assertContains(t, code, "type ProcCode int64")
	assertContains(t, code, "CLASSREF")
}

func TestGenerateBitStringWithSize(t *testing.T) {
	mod := &ast.Module{
		Name: "TestModule",
		Assignments: []ast.Assignment{
			{
				Name: "Flags",
				Type: &ast.Type{
					Kind:        "BIT STRING",
					Constraints: &ast.Constraints{SizeFixed: 8},
				},
			},
		},
	}
	code, err := GenerateGo(mod)
	if err != nil {
		t.Fatalf("GenerateGo error: %v", err)
	}
	assertContains(t, code, "type Flags runtime.BitString")
	// Should use constrained bitstring encoding
	assertContains(t, code, "8, 8")
}

func TestGenerateExtensibleSequence(t *testing.T) {
	mod := &ast.Module{
		Name: "TestModule",
		Assignments: []ast.Assignment{
			{
				Name: "Msg",
				Type: &ast.Type{
					Kind:           "SEQUENCE",
					Extensible:     true,
					RootFieldCount: 1,
					Fields: []ast.Field{
						{Name: "Id", Type: ast.Type{Kind: "INTEGER"}},
					},
				},
			},
		},
	}
	code, err := GenerateGo(mod)
	if err != nil {
		t.Fatalf("GenerateGo error: %v", err)
	}
	assertContains(t, code, "UnknownExtensionPayloads")
	assertContains(t, code, "UnknownExtensionRaw runtime.BitString")
	assertContains(t, code, "if v.UnknownExtensionRaw.BitLen > 0")
	assertContains(t, code, "v.UnknownExtensionRaw = runtime.BitString{Data: raw, BitLen: int64(extEndBit - extStartBit)}")
}

func TestGenerateRRCReconfigurationNonCriticalExtensionRaw(t *testing.T) {
	mod := &ast.Module{
		Name: "TestModule",
		Assignments: []ast.Assignment{
			{
				Name: "RRCReconfiguration_IEs",
				Type: &ast.Type{
					Kind: "SEQUENCE",
					Fields: []ast.Field{
						{Name: "nonCriticalExtension", Optional: true, Type: ast.Type{Kind: "SEQUENCE"}},
					},
				},
			},
		},
	}
	code, err := GenerateGo(mod)
	if err != nil {
		t.Fatalf("GenerateGo error: %v", err)
	}
	assertContains(t, code, "NonCriticalExtensionRaw runtime.BitString")
	assertContains(t, code, "remainingBits := len(b.Bytes())*8 - b.BitLen()")
	assertContains(t, code, "v.NonCriticalExtensionRaw = runtime.BitString{Data: raw, BitLen: int64(remainingBits)}")
	assertContains(t, code, "for i := int64(0); i < v.NonCriticalExtensionRaw.BitLen; i++ {")
}

func TestGenerateNullField(t *testing.T) {
	mod := &ast.Module{
		Name: "TestModule",
		Assignments: []ast.Assignment{
			{
				Name: "Msg",
				Type: &ast.Type{
					Kind: "SEQUENCE",
					Fields: []ast.Field{
						{Name: "Dummy", Type: ast.Type{Kind: "NULL"}},
					},
				},
			},
		},
	}
	code, err := GenerateGo(mod)
	if err != nil {
		t.Fatalf("GenerateGo error: %v", err)
	}
	assertContains(t, code, "Dummy struct{}")
}

func TestGenerateRefType(t *testing.T) {
	mod := &ast.Module{
		Name: "TestModule",
		Assignments: []ast.Assignment{
			{Name: "UserId", Type: &ast.Type{Kind: "INTEGER", Constraints: &ast.Constraints{RangeMin: 0, RangeMax: 255}}},
			{
				Name: "User",
				Type: &ast.Type{
					Kind: "SEQUENCE",
					Fields: []ast.Field{
						{Name: "Id", Type: ast.Type{Kind: "REF", Name: "UserId"}},
					},
				},
			},
		},
	}
	code, err := GenerateGo(mod)
	if err != nil {
		t.Fatalf("GenerateGo error: %v", err)
	}
	assertContains(t, code, "Id UserId")
}

func TestGenerateExtensibleEnumerated(t *testing.T) {
	mod := &ast.Module{
		Name: "TestModule",
		Assignments: []ast.Assignment{
			{
				Name: "Status",
				Type: &ast.Type{
					Kind:           "ENUMERATED",
					EnumValues:     []string{"active", "suspended", "unknown", "deleted"},
					Extensible:     true,
					RootFieldCount: 2,
				},
			},
		},
	}
	code, err := GenerateGo(mod)
	if err != nil {
		t.Fatalf("GenerateGo error: %v", err)
	}
	assertContains(t, code, "b.EncodeBoolean(false)")
	assertContains(t, code, "b.EncodeConstrainedInt(int64(*v), 0, 1)")
	assertContains(t, code, "b.EncodeBoolean(true)")
	assertContains(t, code, "b.EncodeNormallySmallLength(int64(*v) - 2)")
	assertContains(t, code, "b.DecodeBoolean()")
	assertContains(t, code, "_ns, _err := b.DecodeNormallySmallLength()")
	assertContains(t, code, "*v = Status(2 + _ns)")
	assertContains(t, code, "_ci, _err := b.DecodeConstrainedInt(0, 1)")
	assertContains(t, code, "*v = Status(_ci)")
	// Root values keep their declared index; extension values continue after the root.
	assertContains(t, code, "StatusActive Status = 0")
	assertContains(t, code, "StatusSuspended Status = 1")
	assertContains(t, code, "StatusUnknown Status = 2")
	assertContains(t, code, "StatusDeleted Status = 3")
}

func TestGenerateSemiConstrainedSequenceOf(t *testing.T) {
	mod := &ast.Module{
		Name: "TestModule",
		Assignments: []ast.Assignment{
			{Name: "Payload", Type: &ast.Type{Kind: "INTEGER", Constraints: &ast.Constraints{RangeMin: 0, RangeMax: 255}}},
			{
				Name: "PayloadList",
				Type: &ast.Type{
					Kind:        "SEQUENCE OF",
					Constraints: &ast.Constraints{SizeMin: 1},
					ElementType: &ast.Type{Kind: "REF", Name: "Payload"},
				},
			},
		},
	}
	code, err := GenerateGo(mod)
	if err != nil {
		t.Fatalf("GenerateGo error: %v", err)
	}
	assertContains(t, code, "runtime.EncodeList(b, []Payload(*v), 1, -1, false")
	assertContains(t, code, "runtime.DecodeList(b, 1, -1, false")
}

func TestGenerateConstrainedSequenceOfWithCommentedConstRef(t *testing.T) {
	mod := &ast.Module{
		Name: "TestModule",
		Assignments: []ast.Assignment{
			{Name: "maxEntries", Type: &ast.Type{Kind: "INTEGER"}, Value: "16"},
			{Name: "Payload", Type: &ast.Type{Kind: "INTEGER", Constraints: &ast.Constraints{RangeMin: 0, RangeMax: 255}}},
			{
				Name: "PayloadList",
				Type: &ast.Type{
					Kind: "SEQUENCE OF",
					Constraints: &ast.Constraints{
						SizeMin:    1,
						SizeMaxRef: "maxEntries",
					},
					ElementType: &ast.Type{Kind: "REF", Name: "Payload"},
				},
			},
		},
	}
	code, err := GenerateGo(mod)
	if err != nil {
		t.Fatalf("GenerateGo error: %v", err)
	}
	assertContains(t, code, "const maxEntries int64 = 16")
	assertContains(t, code, "runtime.EncodeList(b, []Payload(*v), 1, maxEntries, false")
	assertContains(t, code, "runtime.DecodeList(b, 1, maxEntries, false")
	assertNotContains(t, code, "EncodeSemiConstrainedInt(int64(len(*v)-1), 0)")
}

func TestGenerateContainingField(t *testing.T) {
	mod := &ast.Module{
		Name: "TestModule",
		Assignments: []ast.Assignment{
			{
				Name: "Inner",
				Type: &ast.Type{
					Kind: ast.KindSequence,
					Fields: []ast.Field{
						{Name: "value", Type: ast.Type{Kind: ast.KindInteger, Constraints: &ast.Constraints{RangeMin: 0, RangeMax: 255}}},
					},
				},
			},
			{
				Name: "Outer",
				Type: &ast.Type{
					Kind: "SEQUENCE",
					Fields: []ast.Field{
						{Name: "payload", Type: ast.Type{Kind: "OCTET STRING", ContainingType: "Inner"}},
					},
				},
			},
		},
	}

	code, err := GenerateGo(mod)
	if err != nil {
		t.Fatalf("GenerateGo error: %v", err)
	}

	// Field type should be *Inner (pointer to contained type), not []byte
	assertContains(t, code, "Payload *Inner")
	assertNotContains(t, code, "Payload []byte")
	// Encode should use CONTAINING pattern: encode inner to payload then embed as OCTET STRING
	assertContains(t, code, "CONTAINING Inner")
	assertContains(t, code, "runtime.NewBitBuffer(b.Codec())")
	assertContains(t, code, "b.EncodeOctetString(_payload.Bytes(), 0, -1)")
	// Decode should decode OCTET STRING then decode inner type
	assertContains(t, code, "b.DecodeOctetString(0, -1)")
	assertContains(t, code, "runtime.NewBitBufferFromBytes(_data, b.Codec())")
	assertContains(t, code, "v.Payload = new(Inner)")
	assertContains(t, code, "v.Payload.Decode(_payload)")
}

func assertContains(t *testing.T, haystack, needle string) {
	t.Helper()
	if !contains(haystack, needle) {
		t.Errorf("expected generated code to contain:\n  %s", needle)
	}
}

func assertNotContains(t *testing.T, haystack, needle string) {
	t.Helper()
	if contains(haystack, needle) {
		t.Errorf("expected generated code not to contain:\n  %s", needle)
	}
}

func contains(s, substr string) bool {
	return len(s) >= len(substr) && search(s, substr)
}

func search(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}

// ── Template Rendering Tests ──
// These tests render templates with sample data and verify output structure.
// They catch both syntax errors AND logical bugs (e.g., missing {{- end}}).

func TestTemplateBitStringExtensibleRendersCorrectly(t *testing.T) {
	data := bitStringData{
		TypeName:     "TransportLayerAddress",
		MinB:         1,
		MaxB:         160,
		IsExtensible: true,
	}
	g := &goGen{}
	result := g.renderBitString(data)
	assertContains(t, result, "EncodeExtensibleBitString")
	assertContains(t, result, "DecodeExtensibleBitString")
	assertContains(t, result, "TransportLayerAddress")
	assertNotContains(t, result, "DecodeBitString(1, 160)")
}

func TestTemplateBitStringFixedRendersCorrectly(t *testing.T) {
	data := bitStringData{
		TypeName: "AMFPointer",
		MinB:     6,
		MaxB:     6,
		IsFixed:  true,
	}
	g := &goGen{}
	result := g.renderBitString(data)
	assertContains(t, result, "EncodeBitString(v.Data, 6, 6, 6)")
	assertContains(t, result, "DecodeBitString(6, 6)")
	assertNotContains(t, result, "EncodeExtensibleBitString")
}

func TestTemplateIntegerConstrainedRendersCorrectly(t *testing.T) {
	data := integerData{
		TypeName:      "Counter",
		Min:           0,
		Max:           255,
		IsConstrained: true,
	}
	g := &goGen{}
	result := g.renderInteger(data)
	assertContains(t, result, "EncodeConstrainedInt")
	assertContains(t, result, "DecodeConstrainedInt")
}

func TestTemplateIntegerExtensibleRendersCorrectly(t *testing.T) {
	data := integerData{
		TypeName:         "FlexInt",
		Min:              1,
		Max:              100,
		IsConstrainedExt: true,
	}
	g := &goGen{}
	result := g.renderInteger(data)
	assertContains(t, result, "EncodeBoolean(true)")
	assertContains(t, result, "EncodeUnconstrainedInt")
}

func TestEnumeratedConstantAvoidsTypeNameCollision(t *testing.T) {
	mod := &ast.Module{
		Name: "TestModule",
		Assignments: []ast.Assignment{
			{Name: "MeasurementPeriodicity", Type: &ast.Type{Kind: "ENUMERATED", EnumValues: []string{"ms120", "extended"}, Extensible: true, RootFieldCount: 1}},
			{Name: "MeasurementPeriodicityExtended", Type: &ast.Type{Kind: "ENUMERATED", EnumValues: []string{"ms160"}}},
		},
	}
	code, err := GenerateGo(mod)
	if err != nil {
		t.Fatal(err)
	}
	assertContains(t, code, "MeasurementPeriodicity_Extended MeasurementPeriodicity = 1")
	assertContains(t, code, "type MeasurementPeriodicityExtended int64")
}

func TestTemplateEnumRendersCorrectly(t *testing.T) {
	data := enumEncodeData{
		TypeName:  "Status",
		RootCount: 4,
		RootMax:   3,
	}
	g := &goGen{}
	result := g.renderEnumEncode(data)
	assertContains(t, result, "EncodeEnumerated(int64(*v), 4)")
}

func TestTemplateOctetStringRendersCorrectly(t *testing.T) {
	data := octetStringData{
		TypeName: "Payload",
		MinSize:  0,
		MaxSize:  -1,
	}
	g := &goGen{}
	result := g.renderOctetString(data)
	assertContains(t, result, "EncodeOctetString")
	assertContains(t, result, "DecodeOctetString")
}
