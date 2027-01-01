package gogen

import (
	"codeup.aliyun.com/radionxt/Asn1Codec/ast"
	"codeup.aliyun.com/radionxt/Asn1Codec/generator/semantic"
	"strings"
)

func (g *goGen) emitSequenceValidator(a ast.Assignment) {
	g.emit("// Validate checks IE identities, duplicates and mandatory presence separately from wire decoding.")
	g.emit("func (v *%s) Validate() error {", a.Name)
	g.emit("if v == nil { return runtime.ErrConstraintViolation }")
	for _, f := range a.Type.Fields {
		if !g.sem.IsTableConstrainedContainer(f.Type) {
			continue
		}
		set := g.sem.FindAssignment(semantic.ExtractIESetName(f.Type.TableConstraint))
		if set == nil || set.ObjectSet == nil || len(set.ObjectSet.Values) == 0 {
			continue
		}
		name := semantic.ToGoExportedName(f.Name)
		layout := g.sem.ResolveIESetFieldLayout(semantic.SanitizeGoIdent(set.ObjectSet.Class), g.sem.BuildSyntaxMap(g.sem.FindAssignment(set.ObjectSet.Class).ObjectClass))
		entries, _, _ := g.sem.CollectIESetEntries(set.ObjectSet.Values, layout)
		if len(entries) == 0 {
			continue
		}
		if f.Optional {
			g.emit("if v.%s != nil {", name)
		}
		g.emit("{")
		g.emit("seen := make(map[int64]bool)")
		g.emit("for i := range v.%s {", name)
		goType, _ := g.sem.ContainerFieldTypeName(f, a.Name)
		if strings.HasPrefix(goType, "[]*") {
			g.emit("if v.%s[i] == nil { return runtime.ErrConstraintViolation }", name)
		}
		g.emit("id := int64(v.%s[i].%s); if seen[id] { return runtime.ErrConstraintViolation }; seen[id] = true", name, layout.IDFieldName)
		g.emit("if err := v.%s[i].Validate(); err != nil { return err }", name)
		g.emit("}")
		for _, entry := range entries {
			if strings.EqualFold(entry.Presence, "mandatory") {
				g.emit("if !seen[%s] { return runtime.ErrConstraintViolation }", g.sem.IDRefToConstName(layout.IDFieldType, entry.ID))
			}
		}
		g.emit("}")
		if f.Optional {
			g.emit("}")
		}
	}
	g.emit("return nil")
	g.emit("}")
}

func (g *goGen) emitIEValidator(varName, choiceName string, layout semantic.IESetFieldLayout, entries []semantic.IESetEntry, values map[string]ast.ObjectSetFieldValue) {
	g.emit("func (v *%s) Validate() error {", varName)
	g.emit("if v == nil { return runtime.ErrConstraintViolation }")
	g.emit("switch int64(v.%s) {", layout.IDFieldName)
	seen := map[string]bool{}
	for _, e := range entries {
		id := g.sem.IDRefToConstName(layout.IDFieldType, e.ID)
		if seen[id] {
			continue
		}
		seen[id] = true
		field := semantic.ObjectSetFieldGoName(values[e.Value])
		g.emit("case %s:", id)
		g.emit("if v.%s.Present != %sPresent%s || v.%s.%s == nil { return runtime.ErrConstraintViolation }", layout.ValueFieldName, choiceName, field, layout.ValueFieldName, field)
		if e.Criticality != "" {
			g.emit("if v.%s != %s { return runtime.ErrConstraintViolation }", layout.CritFieldName, semantic.MapCriticality(e.Criticality))
		}
		g.emit("return runtime.Validate(v.%s.%s)", layout.ValueFieldName, field)
	}
	g.emit("default:")
	g.emit("if v.UnknownValue == nil { return runtime.ErrConstraintViolation }; return nil")
	g.emit("}")
	g.emit("}")
}
