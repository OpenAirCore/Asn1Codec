package gogen

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"sort"
	"strconv"
	"strings"
)

// Add context at error returns, not on the successful path or via deferred
// callbacks. Working on Go syntax also covers inline fields and extension code.
func addCodecErrorContext(src string) (string, error) {
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "", src, parser.ParseComments)
	if err != nil {
		return "", err
	}
	type edit struct {
		start, end int
		text       string
	}
	var edits []edit
	structs := make(map[string]*ast.StructType)
	for _, decl := range file.Decls {
		if gen, ok := decl.(*ast.GenDecl); ok {
			for _, spec := range gen.Specs {
				if typ, ok := spec.(*ast.TypeSpec); ok {
					if st, ok := typ.Type.(*ast.StructType); ok {
						structs[typ.Name.Name] = st
					}
				}
			}
		}
	}
	for _, decl := range file.Decls {
		fn, ok := decl.(*ast.FuncDecl)
		if !ok || fn.Recv == nil || fn.Body == nil || (fn.Name.Name != "Encode" && fn.Name.Name != "Decode") {
			continue
		}
		ptr, ok := fn.Recv.List[0].Type.(*ast.StarExpr)
		if !ok {
			continue
		}
		typ, ok := ptr.X.(*ast.Ident)
		if !ok {
			continue
		}
		op := strings.ToLower(fn.Name.Name)
		details := ""
		if st := structs[typ.Name]; st != nil {
			hasUnknown := false
			for _, field := range st.Fields.List {
				for _, name := range field.Names {
					if name.Name == "UnknownValue" {
						hasUnknown = true
					}
				}
			}
			if hasUnknown && len(st.Fields.List) >= 2 {
				details = fmt.Sprintf(", %q, v.%s, %q, v.%s", "IE ID", st.Fields.List[0].Names[0].Name, "criticality", st.Fields.List[1].Names[0].Name)
			} else {
				for _, field := range st.Fields.List {
					for _, name := range field.Names {
						if name.Name == "ProcedureCode" || name.Name == "Criticality" {
							key := strings.ToLower(name.Name[:1]) + name.Name[1:]
							details += fmt.Sprintf(", %q, v.%s", key, name.Name)
						}
					}
				}
			}
		}
		var visit func(ast.Node, string)
		visit = func(node ast.Node, path string) {
			if node == nil {
				return
			}
			switch n := node.(type) {
			case *ast.FuncLit:
				// List callbacks are annotated by EncodeList/DecodeList instead.
				return
			case *ast.BlockStmt:
				for _, stmt := range n.List {
					if field := loggedField(stmt); field != "" {
						path = typ.Name + "." + field
					}
					visit(stmt, path)
				}
				return
			case *ast.CaseClause:
				if len(n.List) == 1 {
					if id, ok := n.List[0].(*ast.Ident); ok {
						label := id.Name
						if i := strings.Index(label, "Present"); i >= 0 {
							label = label[i+len("Present"):]
						}
						path = typ.Name + "." + label
					}
				}
				for _, stmt := range n.Body {
					visit(stmt, path)
				}
				return
			case *ast.IfStmt:
				field := receiverField(n.Init)
				if field == "" {
					field = receiverField(n.Cond)
				}
				if field != "" {
					path = typ.Name + "." + field
				}
			case *ast.ReturnStmt:
				if len(n.Results) != 1 {
					return
				}
				if id, ok := n.Results[0].(*ast.Ident); ok && id.Name == "nil" {
					return
				}
				start := fset.Position(n.Results[0].Pos()).Offset
				end := fset.Position(n.Results[0].End()).Offset
				edits = append(edits, edit{start, end, fmt.Sprintf("runtime.WrapCodecError(%s, b, %q, %q%s)", src[start:end], op, path, details)})
				return
			}
			ast.Inspect(node, func(child ast.Node) bool {
				if child == nil || child == node {
					return true
				}
				visit(child, path)
				return false
			})
		}
		visit(fn.Body, typ.Name)
	}
	sort.Slice(edits, func(i, j int) bool { return edits[i].start < edits[j].start })
	var out strings.Builder
	pos := 0
	for _, e := range edits {
		out.WriteString(src[pos:e.start])
		out.WriteString(e.text)
		pos = e.end
	}
	out.WriteString(src[pos:])
	return out.String(), nil
}

func loggedField(node ast.Node) string {
	stmt, ok := node.(*ast.ExprStmt)
	if !ok {
		return ""
	}
	call, ok := stmt.X.(*ast.CallExpr)
	if !ok || len(call.Args) == 0 {
		return ""
	}
	sel, ok := call.Fun.(*ast.SelectorExpr)
	if !ok || sel.Sel.Name != "Debugf" {
		return ""
	}
	lit, ok := call.Args[0].(*ast.BasicLit)
	if !ok || lit.Kind != token.STRING {
		return ""
	}
	text, _ := strconv.Unquote(lit.Value)
	parts := strings.Fields(text)
	if len(parts) >= 3 && parts[1] == "field" && (parts[0] == "encode" || parts[0] == "decode") {
		return parts[2]
	}
	return ""
}

func receiverField(node ast.Node) string {
	if node == nil {
		return ""
	}
	field := ""
	ast.Inspect(node, func(n ast.Node) bool {
		if field != "" {
			return false
		}
		if sel, ok := n.(*ast.SelectorExpr); ok {
			if path := receiverPath(sel); strings.HasPrefix(path, "v.") {
				field = strings.TrimPrefix(path, "v.")
				field = strings.TrimSuffix(strings.TrimSuffix(field, ".Encode"), ".Decode")
				return false
			}
		}
		return true
	})
	return field
}

func receiverPath(expr ast.Expr) string {
	switch n := expr.(type) {
	case *ast.Ident:
		return n.Name
	case *ast.SelectorExpr:
		if parent := receiverPath(n.X); parent != "" {
			return parent + "." + n.Sel.Name
		}
	case *ast.ParenExpr:
		return receiverPath(n.X)
	case *ast.StarExpr:
		return receiverPath(n.X)
	}
	return ""
}
