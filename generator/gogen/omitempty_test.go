package gogen

import (
	"regexp"
	"strings"
	"testing"
)

func TestAddOmitEmptyTagsStructFields(t *testing.T) {
	src := `package x

type A struct {
	Present APresent
	Name    int64
	Opt     *int
	Slice   []*B
	inner   bool
}

type APresent int

const (
	APresentNothing APresent = iota
	APresentOne     APresent
)

func (v *A) Encode() {
	x := 1
	_ = x
}
`
	out := addOmitEmptyTags(src)
	for _, want := range []string{
		`Present APresent` + " `json:\",omitempty\"`",
		`Name    int64` + " `json:\",omitempty\"`",
		`Opt     *int` + " `json:\",omitempty\"`",
		`Slice   []*B` + " `json:\",omitempty\"`",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("missing omitempty tag on field %q\nout:\n%s", want, out)
		}
	}
	// unexported field, const block and function body must stay untouched
	if got := regexp.MustCompile(`(?m)^\tinner[^\n]*$`).FindString(out); strings.Contains(got, "json:") {
		t.Errorf("unexported field got a tag: %q", got)
	}
	if got := regexp.MustCompile(`(?m)^\tAPresent[^\n]*$`).FindAllString(out, -1); len(got) != 0 {
		for _, g := range got {
			if strings.Contains(g, "json:") {
				t.Errorf("const block line got a tag: %q", g)
			}
		}
	}
	if got := regexp.MustCompile(`(?m)^\tx := 1[^\n]*$`).FindString(out); strings.Contains(got, "json:") {
		t.Errorf("function body line got a tag: %q", got)
	}
}

func TestAddOmitEmptyTagsIdempotent(t *testing.T) {
	src := "package x\n\ntype S struct {\n\tA int64\n}\n"
	once := addOmitEmptyTags(src)
	if twice := addOmitEmptyTags(once); twice != once {
		t.Errorf("not idempotent:\nonce:\n%s\ntwice:\n%s", once, twice)
	}
}

func TestAddOmitEmptyTagsBitStringField(t *testing.T) {
	// Value-type runtime.BitString fields need omitzero (omitempty can
	// never drop a struct value).
	src := "package x\n\ntype S struct {\n\tRaw runtime.BitString\n\tN   int64\n}\n"
	out := addOmitEmptyTags(src)
	if !strings.Contains(out, "Raw runtime.BitString `json:\",omitzero\"`") {
		t.Errorf("BitString field should get omitzero tag:\n%s", out)
	}
	if !strings.Contains(out, "N   int64 `json:\",omitempty\"`") {
		t.Errorf("plain field should keep omitempty tag:\n%s", out)
	}
}
