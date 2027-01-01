package gogen

import (
	"fmt"
	"go/format"
	"sort"
	"strings"

	"codeup.aliyun.com/radionxt/Asn1Codec/ast"
	"codeup.aliyun.com/radionxt/Asn1Codec/generator/semantic"
)

func GenerateGo(mod *ast.Module) (string, error) {
	if mod == nil {
		return "", fmt.Errorf("nil module")
	}
	if err := semantic.ValidateModule(mod); err != nil {
		return "", err
	}
	g := &goGen{
		mod:      mod,
		pkgName:  semantic.SanitizePkgName(mod.Name),
		encoding: defaultEncoding,
	}
	g.build()
	src, err := addCodecErrorContext(strings.Join(g.lines, "\n"))
	if err != nil {
		return "", err
	}
	if strings.Contains(src, "not implemented") || strings.Contains(src, "not yet implemented") || strings.Contains(src, "not resolved") || strings.Contains(src, "not generated") {
		return "", fmt.Errorf("unsupported ASN.1 construct")
	}
	return src, g.err
}

func GenerateGoFiles(mod *ast.Module) (map[string]string, error) {
	return GenerateGoFilesWithPkg(mod, "")
}

func GenerateGoFilesWithPkg(mod *ast.Module, pkgOverride string) (map[string]string, error) {
	return GenerateGoFilesWithOptions(mod, Options{PackageName: pkgOverride, Encoding: defaultEncoding})
}

func GenerateGoFilesWithOptions(mod *ast.Module, opts Options) (map[string]string, error) {
	if mod == nil {
		return nil, fmt.Errorf("nil module")
	}
	if err := semantic.ValidateModule(mod); err != nil {
		return nil, err
	}
	pkg := opts.PackageName
	if pkg == "" {
		pkg = semantic.SanitizePkgName(mod.Name)
	}
	encoding := normalizeEncoding(opts.Encoding)
	if encoding == "" {
		return nil, fmt.Errorf("unsupported encoding %q: expected uper or aper", opts.Encoding)
	}
	g := &goGen{
		mod:      mod,
		pkgName:  pkg,
		encoding: encoding,
	}
	g.buildFiles()
	if !opts.AllowUnsupported {
		for name, src := range g.files {
			if strings.Contains(src, "not implemented") || strings.Contains(src, "not yet implemented") || strings.Contains(src, "not resolved") || strings.Contains(src, "not generated") {
				return nil, fmt.Errorf("unsupported ASN.1 construct in %s (use AllowUnsupported to emit fail-closed stubs)", name)
			}
		}
	}
	if g.err != nil {
		return nil, g.err
	}
	return g.files, nil
}

type goGen struct {
	mod      *ast.Module
	sem      *semantic.Resolver
	pkgName  string
	encoding string
	lines    []string
	// file-per-type mode
	files         map[string]string
	fileLines     map[string][]string
	curFile       string
	err           error // first generation error (e.g. gofmt failure)
	enumConsts    map[string]string
	fileNames     map[string]string
	usedFileNames map[string]bool
}

func (g *goGen) ensureSem() *semantic.Resolver {
	if g.sem == nil {
		g.sem = semantic.New(g.mod)
	}
	return g.sem
}

func (g *goGen) ensureEnumConsts() {
	if g.enumConsts != nil {
		return
	}
	reserved := map[string]bool{
		"DefaultEncoding": true, "DefaultCodec": true,
		"NewEncoderBuffer": true, "NewDecoderBuffer": true,
	}
	for _, a := range g.mod.Assignments {
		reserved[semantic.SanitizeGoIdent(a.Name)] = true
	}
	if g.sem != nil {
		for name := range g.sem.CollectContainerTypes() {
			reserved[name] = true
		}
		for className, fields := range g.sem.ClassValueTypes {
			for fieldName := range fields {
				reserved[semantic.SanitizeGoIdent(className)] = true
				reserved[semantic.SanitizeGoIdent(fieldName)+"Value"] = true
			}
		}
	}
	g.enumConsts = make(map[string]string)
	for _, a := range g.mod.Assignments {
		if a.Type == nil || a.Type.Kind != ast.KindEnumerated {
			continue
		}
		typeName := semantic.SanitizeGoIdent(a.Name)
		for _, value := range a.Type.EnumValues {
			key := typeName + "\x00" + value
			if _, ok := g.enumConsts[key]; ok {
				continue
			}
			base := typeName + semantic.ToGoExportedName(value)
			name := base
			if reserved[name] {
				name = typeName + "_" + semantic.ToGoExportedName(value)
			}
			for suffix := 2; reserved[name]; suffix++ {
				name = fmt.Sprintf("%s_%d", base, suffix)
			}
			reserved[name] = true
			g.enumConsts[key] = name
		}
	}
}

func (g *goGen) enumConstName(typeName, valueName string) string {
	g.ensureEnumConsts()
	if name, ok := g.enumConsts[typeName+"\x00"+valueName]; ok {
		return name
	}
	return typeName + semantic.ToGoExportedName(valueName)
}

// ── File management ──

func (g *goGen) emit(format string, args ...any) {
	g.lines = append(g.lines, fmt.Sprintf(format, args...))
}

func (g *goGen) goFileBase(name string) string {
	if g.fileNames == nil {
		g.fileNames = make(map[string]string)
		g.usedFileNames = make(map[string]bool)
	}
	if actual, ok := g.fileNames[name]; ok {
		return actual
	}
	actual := name
	for suffix := 2; g.usedFileNames[strings.ToLower(actual)]; suffix++ {
		actual = fmt.Sprintf("%s_%d", name, suffix)
	}
	g.usedFileNames[strings.ToLower(actual)] = true
	g.fileNames[name] = actual
	return actual
}

func (g *goGen) startFile(name string) {
	if g.files == nil {
		g.files = make(map[string]string)
	}
	if g.curFile != "" {
		g.files[g.curFile] = g.formatLines()
		if g.fileLines == nil {
			g.fileLines = make(map[string][]string)
		}
		g.fileLines[g.curFile] = g.lines
	}
	g.curFile = g.goFileBase(name) + ".go"
	if lines, ok := g.fileLines[g.curFile]; ok {
		g.lines = lines
		return
	}
	g.lines = nil
	g.emit("// Code generated by OpenAirCore Asn1Codec; DO NOT EDIT.")
	g.emit("// Copyright 2026 南京锐空达")
	g.emit("")
	g.emit("package %s", g.pkgName)
}

func (g *goGen) formatLines() string {
	src := addDecodeSafety(strings.Join(g.lines, "\n"))
	src, contextErr := addCodecErrorContext(src)
	if contextErr != nil {
		if g.err == nil {
			g.err = fmt.Errorf("error context in %s: %w", g.curFile, contextErr)
		}
		return src
	}
	fmted, err := format.Source([]byte(src))
	if err != nil {
		if g.err == nil {
			g.err = fmt.Errorf("gofmt error in %s: %w", g.curFile, err)
		}
		return src
	}
	return addOmitEmptyTags(string(fmted))
}

// addOmitEmptyTags appends a `json:",omitempty"` struct tag to every
// exported field of every generated struct, so zero values (nil
// pointers, 0 integers, empty slices) are omitted from JSON output.
// The empty tag name keeps Go's default field-name JSON key.
//
// runtime.BitString fields (extension/raw bit payloads) instead get
// `json:",omitzero"`: they are value-type structs that omitempty can
// never drop, and a zero BitString is precisely the "no payload" case.
// (omitzero needs Go 1.24+; runtime.BitString.MarshalJSON degrades to
// null on older toolchains.)
func addOmitEmptyTags(src string) string {
	lines := strings.Split(src, "\n")
	depth := 0
	for i, line := range lines {
		trimmed := strings.TrimLeft(line, "\t")
		if strings.HasPrefix(trimmed, "type ") && strings.Contains(trimmed, " struct {") {
			depth++
			continue
		}
		if depth == 0 {
			continue
		}
		if line == "}" {
			depth--
			continue
		}
		// Struct body: field lines start with one tab, an exported Go
		// identifier, and carry no tag yet. Skip comments/blank lines
		// (fields never contain '=' outside a tag, tags contain '`').
		if !strings.HasPrefix(line, "\t") || strings.Contains(line, "`") ||
			strings.Contains(line, "=") {
			continue
		}
		parts := strings.Fields(trimmed)
		if len(parts) < 2 {
			continue
		}
		if !isExportedGoIdent(parts[0]) {
			continue
		}
		if strings.Contains(line, "runtime.BitString") {
			lines[i] = line + " `json:\",omitzero\"`"
		} else {
			lines[i] = line + " `json:\",omitempty\"`"
		}
	}
	return strings.Join(lines, "\n")
}

func isExportedGoIdent(s string) bool {
	if s == "" || s[0] < 'A' || s[0] > 'Z' {
		return false
	}
	for i := 1; i < len(s); i++ {
		c := s[i]
		if !(c >= 'A' && c <= 'Z' || c >= 'a' && c <= 'z' || c >= '0' && c <= '9' || c == '_') {
			return false
		}
	}
	return true
}

func (g *goGen) ensureRuntimeImport() {
	for _, line := range g.lines {
		if strings.Contains(line, `codeup.aliyun.com/radionxt/Asn1Codec/runtime/goruntime`) {
			return
		}
	}
	var newLines []string
	inserted := false
	for _, line := range g.lines {
		newLines = append(newLines, line)
		if !inserted && strings.HasPrefix(line, "package ") {
			newLines = append(newLines, "")
			newLines = append(newLines, `import runtime "codeup.aliyun.com/radionxt/Asn1Codec/runtime/goruntime"`)
			inserted = true
		}
	}
	g.lines = newLines
}

func (g *goGen) finishFiles() map[string]string {
	if g.curFile != "" && len(g.lines) > 0 {
		g.files[g.curFile] = g.formatLines()
	}
	return g.files
}

func codecConstName(encoding string) string {
	switch encoding {
	case "aper":
		return "runtime.APER"
	default:
		return "runtime.UPER"
	}
}

func (g *goGen) emitCodecFile() {
	g.startFile("codec")
	g.ensureRuntimeImport()
	g.emit("const DefaultEncoding = %q", g.encoding)
	g.emit("")
	g.emit("var DefaultCodec runtime.Codec = %s", codecConstName(g.encoding))
	g.emit("")
	g.emit("func NewEncoderBuffer() *runtime.BitBuffer {")
	g.emit("    return runtime.NewBitBuffer(DefaultCodec)")
	g.emit("}")
	g.emit("")
	g.emit("func NewDecoderBuffer(data []byte) *runtime.BitBuffer {")
	g.emit("    return runtime.NewBitBufferFromBytes(data, DefaultCodec)")
	g.emit("}")
}

// ── build: single-file generation ──

func (g *goGen) build() {
	g.emit("// Code generated by OpenAirCore Asn1Codec; DO NOT EDIT.")
	g.emit("// Copyright 2026 南京锐空达")
	g.emit("")
	g.emit("package %s", g.pkgName)
	g.emit("")
	g.emit(`import runtime "codeup.aliyun.com/radionxt/Asn1Codec/runtime/goruntime"`)
	g.emit("")

	g.ensureSem()
	g.ensureEnumConsts()
	classMaps := g.sem.ClassMaps
	emitted := make(map[string]bool)

	g.emitSingleTypes(emitted)
	g.emitSingleValueConstants(emitted)
	g.emitSingleObjectClassesAndSets(classMaps, emitted)
}

func (g *goGen) emitSingleTypes(emitted map[string]bool) {
	for _, a := range g.mod.Assignments {
		if a.Type == nil {
			continue
		}
		name := semantic.SanitizeGoIdent(a.Name)
		if semantic.IsValueAssignment(a) {
			continue
		}
		if emitted[name] {
			continue
		}
		emitted[name] = true
		g.emitType(a)
	}
}

func (g *goGen) emitSingleValueConstants(emitted map[string]bool) {
	for _, a := range g.mod.Assignments {
		if a.Type == nil || !semantic.IsValueAssignment(a) {
			continue
		}
		name := semantic.SanitizeGoIdent(a.Name)
		if emitted[name] {
			continue
		}
		emitted[name] = true
		g.emit("// %s is a value constant", name)
		if val, ok := semantic.ParseSignedIntLiteral(a.Value); ok {
			g.emit("const %s int64 = %d", name, val)
			g.emit("")
		}
	}
}

func (g *goGen) emitSingleObjectClassesAndSets(classMaps map[string][]semantic.SyntaxEntry, emitted map[string]bool) {
	for _, a := range g.mod.Assignments {
		name := semantic.SanitizeGoIdent(a.Name)
		switch {
		case a.ObjectClass != nil:
			if emitted[name] {
				continue
			}
			emitted[name] = true
			g.emitObjectClass(a)
		case a.ObjectSet != nil:
			g.emitObjectSet(a, classMaps, emitted)
		}
	}
}

// ── buildFiles: file-per-type generation ──

func (g *goGen) buildFiles() {
	g.ensureSem()
	g.ensureEnumConsts()
	classMaps := g.sem.ClassMaps
	emitted := make(map[string]bool)
	containerTypes := g.sem.CollectContainerTypes()

	g.emitCodecFile()
	g.emitTypeAssignments(emitted)
	g.emitObjectClassAssignments(emitted)
	g.emitConstantsAndObjectSets(classMaps, emitted)
	g.emitContainerTypeAliases(containerTypes, emitted)
	g.emitValueChoices(emitted)
	g.emitTypedConstants()
	g.finishFiles()
}

func (g *goGen) emitTypeAssignments(emitted map[string]bool) {
	for _, a := range g.mod.Assignments {
		if a.Type == nil || semantic.IsValueAssignment(a) {
			continue
		}
		name := semantic.SanitizeGoIdent(a.Name)
		if emitted[name] {
			continue
		}
		emitted[name] = true
		g.startFile(name)
		g.emitType(a)
	}
}

func (g *goGen) emitObjectClassAssignments(emitted map[string]bool) {
	for _, a := range g.mod.Assignments {
		if a.ObjectClass == nil {
			continue
		}
		name := semantic.SanitizeGoIdent(a.Name)
		if emitted[name] {
			continue
		}
		emitted[name] = true
		g.startFile(name)
		g.emitObjectClass(a)
	}
}

func (g *goGen) startShared() {
	if g.curFile != g.goFileBase("zzz_constants")+".go" {
		g.startFile("zzz_constants")
	}
}

func (g *goGen) emitConstantsAndObjectSets(classMaps map[string][]semantic.SyntaxEntry, emitted map[string]bool) {
	for _, a := range g.mod.Assignments {
		name := semantic.SanitizeGoIdent(a.Name)
		if a.Type != nil && semantic.IsValueAssignment(a) {
			if _, _, ok := g.sem.TypedValueConstSpec(a); ok {
				continue
			}
			if emitted[name] {
				continue
			}
			emitted[name] = true
			g.startShared()
			g.emit("// %s is a value constant", name)
			if val, ok := semantic.ParseSignedIntLiteral(a.Value); ok {
				g.emit("const %s int64 = %d", name, val)
				g.emit("")
			}
		}
		if a.ObjectSet != nil {
			if g.sem.IsInlineIESet(a) {
				g.startFile(semantic.SanitizeGoIdent(a.Name))
				g.ensureRuntimeImport()
				g.emitObjectSetAsIEs(a, classMaps, emitted)
			} else {
				g.startShared()
				g.emitObjectSet(a, classMaps, emitted)
			}
		}
	}
}

func (g *goGen) emitContainerTypeAliases(containerTypes map[string]string, emitted map[string]bool) {
	ctNames := make([]string, 0, len(containerTypes))
	for name := range containerTypes {
		ctNames = append(ctNames, name)
	}
	sort.Strings(ctNames)
	for _, specificName := range ctNames {
		baseName := containerTypes[specificName]
		if emitted[specificName] {
			continue
		}
		emitted[specificName] = true
		g.startShared()
		baseGoName := semantic.SanitizeGoIdent(baseName)
		g.emit("// %s is a specific container for %s", specificName, baseGoName)
		g.emit("type %s = %s", specificName, baseGoName)
		g.emit("")
	}
}

func (g *goGen) emitValueChoices(emitted map[string]bool) {
	cvNames := make([]string, 0, len(g.sem.ClassValueTypes))
	for name := range g.sem.ClassValueTypes {
		cvNames = append(cvNames, name)
	}
	sort.Strings(cvNames)
	for _, className := range cvNames {
		fieldTypes := g.sem.ClassValueTypes[className]
		fields := make([]string, 0, len(fieldTypes))
		for name := range fieldTypes {
			fields = append(fields, name)
		}
		sort.Strings(fields)
		for _, fieldName := range fields {
			types := fieldTypes[fieldName]
			if len(types) > 0 {
				choiceName := semantic.SanitizeGoIdent(fieldName) + "Value"
				if emitted[choiceName] {
					continue
				}
				types = g.sem.FilterValueChoiceTypes(types)
				if len(types) == 0 {
					continue
				}
				emitted[choiceName] = true
				g.startFile(choiceName)
				g.ensureRuntimeImport()
				g.emitValueChoice(choiceName, types)
			}
		}
	}
}

func (g *goGen) emitTypedConstants() {
	for _, a := range g.mod.Assignments {
		fileName, prefix, ok := g.sem.TypedValueConstSpec(a)
		if !ok {
			continue
		}
		if g.curFile != g.goFileBase(fileName)+".go" {
			g.startFile(fileName)
		}
		constName := prefix + semantic.SanitizeGoIdent(a.Name)
		value := strings.TrimSpace(a.Value)
		if val, err := semantic.Atoi(value); err == nil {
			g.emit("const %s int64 = %d", constName, val)
		}
	}
}
