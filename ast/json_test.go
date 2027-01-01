package ast

import (
	"encoding/json"
	"testing"
)

func TestJSONRoundTrip(t *testing.T) {
	mod := &Module{
		Name: "TestModule",
		Assignments: []Assignment{
			{
				Name: "Count",
				Type: &Type{Kind: "INTEGER", Constraints: &Constraints{RangeMin: 1, RangeMax: 100}},
			},
			{
				Name: "Person",
				Type: &Type{
					Kind: "SEQUENCE",
					Fields: []Field{
						{Name: "name", Type: Type{Kind: "OCTET STRING"}},
						{Name: "age", Type: Type{Kind: "INTEGER"}, Optional: true},
					},
					Extensible: true,
				},
			},
		},
	}

	// Marshal to JSON
	data, err := json.MarshalIndent(mod, "", "  ")
	if err != nil {
		t.Fatalf("marshal error: %v", err)
	}

	// Unmarshal back
	var restored Module
	if err := json.Unmarshal(data, &restored); err != nil {
		t.Fatalf("unmarshal error: %v", err)
	}

	if restored.Name != "TestModule" {
		t.Errorf("expected 'TestModule', got '%s'", restored.Name)
	}
	if len(restored.Assignments) != 2 {
		t.Fatalf("expected 2 assignments, got %d", len(restored.Assignments))
	}

	a0 := restored.Assignments[0]
	if a0.Name != "Count" || a0.Type.Kind != "INTEGER" {
		t.Errorf("assignment 0 corrupted")
	}
	if a0.Type.Constraints.RangeMin != 1 || a0.Type.Constraints.RangeMax != 100 {
		t.Errorf("constraints corrupted")
	}

	a1 := restored.Assignments[1]
	if a1.Type.Fields[1].Optional != true {
		t.Errorf("optional flag corrupted")
	}
	if a1.Type.Extensible != true {
		t.Errorf("extensible flag corrupted")
	}
}
