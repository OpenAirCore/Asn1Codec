package goruntime

import (
	"encoding/json"
	"testing"
)

func TestBitStringMarshalJSON(t *testing.T) {
	// Zero value marshals to null (so struct fields with omitzero
	// disappear entirely instead of emitting {"Data":..,"BitLen":0}).
	b, err := json.Marshal(BitString{})
	if err != nil {
		t.Fatal(err)
	}
	if string(b) != "null" {
		t.Errorf("zero BitString: expected null, got %s", b)
	}

	// Non-zero keeps the legacy object shape: base64 Data + BitLen.
	bs := BitString{Data: []byte{0x1d, 0x56, 0xb0, 0x10}, BitLen: 28}
	b, err = json.Marshal(bs)
	if err != nil {
		t.Fatal(err)
	}
	want := `{"Data":"HVawEA==","BitLen":28}`
	if string(b) != want {
		t.Errorf("non-zero BitString: expected %s, got %s", want, b)
	}
}

func TestOmitzeroStructField(t *testing.T) {
	// A struct field of value type BitString is omitted when zero if the
	// tag carries omitzero (the whole point of the generated-code change).
	type holder struct {
		Present BitString `json:",omitzero"`
		Absent  BitString `json:",omitzero"`
		Full    BitString `json:",omitzero"`
	}
	h := holder{Absent: BitString{}, Full: BitString{Data: []byte{1}, BitLen: 8}}
	b, err := json.Marshal(h)
	if err != nil {
		t.Fatal(err)
	}
	want := `{"Full":{"Data":"AQ==","BitLen":8}}`
	if string(b) != want {
		t.Errorf("expected %s, got %s", want, b)
	}
}
