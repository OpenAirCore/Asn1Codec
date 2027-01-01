package gogen

import (
	"codeup.aliyun.com/radionxt/Asn1Codec/ast"
)

func (g *goGen) goType(t ast.Type) string {
	return g.ensureSem().TypeName(t)
}
