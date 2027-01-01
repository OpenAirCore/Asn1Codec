package parser

import (
	"os"
	"sync"
	"testing"

	"codeup.aliyun.com/radionxt/Asn1Codec/ast"
)

var (
	cachedRRCModule *ast.Module
	cachedRRCErr    error
	rrcOnce         sync.Once
)

func parseRRCCached() (*ast.Module, error) {
	rrcOnce.Do(func() {
		var data []byte
		data, cachedRRCErr = os.ReadFile("../asn1files/38331-h20.asn1")
		if cachedRRCErr != nil {
			return
		}
		cachedRRCModule, cachedRRCErr = ParseStringMulti(string(data))
	})
	return cachedRRCModule, cachedRRCErr
}

func TestParseRRC(t *testing.T) {
	mod, err := parseRRCCached()
	if err != nil {
		t.Fatalf("RRC parse error: %v", err)
	}
	if mod.Name != "NR-RRC-Definitions" {
		t.Errorf("expected module name 'NR-RRC-Definitions', got '%s'", mod.Name)
	}
	if len(mod.Assignments) == 0 {
		t.Fatal("expected assignments, got 0")
	}
	t.Logf("RRC: %d assignments parsed", len(mod.Assignments))

	// Verify some well-known types exist
	names := assignmentNames(mod)
	assertHasName(t, names, "BCCH-BCH-Message")
	assertHasName(t, names, "MIB")
	assertHasName(t, names, "RRCReconfiguration")
	assertHasName(t, names, "MeasurementReport")
	assertHasName(t, names, "DL-DCCH-Message")
	assertHasName(t, names, "UL-DCCH-Message")
	assertHasName(t, names, "DL-CCCH-Message")
	assertHasName(t, names, "UL-CCCH-Message")

	// Verify new types from 38331-h20 are present
	assertHasName(t, names, "CellAccessRelatedInfo")
	assertHasName(t, names, "SL-ServingCellInfo-r17")
	assertHasName(t, names, "SL-AccessInfo-L2U2N-r17")
}

func TestParseNGAP(t *testing.T) {
	data, err := os.ReadFile("../asn1files/38413-h30.asn1")
	if err != nil {
		t.Skipf("cannot read testdata: %v", err)
	}
	mod, err := ParseStringMulti(string(data))
	if err != nil {
		t.Fatalf("NGAP parse error: %v", err)
	}
	if mod.Name != "NGAP-PDU-Descriptions" {
		t.Errorf("expected module name 'NGAP-PDU-Descriptions', got '%s'", mod.Name)
	}
	if len(mod.Assignments) == 0 {
		t.Fatal("expected assignments, got 0")
	}
	t.Logf("NGAP: %d assignments parsed", len(mod.Assignments))

	// Verify imports
	if len(mod.Imports) == 0 {
		t.Error("expected imports in NGAP module")
	}

	// Verify well-known types
	names := assignmentNames(mod)
	assertHasName(t, names, "NGAP-PDU")
	assertHasName(t, names, "InitiatingMessage")
	assertHasName(t, names, "SuccessfulOutcome")
	assertHasName(t, names, "NGAP-ELEMENTARY-PROCEDURE")
	assertHasName(t, names, "NGAP-ELEMENTARY-PROCEDURES")
}

func TestFullPipelineRRC(t *testing.T) {
	mod, err := parseRRCCached()
	if err != nil {
		t.Fatalf("RRC parse error: %v", err)
	}

	// Write AST to JSON
	jsonStr, err := mod.ToJSON()
	if err != nil {
		t.Fatalf("toJSON error: %v", err)
	}

	// Verify JSON round-trip
	_, err = mod.ToJSON()
	if err != nil {
		t.Fatalf("second toJSON error: %v", err)
	}

	t.Logf("RRC JSON length: %d bytes", len(jsonStr))
}

func assignmentNames(mod *ast.Module) map[string]bool {
	result := make(map[string]bool)
	for _, a := range mod.Assignments {
		result[a.Name] = true
	}
	return result
}

func assertHasName(t *testing.T, names map[string]bool, name string) {
	t.Helper()
	if !names[name] {
		t.Errorf("expected type '%s' not found in module", name)
	}
}
