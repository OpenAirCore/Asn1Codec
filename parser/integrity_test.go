package parser

import "testing"

func TestMultiRejectsNonASN1(t *testing.T) {
	for _, input := range []string{"", "not ASN.1", "M DEFINITIONS ::= BEGIN\nA ::= BOOLEAN"} {
		if _, e := ParseStringMulti(input); e == nil {
			t.Fatalf("accepted %q", input)
		}
	}
}
