package parser

import (
	"fmt"
	"reflect"
	"regexp"
	"strings"

	"codeup.aliyun.com/radionxt/Asn1Codec/ast"
)

var asn1StartRe = regexp.MustCompile(`--\s*ASN1START`)

var tagLineRe = regexp.MustCompile(`(?m)^\s*--\s*TAG-.*-(?:START|STOP)\s*$`)

// ParseString parses a single ASN.1 module and returns the AST.
func ParseString(input string) (*ast.Module, error) {
	result, err := Parse("", []byte(input))
	if err != nil {
		return nil, err
	}
	return result.(*ast.Module), nil
}

// ParseStringMulti parses an ASN.1 file that may contain multiple modules
// (delimited by -- ASN1START / -- ASN1STOP markers).
// All modules are merged into one combined module.
func ParseStringMulti(input string) (*ast.Module, error) {
	parts := asn1StartRe.Split(input, -1)
	if len(parts) == 1 {
		mod, err := ParseString(input)
		if err != nil {
			return nil, err
		}
		if err := validateImports(mod.Assignments, mod.Imports); err != nil {
			return nil, err
		}
		return mod, nil
	}

	var allAssignments []ast.Assignment
	var allImports []ast.Import
	combinedName := ""
	defined := map[string]ast.Assignment{}
	renamesByModule := map[string]map[string]string{}

	appendModule := func(mod *ast.Module) {
		if combinedName == "" {
			combinedName = mod.Name
		}
		localRenames := map[string]string{}
		for i := range mod.Assignments {
			a := &mod.Assignments[i]
			if previous, ok := defined[a.Name]; ok && !reflect.DeepEqual(previous, *a) {
				renamed := mod.Name + "." + a.Name
				localRenames[a.Name] = renamed
				a.Name = renamed
			}
		}
		importRenames := map[string]string{}
		for i := range mod.Imports {
			imp := &mod.Imports[i]
			if r, ok := renamesByModule[imp.Module][imp.Name]; ok {
				importRenames[imp.Name] = r
				imp.Name = r
			}
		}
		for i := range mod.Assignments {
			renameAssignment(mod.Assignments[i].Name, &mod.Assignments[i], localRenames, importRenames)
		}
		if len(localRenames) > 0 {
			if renamesByModule[mod.Name] == nil {
				renamesByModule[mod.Name] = map[string]string{}
			}
			for k, v := range localRenames {
				renamesByModule[mod.Name][k] = v
			}
		}
		for _, a := range mod.Assignments {
			defined[a.Name] = a
			allAssignments = append(allAssignments, a)
		}
		allImports = append(allImports, mod.Imports...)
	}

	// State for reconstructing fragmented modules (module header + type fragments + END)
	var headerBuf strings.Builder
	var assignBuf strings.Builder
	var inModule bool

	flushModule := func() error {
		if headerBuf.Len() == 0 {
			return nil
		}
		var fullText strings.Builder
		fullText.WriteString(headerBuf.String())
		fullText.WriteString("\n")
		fullText.WriteString(assignBuf.String())
		fullText.WriteString("\nEND")

		mod, err := ParseString(fullText.String())
		if err != nil {
			return fmt.Errorf("reconstructed module %q: %w", extractModuleName(headerBuf.String()), err)
		}
		appendModule(mod)
		return nil
	}

	for _, part := range parts {
		// Remove content after -- ASN1STOP (inclusive)
		stopIdx := strings.Index(part, "-- ASN1STOP")
		if stopIdx >= 0 {
			part = part[:stopIdx]
		}

		// Strip -- TAG-...-START / -- TAG-...-STOP marker lines
		part = tagLineRe.ReplaceAllString(part, "")

		// Note: ASN.1 version bracket markers ([[ / ]]) are NOT stripped here.
		// They are handled by the PEG parser's ExtensionGroup rule.

		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}

		hasDefs := strings.Contains(part, "DEFINITIONS")
		hasBegin := strings.Contains(part, "BEGIN")
		hasEnd := strings.Contains(part, "\nEND") || strings.HasSuffix(part, "\nEND") || part == "END"

		switch {
		case hasDefs && hasBegin && hasEnd:
			// Complete standalone module (e.g. NR-Sidelink-DiscoveryMessage)
			if inModule {
				if err := flushModule(); err != nil {
					return nil, err
				}
				inModule = false
				headerBuf.Reset()
				assignBuf.Reset()
			}
			mod, err := ParseString(part)
			if err != nil {
				return nil, fmt.Errorf("module %q: %w", extractModuleName(part), err)
			}
			appendModule(mod)

		case hasDefs && hasBegin:
			// Module header (DEFINITIONS + BEGIN, no END)  -- start a new module
			if inModule {
				if err := flushModule(); err != nil {
					return nil, err
				}
				assignBuf.Reset()
			}
			headerBuf.Reset()
			headerBuf.WriteString(part)
			inModule = true

		case !hasDefs && !hasBegin && hasEnd:
			// END marker -- close current fragmented module
			if inModule {
				if err := flushModule(); err != nil {
					return nil, err
				}
				inModule = false
				headerBuf.Reset()
				assignBuf.Reset()
			}

		default:
			// Type assignment fragment
			if inModule {
				if assignBuf.Len() > 0 {
					assignBuf.WriteString("\n\n")
				}
				assignBuf.WriteString(part)
			}
		}
	}

	// Flush any remaining module
	if inModule {
		if err := flushModule(); err != nil {
			return nil, err
		}
	}

	if err := validateImports(allAssignments, allImports); err != nil {
		return nil, err
	}
	if combinedName == "" {
		return nil, fmt.Errorf("no ASN.1 module found")
	}

	return &ast.Module{
		Name:        combinedName,
		Imports:     allImports,
		Assignments: allAssignments,
	}, nil
}

func renameAssignment(newName string, a *ast.Assignment, local, imported map[string]string) {
	if a.Type != nil {
		renameType(a.Type, newName, local, imported)
	}
	if a.ObjectClass != nil {
		for i := range a.ObjectClass.Fields {
			renameType(&a.ObjectClass.Fields[i].Type, newName, local, imported)
		}
	}
	if a.ObjectSet != nil {
		for i := range a.ObjectSet.Values {
			for j := range a.ObjectSet.Values[i].Fields {
				f := &a.ObjectSet.Values[i].Fields[j]
				if f.Type != nil {
					renameType(f.Type, newName, local, imported)
				}
				if r, ok := local[f.Value]; ok && r != f.Value {
					f.Value = r
				} else if r, ok := imported[f.Value]; ok {
					f.Value = r
				}
			}
		}
	}
}

func renameType(t *ast.Type, newName string, local, imported map[string]string) {
	rename := func(name string) string {
		if name == "" {
			return name
		}
		if r, ok := local[name]; ok {
			return r
		}
		if r, ok := imported[name]; ok {
			return r
		}
		return name
	}
	if t.Kind == ast.KindRef || t.Kind == ast.KindClassRef {
		if t.Name == newName {
			// A renamed assignment already carries its qualified name.
		} else {
			t.Name = rename(t.Name)
		}
	}
	if t.ContainingType != "" {
		t.ContainingType = rename(t.ContainingType)
	}
	if t.ElementType != nil {
		renameType(t.ElementType, newName, local, imported)
	}
	for i := range t.Fields {
		renameType(&t.Fields[i].Type, newName, local, imported)
	}
	if t.Constraints != nil {
		c := t.Constraints
		if r, ok := local[c.SizeMaxRef]; ok {
			c.SizeMaxRef = r
		} else if r, ok := imported[c.SizeMaxRef]; ok {
			c.SizeMaxRef = r
		}
		if r, ok := local[c.SizeMinRef]; ok {
			c.SizeMinRef = r
		} else if r, ok := imported[c.SizeMinRef]; ok {
			c.SizeMinRef = r
		}
		if r, ok := local[c.RangeMaxRef]; ok {
			c.RangeMaxRef = r
		} else if r, ok := imported[c.RangeMaxRef]; ok {
			c.RangeMaxRef = r
		}
		if r, ok := local[c.RangeMinRef]; ok {
			c.RangeMinRef = r
		} else if r, ok := imported[c.RangeMinRef]; ok {
			c.RangeMinRef = r
		}
	}
}

// validateImports checks that every imported symbol has a corresponding
// assignment in the combined module definitions.
func validateImports(assignments []ast.Assignment, imports []ast.Import) error {
	defined := make(map[string]struct{}, len(assignments))
	for _, a := range assignments {
		defined[a.Name] = struct{}{}
	}

	var unresolved []string
	for _, imp := range imports {
		if _, ok := defined[imp.Name]; !ok {
			unresolved = append(unresolved, fmt.Sprintf("%q (from module %q)", imp.Name, imp.Module))
		}
	}
	if len(unresolved) > 0 {
		return fmt.Errorf("import validation failed: %d unresolved symbol(s):\n  - %s",
			len(unresolved), strings.Join(unresolved, "\n  - "))
	}
	return nil
}

func extractModuleName(header string) string {
	// e.g. "NR-RRC-Definitions DEFINITIONS AUTOMATIC TAGS ::=\n\nBEGIN"
	end := strings.Index(header, "DEFINITIONS")
	if end < 0 {
		return header
	}
	name := strings.TrimSpace(header[:end])
	if name != "" {
		return name
	}
	return header
}
