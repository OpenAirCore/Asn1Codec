package ziggen

import (
	"strings"
	"testing"

	"github.com/OpenAirCore/Asn1Codec/ast"
)

func TestGenerateZigSimpleTypes(t *testing.T) {
	mod := &ast.Module{
		Name: "TestModule",
		Assignments: []ast.Assignment{
			{Name: "Count", Type: &ast.Type{Kind: ast.KindInteger, Constraints: &ast.Constraints{RangeMin: 0, RangeMax: 255}}},
			{Name: "Active", Type: &ast.Type{Kind: ast.KindBoolean}},
			{Name: "Empty", Type: &ast.Type{Kind: ast.KindNull}},
			{Name: "maxN", Type: &ast.Type{Kind: ast.KindInteger}, Value: "10"},
		},
	}
	files, caps, err := GenerateZigFilesWithOptionsAndCapabilities(mod, Options{PackageName: "testmod", Encoding: "uper"})
	if err != nil {
		t.Fatalf("GenerateZigFilesWithOptionsAndCapabilities error: %v", err)
	}
	assertContains(t, files["root.zig"], "pub const default_encoding: runtime.Encoding = .uper")
	assertContains(t, files["root.zig"], "pub const Count = _m0.Count")
	assertContains(t, files["_internal.zig"], "pub const encode_Count = _m0.encodeImpl")
	assertContains(t, files["root.zig"], "pub const maxN = @import(\"zzz_constants.zig\").maxN")
	assertContains(t, files["root.zig"], "pub const codec = @import(\"codec.zig\");")
	assertContains(t, files["codec.zig"], "pub const encodeCount = _internal.encode_Count;")
	assertContains(t, files["codec.zig"], "pub const decodeCount = _internal.decode_Count;")
	assertContains(t, files["codec.zig"], "pub const Count = _simple.Count;")
	assertContains(t, files["simple_codec.zig"], "pub const Count = struct {")
	assertContains(t, files["simple_codec.zig"], "pub fn encodeAlloc(value: *const root.Count")
	assertContains(t, files["Count.zig"], "pub const Count = i64;")
	assertContains(t, files["Count.zig"], "try b.encodeConstrainedInt(v.*, 0, 255);")
	assertContains(t, files["Active.zig"], "pub const Active = bool;")
	assertContains(t, files["Empty.zig"], "pub const Empty = void;")
	assertContains(t, files["zzz_constants.zig"], "pub const maxN: i64 = 10;")
	if len(caps) != 0 {
		t.Fatalf("unexpected capabilities: %v", caps)
	}
}

func TestGenerateZigAvoidsCaseInsensitiveFileCollision(t *testing.T) {
	mod := &ast.Module{
		Name: "TestModule",
		Assignments: []ast.Assignment{
			{Name: "QoSFLowsToBeForwarded-Item", Type: &ast.Type{Kind: ast.KindInteger}},
			{Name: "QoSFlowsToBeForwarded-Item", Type: &ast.Type{Kind: ast.KindInteger}},
		},
	}
	files, _, err := GenerateZigFilesWithOptionsAndCapabilities(mod, Options{PackageName: "xnap", Encoding: "aper"})
	if err != nil {
		t.Fatalf("GenerateZigFilesWithOptionsAndCapabilities error: %v", err)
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

func TestGenerateZigUnsupportedNoAllowFails(t *testing.T) {
	mod := &ast.Module{
		Name: "TestModule",
		Assignments: []ast.Assignment{
			{Name: "OID", Type: &ast.Type{Kind: ast.KindObjectIdentifier}},
		},
	}
	if _, err := GenerateZigFilesWithOptions(mod, Options{Encoding: "uper"}); err == nil {
		t.Fatal("expected unsupported construct error")
	}
	files, caps, err := GenerateZigFilesWithOptionsAndCapabilities(mod, Options{Encoding: "uper", AllowUnsupported: true})
	if err != nil {
		t.Fatalf("AllowUnsupported error: %v", err)
	}
	assertContains(t, files["OID.zig"], "error.Unsupported")
	msgs := caps["OID.zig"]
	if len(msgs) == 0 {
		t.Fatalf("expected capability entry for OID.zig, got %v", caps)
	}
}

func TestGenerateZigRejectsInvalidEncoding(t *testing.T) {
	mod := &ast.Module{Name: "TestModule"}
	if _, err := GenerateZigFilesWithOptions(mod, Options{Encoding: "xer"}); err == nil {
		t.Fatal("expected invalid encoding error")
	}
}

func TestGenerateZigEnumAndHighLevelMethods(t *testing.T) {
	mod := &ast.Module{
		Name: "TestModule",
		Assignments: []ast.Assignment{
			{Name: "Color", Type: &ast.Type{Kind: ast.KindEnumerated, EnumValues: []string{"red", "green"}}},
			{Name: "Msg", Type: &ast.Type{Kind: ast.KindSequence, Fields: []ast.Field{
				{Name: "color", Type: ast.Type{Kind: ast.KindRef, Name: "Color"}},
			}}},
		},
	}
	files, _, err := GenerateZigFilesWithOptionsAndCapabilities(mod, Options{PackageName: "testmod", Encoding: "uper"})
	if err != nil {
		t.Fatalf("GenerateZigFilesWithOptionsAndCapabilities error: %v", err)
	}
	assertContains(t, files["Color.zig"], "pub const Color = enum(i64) {")
	assertContains(t, files["Color.zig"], "red = 0,")
	assertContains(t, files["zzz_constants.zig"], "pub const ColorRed: @import(\"Color.zig\").Color = .red;")
	assertContains(t, files["Msg.zig"], "pub fn encodeInto(")
	assertContains(t, files["Msg.zig"], "pub fn decodeWithArena(")
	assertContains(t, files["Msg.zig"], "pub fn decodeWithAllocator(")
	assertContains(t, files["Msg.zig"], "pub fn decodeInto(")
}

func assertContains(t *testing.T, haystack, needle string) {
	t.Helper()
	if !strings.Contains(haystack, needle) {
		t.Fatalf("expected output to contain %q, got:\n%s", needle, haystack)
	}
}

func assertNotContains(t *testing.T, haystack, needle string) {
	t.Helper()
	if strings.Contains(haystack, needle) {
		t.Fatalf("expected output not to contain %q, got:\n%s", needle, haystack)
	}
}
