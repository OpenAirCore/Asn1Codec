package gogen

import (
	"strings"
	"testing"

	"codeup.aliyun.com/radionxt/Asn1Codec/parser"
)

func TestGenerateErrorContext(t *testing.T) {
	mod, err := parser.ParseString(`Errors DEFINITIONS ::= BEGIN
Message ::= SEQUENCE { count INTEGER (0..2), data OCTET STRING (SIZE(3)) }
END`)
	if err != nil {
		t.Fatal(err)
	}
	single, err := GenerateGo(mod)
	if err != nil {
		t.Fatal(err)
	}
	files, err := GenerateGoFiles(mod)
	if err != nil {
		t.Fatal(err)
	}
	for name, src := range map[string]string{"single": single, "files": files["Message.go"]} {
		for _, want := range []string{"runtime.WrapCodecError", `"Message.Count"`, `"Message.Data"`, `"encode"`, `"decode"`} {
			if !strings.Contains(src, want) {
				t.Errorf("%s missing %s", name, want)
			}
		}
	}
}

func TestGeneratedInlineErrorContext(t *testing.T) {
	runGeneratedTest(t, `Errors DEFINITIONS ::= BEGIN
Message ::= SEQUENCE { count INTEGER (0..2), data OCTET STRING (SIZE(3)) }
END`, `package sample
import ("testing"; "errors"; "strings"; runtime "codeup.aliyun.com/radionxt/Asn1Codec/runtime/goruntime")
func TestContext(t *testing.T) {
 for _, codec := range []runtime.Codec{runtime.APER, runtime.UPER} {
  v := Message{Count: 3, Data: []byte{1,2,3}}
  err := v.Encode(runtime.NewBitBuffer(codec))
  if !errors.Is(err, runtime.ErrConstraintViolation) || !strings.Contains(err.Error(), "Message.Count") { t.Fatal(err) }
  v.Count = 0; v.Data = nil
  err = v.Encode(runtime.NewBitBuffer(codec))
  if !errors.Is(err, runtime.ErrConstraintViolation) || !strings.Contains(err.Error(), "Message.Data") { t.Fatal(err) }
  err = v.Decode(runtime.NewBitBufferFromBytes([]byte{0xc0}, codec))
  if !errors.Is(err, runtime.ErrConstraintViolation) || !strings.Contains(err.Error(), "Message.Count") { t.Fatal(err) }
 }
}`)
}
