package gogen

import (
	"github.com/OpenAirCore/Asn1Codec/ast"
)

func (g *goGen) goType(t ast.Type) string {
	return g.ensureSem().TypeName(t)
}
