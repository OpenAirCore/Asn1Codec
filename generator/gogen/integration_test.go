package gogen

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"codeup.aliyun.com/radionxt/Asn1Codec/ast"
	"codeup.aliyun.com/radionxt/Asn1Codec/parser"
)

func TestFullPipeline(t *testing.T) {
	// 1. Parse ASN.1
	input := `TestModule DEFINITIONS ::= BEGIN
    Count ::= INTEGER (1..100)
    Name ::= OCTET STRING (SIZE(1..50))
    Active ::= BOOLEAN
END
`
	mod, err := parser.ParseString(input)
	if err != nil {
		t.Fatalf("parse error: %v", err)
	}

	// 2. Generate Go code
	code, err := GenerateGo(mod)
	if err != nil {
		t.Fatalf("generate error: %v", err)
	}

	// 3. Verify code contains expected types
	assertContains(t, code, "type Count int64")
	assertContains(t, code, "type Name []byte")
	assertContains(t, code, "type Active bool")
	assertContains(t, code, "func (v *Count) Encode")
	assertContains(t, code, "func (v *Count) Decode")
}

func TestParseAndGenerateRoundTrip(t *testing.T) {
	// Parse a module with a few types
	input := `TestModule DEFINITIONS ::= BEGIN
    Id ::= INTEGER (0..255)
    Data ::= OCTET STRING (SIZE(16))
    Priority ::= ENUMERATED { low, medium, high }
    Config ::= SEQUENCE {
        id Id,
        data Data,
        priority Priority
    }
END
`
	mod, err := parser.ParseString(input)
	if err != nil {
		t.Fatalf("parse error: %v", err)
	}

	// Serialize AST to JSON
	jsonStr, err := mod.ToJSON()
	if err != nil {
		t.Fatalf("toJSON error: %v", err)
	}

	// Deserialize back
	restored, err := ast.ReadJSONString(jsonStr)
	if err != nil {
		t.Fatalf("readJSON error: %v", err)
	}

	// Generate from restored AST
	code, err := GenerateGo(restored)
	if err != nil {
		t.Fatalf("generate error: %v", err)
	}

	// Verify
	assertContains(t, code, "type Id int64")
	assertContains(t, code, "type Data []byte")
	assertContains(t, code, "type Priority int64")
	assertContains(t, code, "PriorityLow")
	assertContains(t, code, "PriorityMedium")
	assertContains(t, code, "PriorityHigh")
	assertContains(t, code, "type Config struct {")
	assertContains(t, code, "Id Id")
	assertContains(t, code, "Data Data")
	assertContains(t, code, "Priority Priority")
}

func TestGenerateAndCompile(t *testing.T) {
	// Only run if go is available
	if _, err := exec.LookPath("go"); err != nil {
		t.Skip("go not available")
	}

	// Parse a simple module
	input := `TestModule DEFINITIONS ::= BEGIN
    Value ::= INTEGER (0..255)
    Flag ::= BOOLEAN
    Message ::= SEQUENCE {
        value Value,
        flag Flag
    }
END
`
	mod, err := parser.ParseString(input)
	if err != nil {
		t.Fatalf("parse error: %v", err)
	}

	code, err := GenerateGo(mod)
	if err != nil {
		t.Fatalf("generate error: %v", err)
	}

	// Write to temp dir
	tmpDir := t.TempDir()
	outPath := filepath.Join(tmpDir, "testmodule.go")
	if err := os.WriteFile(outPath, []byte(code), 0644); err != nil {
		t.Fatalf("write error: %v", err)
	}

	if out, err := exec.Command("gofmt", "-w", outPath).CombinedOutput(); err != nil {
		t.Fatalf("gofmt: %v\n%s", err, out)
	}
	root, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	gomod := "module generated\ngo 1.24\nrequire codeup.aliyun.com/radionxt/Asn1Codec v0.0.0\nreplace codeup.aliyun.com/radionxt/Asn1Codec => " + root + "\n"
	if err := os.WriteFile(filepath.Join(tmpDir, "go.mod"), []byte(gomod), 0644); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("go", "test", "-mod=mod", ".")
	cmd.Dir = tmpDir
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("compile generated code: %v\n%s", err, out)
	}

	t.Logf("Generated code written to %s", outPath)
	t.Logf("Generated code:\n%s", code)
}

func TestGenerateEmptyInlineObjectSetByClassShape(t *testing.T) {
	input := `TestModule DEFINITIONS ::= BEGIN
    MY-CLASS ::= CLASS {
        &id INTEGER,
        &Value
    }
    WITH SYNTAX {
        ID &id
        TYPE &Value
    }
    MySet MY-CLASS ::= { ... }
END
`
	mod, err := parser.ParseString(input)
	if err != nil {
		t.Fatalf("parse error: %v", err)
	}

	jsonStr, err := mod.ToJSON()
	if err != nil {
		t.Fatalf("toJSON error: %v", err)
	}
	restored, err := ast.ReadJSONString(jsonStr)
	if err != nil {
		t.Fatalf("readJSON error: %v", err)
	}

	files, err := GenerateGoFilesWithPkg(restored, "testmodule")
	if err != nil {
		t.Fatalf("GenerateGoFilesWithPkg error: %v", err)
	}

	got, ok := files["MySet.go"]
	if !ok {
		t.Fatalf("expected MySet.go in generated files, got keys: %v", keys(files))
	}
	if !strings.Contains(got, "type MySet struct{}") {
		t.Fatalf("expected empty inline IE set struct in MySet.go, got:\n%s", got)
	}
}

func TestGenerateNamedIntegerValueConstantsByReferencedType(t *testing.T) {
	input := `TestModule DEFINITIONS ::= BEGIN
    My-Code ::= INTEGER (0..255)
    My-Ext-ID ::= INTEGER (0..65535)
    customValue My-Code ::= 7
    id-customValue My-Code ::= 8
    anotherValue My-Ext-ID ::= 9
    maxEntries INTEGER ::= 16
END
`
	mod, err := parser.ParseString(input)
	if err != nil {
		t.Fatalf("parse error: %v", err)
	}
	jsonStr, err := mod.ToJSON()
	if err != nil {
		t.Fatalf("toJSON error: %v", err)
	}
	restored, err := ast.ReadJSONString(jsonStr)
	if err != nil {
		t.Fatalf("readJSON error: %v", err)
	}

	files, err := GenerateGoFilesWithPkg(restored, "testmodule")
	if err != nil {
		t.Fatalf("GenerateGoFilesWithPkg error: %v", err)
	}

	myCodeDefs, ok := files["My_Code_Values.go"]
	if !ok {
		t.Fatalf("expected My_Code_Values.go in generated files, got keys: %v", keys(files))
	}
	if !strings.Contains(myCodeDefs, "const MyCode_customValue int64 = 7") {
		t.Fatalf("expected MyCode constant in My_Code_Values.go, got:\n%s", myCodeDefs)
	}
	if !strings.Contains(myCodeDefs, "const MyCode_id_customValue int64 = 8") {
		t.Fatalf("expected full assignment name to be preserved in My_Code_Values.go, got:\n%s", myCodeDefs)
	}
	if strings.Contains(myCodeDefs, "const MyCode_customValue int64 = MyCode_id_customValue") {
		t.Fatalf("did not expect legacy alias export in My_Code_Values.go, got:\n%s", myCodeDefs)
	}

	myExtDefs, ok := files["My_Ext_ID_Values.go"]
	if !ok {
		t.Fatalf("expected My_Ext_ID_Values.go in generated files, got keys: %v", keys(files))
	}
	if !strings.Contains(myExtDefs, "const MyExtID_anotherValue int64 = 9") {
		t.Fatalf("expected MyExtID constant in My_Ext_ID_Values.go, got:\n%s", myExtDefs)
	}

	shared, ok := files["zzz_constants.go"]
	if !ok {
		t.Fatalf("expected zzz_constants.go in generated files, got keys: %v", keys(files))
	}
	if !strings.Contains(shared, "const maxEntries int64 = 16") {
		t.Fatalf("expected regular INTEGER constant in zzz_constants.go, got:\n%s", shared)
	}
	if strings.Contains(shared, "customValue") || strings.Contains(shared, "anotherValue") {
		t.Fatalf("named INTEGER typed values should not be emitted in zzz_constants.go:\n%s", shared)
	}
}

func TestGenerateObjectSetUsesUnifiedConstReferenceNames(t *testing.T) {
	input := `TestModule DEFINITIONS ::= BEGIN
    My-Code ::= INTEGER (0..255)
    MY-CLASS ::= CLASS {
        &id My-Code UNIQUE,
        &Value
    }
    WITH SYNTAX {
        ID &id
        TYPE &Value
    }
    Payload ::= OCTET STRING (SIZE(4))
    id-First My-Code ::= 1
    MySet MY-CLASS ::= {
        { ID id-First TYPE Payload }
    }
END
`
	mod, err := parser.ParseString(input)
	if err != nil {
		t.Fatalf("parse error: %v", err)
	}
	jsonStr, err := mod.ToJSON()
	if err != nil {
		t.Fatalf("toJSON error: %v", err)
	}
	restored, err := ast.ReadJSONString(jsonStr)
	if err != nil {
		t.Fatalf("readJSON error: %v", err)
	}

	files, err := GenerateGoFilesWithPkg(restored, "testmodule")
	if err != nil {
		t.Fatalf("GenerateGoFilesWithPkg error: %v", err)
	}

	myCodeDefs, ok := files["My_Code_Values.go"]
	if !ok {
		t.Fatalf("expected My_Code_Values.go in generated files, got keys: %v", keys(files))
	}
	if !strings.Contains(myCodeDefs, "const MyCode_id_First int64 = 1") {
		t.Fatalf("expected My_Code_Values.go to preserve the referenced assignment name, got:\n%s", myCodeDefs)
	}

	mySet, ok := files["MySet.go"]
	if !ok {
		t.Fatalf("expected MySet.go in generated files, got keys: %v", keys(files))
	}
	if !strings.Contains(mySet, "case MyCode_id_First:") {
		t.Fatalf("expected MySet.go to use the unified constant reference name, got:\n%s", mySet)
	}
}

func TestGenerateInlineObjectSetUsesSyntaxRolesForFieldNames(t *testing.T) {
	input := `TestModule DEFINITIONS ::= BEGIN
    My-Code ::= INTEGER (0..255)
    MY-CLASS ::= CLASS {
        &Code My-Code UNIQUE,
        &Importance Criticality,
        &Payload,
        &Need Presence
    }
    WITH SYNTAX {
        ID &Code
        CRITICALITY &Importance
        TYPE &Payload
        PRESENCE &Need
    }
    Payload ::= OCTET STRING (SIZE(4))
    id-First My-Code ::= 1
    MySet MY-CLASS ::= {
        { ID id-First CRITICALITY reject TYPE Payload PRESENCE mandatory }
    }
END
`
	mod, err := parser.ParseString(input)
	if err != nil {
		t.Fatalf("parse error: %v", err)
	}
	jsonStr, err := mod.ToJSON()
	if err != nil {
		t.Fatalf("toJSON error: %v", err)
	}
	restored, err := ast.ReadJSONString(jsonStr)
	if err != nil {
		t.Fatalf("readJSON error: %v", err)
	}

	files, err := GenerateGoFilesWithPkg(restored, "testmodule")
	if err != nil {
		t.Fatalf("GenerateGoFilesWithPkg error: %v", err)
	}

	mySet, ok := files["MySet.go"]
	if !ok {
		t.Fatalf("expected MySet.go in generated files, got keys: %v", keys(files))
	}
	if !strings.Contains(mySet, "type MySet struct {\n\tCode") || !strings.Contains(mySet, "My_Code") {
		t.Fatalf("expected ID field name/type to come from WITH SYNTAX role, got:\n%s", mySet)
	}
	if !strings.Contains(mySet, "Importance") || !strings.Contains(mySet, "v.Importance.Encode") {
		t.Fatalf("expected criticality field name to come from WITH SYNTAX role, got:\n%s", mySet)
	}
	if !strings.Contains(mySet, "Payload") || !strings.Contains(mySet, "switch v.Payload.Present") {
		t.Fatalf("expected value field name to come from WITH SYNTAX role, got:\n%s", mySet)
	}
}

func TestExtensibleEnumAndSequenceCompileAndRoundTrip(t *testing.T) {
	if _, err := exec.LookPath("go"); err != nil {
		t.Skip("go not available")
	}
	input := `TestModule DEFINITIONS AUTOMATIC TAGS ::= BEGIN
    Status ::= ENUMERATED { active, suspended, ..., unknown }
    Payload ::= OCTET STRING (SIZE(4))
    ExtSequence ::= SEQUENCE {
        id INTEGER (0..255),
        status Status,
        ...,
        extraPayload Payload
    }
END
`
	mod, err := parser.ParseString(input)
	if err != nil {
		t.Fatalf("parse error: %v", err)
	}
	jsonStr, err := mod.ToJSON()
	if err != nil {
		t.Fatalf("toJSON error: %v", err)
	}
	restored, err := ast.ReadJSONString(jsonStr)
	if err != nil {
		t.Fatalf("readJSON error: %v", err)
	}
	files, err := GenerateGoFilesWithPkg(restored, "testmod")
	if err != nil {
		t.Fatalf("GenerateGoFilesWithPkg error: %v", err)
	}

	tmpDir := t.TempDir()

	// Write generated files in a subdirectory so they don't conflict with the harness
	genDir := filepath.Join(tmpDir, "testmod")
	if err := os.MkdirAll(genDir, 0755); err != nil {
		t.Fatalf("mkdir genDir: %v", err)
	}
	for name, content := range files {
		path := filepath.Join(genDir, name)
		if err := os.WriteFile(path, []byte(content), 0644); err != nil {
			t.Fatalf("write %s: %v", name, err)
		}
	}

	// Write go.mod in temp dir
	cwd, _ := os.Getwd()
	// Create a symlink from a clean path to the actual module root to avoid ZWS in go.mod
	cleanLink := filepath.Join(tmpDir, "module_link")
	absDir := filepath.Dir(filepath.Dir(cwd))
	os.Remove(cleanLink)
	os.Symlink(absDir, cleanLink)
	gomod := "module testroot\ngo 1.26.3\nrequire codeup.aliyun.com/radionxt/Asn1Codec v0.0.0\nreplace codeup.aliyun.com/radionxt/Asn1Codec => " + cleanLink + "\n"
	if err := os.WriteFile(filepath.Join(tmpDir, "go.mod"), []byte(gomod), 0644); err != nil {
		t.Fatalf("write go.mod: %v", err)
	}

	t.Logf("Generated %d files: %v", len(files), keys(files))

	// Write test harness
	harness := `package main
import (
    "fmt"
    "testroot/testmod"
    runtime "codeup.aliyun.com/radionxt/Asn1Codec/runtime/goruntime"
    "os"
)
func encodeInt(v int64) []byte {
    b := runtime.NewBitBuffer(runtime.UPER)
    b.EncodeConstrainedInt(v, 0, 255)
    return b.Bytes()
}
func decodeInt(data []byte) (int64, error) {
    b := runtime.NewBitBufferFromBytes(data, runtime.UPER)
    return b.DecodeConstrainedInt(0, 255)
}
func main() {
    // 1) Enumerated round-trip (root value)
    v := testmod.StatusSuspended
    b := runtime.NewBitBuffer(runtime.UPER)
    if err := v.Encode(b); err != nil {
        fmt.Fprintf(os.Stderr, "Status encode: %v\\n", err); os.Exit(1)
    }
    b2 := runtime.NewBitBufferFromBytes(b.Bytes(), runtime.UPER)
    v2 := testmod.Status(0)
    if err := v2.Decode(b2); err != nil {
        fmt.Fprintf(os.Stderr, "Status decode: %v\n", err); os.Exit(1)
    }
    if v2 != testmod.StatusSuspended {
        fmt.Fprintf(os.Stderr, "Status roundtrip: got %d, want %d\\n", v2, testmod.StatusSuspended); os.Exit(1)
    }
    // 1b) Extensible enum extension value round-trip
    ev := testmod.StatusUnknown
    b = runtime.NewBitBuffer(runtime.UPER)
    if err := ev.Encode(b); err != nil {
        fmt.Fprintf(os.Stderr, "Status ext encode: %v\\n", err); os.Exit(1)
    }
    b2 = runtime.NewBitBufferFromBytes(b.Bytes(), runtime.UPER)
    ev2 := testmod.Status(0)
    if err := ev2.Decode(b2); err != nil {
        fmt.Fprintf(os.Stderr, "Status ext decode: %v\n", err); os.Exit(1)
    }
    if ev2 != testmod.StatusUnknown {
        fmt.Fprintf(os.Stderr, "Status ext roundtrip: got %d, want %d\\n", ev2, testmod.StatusUnknown); os.Exit(1)
    }
    // 2) ExtSequence round-trip
    seq := &testmod.ExtSequence{
         Id: 42,
         Status: testmod.Status(0),
         ExtraPayload: []byte{0, 0, 0, 0},
     }
     b = runtime.NewBitBuffer(runtime.UPER)
     if err := seq.Encode(b); err != nil {
        fmt.Fprintf(os.Stderr, "ExtSequence encode: %v\\n", err); os.Exit(1)
    }
    b2 = runtime.NewBitBufferFromBytes(b.Bytes(), runtime.UPER)
    seq2 := &testmod.ExtSequence{}
     if err := seq2.Decode(b2); err != nil {
        fmt.Fprintf(os.Stderr, "ExtSequence decode: %v\n", err); os.Exit(1)
    }
     if seq2.Id != 42 {
         fmt.Fprintf(os.Stderr, "ExtSequence roundtrip: got Id=%d\\n", seq2.Id)
         os.Exit(1)
     }
    fmt.Println("OK")
}
`
	harnessPath := filepath.Join(tmpDir, "main_test_harness.go")
	if err := os.WriteFile(harnessPath, []byte(harness), 0644); err != nil {
		t.Fatalf("write harness: %v", err)
	}

	// Build
	cmd := exec.Command("go", "build", "-o", filepath.Join(tmpDir, "harness"), ".")
	cmd.Dir = tmpDir
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("build failed:\n%s\n%v", string(out), err)
	}

	// Run
	cmd = exec.Command(filepath.Join(tmpDir, "harness"))
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	err = cmd.Run()
	if err != nil {
		t.Fatalf("run failed:\nstdout: %s\nstderr: %s\n%v", stdout.String(), stderr.String(), err)
	}
	if stdout.String() != "OK\n" {
		t.Fatalf("expected OK, got: %s\nstderr: %s", stdout.String(), stderr.String())
	}
}

func keys(m map[string]string) []string {
	var k []string
	for key := range m {
		k = append(k, key)
	}
	return k
}

func TestS1APHandoverExtensionsUseTypedContainer(t *testing.T) {
	data, err := os.ReadFile("../../asn1files/36413-j20.asn1")
	if err != nil {
		t.Fatal(err)
	}
	mod, err := parser.ParseStringMulti(string(data))
	if err != nil {
		t.Fatal(err)
	}
	files, err := GenerateGoFilesWithOptions(mod, Options{PackageName: "s1ap", Encoding: "aper", AllowUnsupported: true})
	if err != nil {
		t.Fatal(err)
	}
	code := files["E_RABToBeSetupItemHOReq.go"]
	assertContains(t, code, "runtime.EncodeList(b, v.IE_Extensions")
	assertContains(t, code, "(*item).Encode(b)")
	if strings.Contains(code, "remainingBits := len(b.Bytes())*8 - b.BitLen()") {
		t.Fatal("typed extensions consume the enclosing message instead of their own container")
	}
}

func TestS1APParameterizedHandoverListsUseConcreteTypesAndBounds(t *testing.T) {
	data, err := os.ReadFile("../../asn1files/36413-j20.asn1")
	if err != nil {
		t.Fatal(err)
	}
	mod, err := parser.ParseStringMulti(string(data))
	if err != nil {
		t.Fatal(err)
	}
	files, err := GenerateGoFilesWithOptions(mod, Options{PackageName: "s1ap", Encoding: "aper", AllowUnsupported: true})
	if err != nil {
		t.Fatal(err)
	}
	for name, element := range map[string]string{
		"E_RABToBeSetupListHOReq":          "E_RABToBeSetupItemHOReqIEs",
		"E_RABAdmittedList":                "E_RABAdmittedItemIEs",
		"E_RABSubjecttoDataForwardingList": "E_RABDataForwardingItemIEs",
		"E_RABToBeSwitchedDLList":          "E_RABToBeSwitchedDLItemIEs",
	} {
		code := files[name+".go"]
		assertContains(t, code, "type "+name+" []"+element)
		assertContains(t, code, "runtime.EncodeList(b, []"+element+"(*v), 1, maxnoofE_RABs, false")
		assertContains(t, code, "runtime.DecodeList(b, 1, maxnoofE_RABs, false")
	}
}
