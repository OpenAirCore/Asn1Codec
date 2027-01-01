package gogen

import (
	"codeup.aliyun.com/radionxt/Asn1Codec/ast"
	"codeup.aliyun.com/radionxt/Asn1Codec/generator/semantic"
	"strings"
)

func (g *goGen) emitSequenceOfEncodeTo(access, goType string, elem *ast.Type, c *ast.Constraints, buf, indent string) {
	min, max, minRef, maxRef := g.sem.SizeRange(c)
	element := strings.TrimPrefix(goType, "[]")
	g.emit("%sif err := runtime.EncodeList(%s, %s, %s, %s, %t, func(b *runtime.BitBuffer, item *%s) error {", indent, buf, access, semantic.ConstValueOrName(min, minRef), semantic.ConstValueOrName(max, maxRef), c != nil && c.SizeExtensible, element)
	if strings.HasPrefix(element, "*") {
		g.emit("%sif *item == nil { return runtime.ErrConstraintViolation }", indent)
	}
	if elem != nil {
		g.emitEncodeFieldValueTo("(*item)", *elem, "b", indent+"    ")
	} else {
		g.emit("%sif err := (*item).Encode(b); err != nil { return err }", indent)
	}
	g.emit("%sreturn nil", indent)
	g.emit("%s}); err != nil { return err }", indent)
}

func (g *goGen) emitSequenceOfDecodeFrom(access, goType string, elem *ast.Type, c *ast.Constraints, buf, indent string) {
	min, max, minRef, maxRef := g.sem.SizeRange(c)
	element := strings.TrimPrefix(goType, "[]")
	g.emit("%s_dataList, _err := runtime.DecodeList(%s, %s, %s, %t, func(b *runtime.BitBuffer, item *%s) error {", indent, buf, semantic.ConstValueOrName(min, minRef), semantic.ConstValueOrName(max, maxRef), c != nil && c.SizeExtensible, element)
	if strings.HasPrefix(element, "*") {
		g.emit("%s*item = new(%s)", indent, strings.TrimPrefix(element, "*"))
	}
	if elem != nil {
		g.emitDecodeFieldValueFrom("(*item)", *elem, "b", indent+"    ")
	} else {
		g.emit("%sif err := (*item).Decode(b); err != nil { return err }", indent)
	}
	g.emit("%sreturn nil", indent)
	g.emit("%s})", indent)
	g.emit("%sif _err != nil { return _err }; %s = _dataList", indent, access)
}
