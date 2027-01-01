package gogen

import (
	"codeup.aliyun.com/radionxt/Asn1Codec/ast"
	"codeup.aliyun.com/radionxt/Asn1Codec/generator/semantic"
)

func (g *goGen) emitValueChoice(choiceName string, types []string) {
	types = g.sem.FilterValueChoiceTypes(types)
	if len(types) == 0 {
		return
	}
	var fields []valueChoiceFieldData
	for _, t := range types {
		goName := semantic.IEFieldName(t)
		goTypeName := semantic.ResolveTypeName(t)
		field := valueChoiceFieldData{
			GoName:     goName,
			GoTypeName: goTypeName,
			IsBytes:    goTypeName == "[]byte",
		}
		if typ, ok := g.sem.InlineValueTypes[t]; ok && typ.Kind == ast.KindInteger {
			field.IsInteger = true
			field.IntegerEncode = g.captureEmit(func() {
				g.emitEncodeFieldValueTo("(*v."+goName+")", typ, "b", "            ")
			})
			field.IntegerDecode = g.captureEmit(func() {
				g.emitDecodeFieldValueFrom("(*v."+goName+")", typ, "b", "        ")
			})
		}
		fields = append(fields, field)
	}
	g.emitTemplate(g.renderValueChoice(valueChoiceData{
		ChoiceName: choiceName,
		N:          len(types),
		Fields:     fields,
	}))
}
