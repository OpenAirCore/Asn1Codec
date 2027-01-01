package gogen

import (
	"codeup.aliyun.com/radionxt/Asn1Codec/parser"
	"strings"
	"testing"
)

func TestFileReentryPreservesConstants(t *testing.T) {
	m, e := parser.ParseString("M DEFINITIONS ::= BEGIN\nOne ::= INTEGER (0..15)\nTwo ::= INTEGER (0..15)\na One ::= 1\nb Two ::= 2\nc One ::= 3\nEND")
	if e != nil {
		t.Fatal(e)
	}
	f, e := GenerateGoFiles(m)
	if e != nil {
		t.Fatal(e)
	}
	for _, s := range []string{"const One_a int64 = 1", "const One_c int64 = 3"} {
		if !strings.Contains(f["One_Values.go"], s) {
			t.Fatalf("lost %s: %s", s, f["One_Values.go"])
		}
	}
}

func TestGenerationDoesNotMutateAST(t *testing.T) {
	m, e := parser.ParseString("M DEFINITIONS ::= BEGIN\nMy-ID ::= INTEGER (0..15)\nOther ::= My-ID\nEND")
	if e != nil {
		t.Fatal(e)
	}
	before, _ := m.ToJSON()
	_, e = GenerateGoFiles(m)
	if e != nil {
		t.Fatal(e)
	}
	after, _ := m.ToJSON()
	if before != after {
		t.Fatal("generator changed caller AST")
	}
}

func TestUnsupportedFailsClosed(t *testing.T) {
	m, e := parser.ParseString("M DEFINITIONS ::= BEGIN\nX ::= OBJECT IDENTIFIER\nEND")
	if e != nil {
		t.Fatal(e)
	}
	if _, e := GenerateGoFiles(m); e == nil {
		t.Fatal("unsupported type accepted")
	}
}

func TestAnonymousChoiceListCompiles(t *testing.T) {
	runGeneratedTest(t, `M DEFINITIONS ::= BEGIN
 Items ::= SEQUENCE (SIZE(1..3)) OF CHOICE { a INTEGER (0..3), b BOOLEAN }
 END`, `package sample
 import("testing";runtime "codeup.aliyun.com/radionxt/Asn1Codec/runtime/goruntime")
 func TestList(t *testing.T){n:=int64(2);v:=Items{{Present:Items_ItemPresentA,A:&n}};b:=runtime.NewBitBuffer(runtime.UPER);if e:=v.Encode(b);e!=nil{t.Fatal(e)};var w Items;if e:=w.Decode(runtime.NewBitBufferFromBytes(b.Bytes(),runtime.UPER));e!=nil{t.Fatal(e)};if len(w)!=1||w[0].A==nil||*w[0].A!=2{t.Fatal(w)}}`)
}
