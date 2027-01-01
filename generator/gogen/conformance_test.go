package gogen

import (
	"codeup.aliyun.com/radionxt/Asn1Codec/parser"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestExtensionReferenceVectors(t *testing.T) {
	source := `Review DEFINITIONS AUTOMATIC TAGS ::= BEGIN
 Flat ::= SEQUENCE { root BOOLEAN, ..., added BOOLEAN OPTIONAL }
 Grouped ::= SEQUENCE { root BOOLEAN, ..., [[ added BOOLEAN OPTIONAL ]] }
 Inline ::= SEQUENCE { value INTEGER (0..3, ...), tail BOOLEAN }
 NamedInt ::= INTEGER (0..3, ...)
 Named ::= SEQUENCE { value NamedInt, tail BOOLEAN }
 ExtOctets ::= OCTET STRING (SIZE(1..2, ...))
 BitsList ::= SEQUENCE OF BOOLEAN
 END`
	runGeneratedTest(t, source, `package sample
import ("testing";"fmt";runtime "codeup.aliyun.com/radionxt/Asn1Codec/runtime/goruntime")
func TestVectors(t *testing.T){
 for _,c:=range []runtime.Codec{runtime.UPER,runtime.APER}{
  flat:=Flat{Root:true,AddedPresent:true,Added:true};group:=Grouped{Root:true,AddedPresent:true,Added:true}
  for _,tc:=range []struct{v interface{Encode(*runtime.BitBuffer)error};want string}{{&flat,map[bool]string{true:"c0406000",false:"c0400180"}[c==runtime.UPER]},{&group,map[bool]string{true:"c0407000",false:"c04001c0"}[c==runtime.UPER]}}{
   b:=runtime.NewBitBuffer(c);if e:=tc.v.Encode(b);e!=nil {t.Fatal(e)};if got:=fmt.Sprintf("%x",b.Bytes());got!=tc.want {t.Fatalf("%s got %s want %s",c.Name(),got,tc.want)}
  }
  for _,n:=range []int64{1,4}{a:=Inline{Value:n,Tail:true};v:=Named{Value:NamedInt(n),Tail:true};b:=runtime.NewBitBuffer(c);d:=runtime.NewBitBuffer(c);if e:=a.Encode(b);e!=nil {t.Fatal(e)};if e:=v.Encode(d);e!=nil {t.Fatal(e)};if fmt.Sprintf("%x",b.Bytes())!=fmt.Sprintf("%x",d.Bytes()){t.Fatal("inline differs")}}
  o:=ExtOctets{0x11};b:=runtime.NewBitBuffer(c);if e:=o.Encode(b);e!=nil {t.Fatal(e)};want:="0440";if c==runtime.APER {want="0011"};if fmt.Sprintf("%x",b.Bytes())!=want {t.Fatalf("octets %x want %s",b.Bytes(),want)}
  for _,n:=range []int{0,127,128,16383,16384,16385,65536}{v:=make(BitsList,n);b:=runtime.NewBitBuffer(c);if e:=v.Encode(b);e!=nil {t.Fatal(e)};var w BitsList;if e:=w.Decode(runtime.NewBitBufferFromBytes(b.Bytes(),c));e!=nil {t.Fatal(e)};if len(w)!=n {t.Fatalf("list %d/%d",len(w),n)}}
 }
}`)
}

func TestContainingEditsAndErrorVisibility(t *testing.T) {
	runGeneratedTest(t, `M DEFINITIONS ::= BEGIN
 Inner ::= SEQUENCE { count INTEGER (0..255) }
 Outer ::= SEQUENCE { payload OCTET STRING (CONTAINING Inner) }
 END`, `package sample
 import("testing";runtime "codeup.aliyun.com/radionxt/Asn1Codec/runtime/goruntime")
 func TestEdit(t *testing.T){
 v:=Outer{Payload:&Inner{Count:1}};b:=runtime.NewBitBuffer(runtime.UPER);if e:=v.Encode(b);e!=nil{t.Fatal(e)}
 var d Outer;if e:=d.Decode(runtime.NewBitBufferFromBytes(b.Bytes(),runtime.UPER));e!=nil{t.Fatal(e)}
 d.Payload.Count=2;b=runtime.NewBitBuffer(runtime.UPER);if e:=d.Encode(b);e!=nil{t.Fatal(e)}
 var edited Outer;if e:=edited.Decode(runtime.NewBitBufferFromBytes(b.Bytes(),runtime.UPER));e!=nil{t.Fatal(e)};if edited.Payload.Count!=2{t.Fatal("raw overwrote edit")}
 if e:=v.SetPayloadRaw([]byte{});e!=nil{t.Fatal(e)};b=runtime.NewBitBuffer(runtime.UPER);if e:=v.Encode(b);e!=nil{t.Fatal(e)}
 if e:=d.Decode(runtime.NewBitBufferFromBytes(b.Bytes(),runtime.UPER));e!=nil{t.Fatal(e)};if d.Payload!=nil||d.PayloadDecodeError()==nil{t.Fatal("inner decode failure hidden")}
 }`)
}

func runGeneratedTest(t *testing.T, source, harness string) {
	t.Helper()
	m, e := parser.ParseString(source)
	if e != nil {
		t.Fatal(e)
	}
	files, e := GenerateGoFilesWithPkg(m, "sample")
	if e != nil {
		t.Fatal(e)
	}
	dir := t.TempDir()
	for name, src := range files {
		if e := os.WriteFile(filepath.Join(dir, name), []byte(src), 0644); e != nil {
			t.Fatal(e)
		}
	}
	root, e := filepath.Abs("../..")
	if e != nil {
		t.Fatal(e)
	}
	mod := "module sample\ngo 1.24\nrequire codeup.aliyun.com/radionxt/Asn1Codec v0.0.0\nreplace codeup.aliyun.com/radionxt/Asn1Codec => " + root + "\n"
	if e := os.WriteFile(filepath.Join(dir, "go.mod"), []byte(mod), 0644); e != nil {
		t.Fatal(e)
	}
	if e := os.WriteFile(filepath.Join(dir, "conformance_test.go"), []byte(harness), 0644); e != nil {
		t.Fatal(e)
	}
	cmd := exec.Command("go", "test", "-mod=mod", "-v", ".")
	cmd.Dir = dir
	if out, e := cmd.CombinedOutput(); e != nil {
		t.Fatalf("generated tests: %v\n%s", e, out)
	}
}
