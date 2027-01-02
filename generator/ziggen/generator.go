package ziggen

import (
	"fmt"
	"sort"
	"strings"

	"github.com/OpenAirCore/Asn1Codec/ast"
	"github.com/OpenAirCore/Asn1Codec/generator/semantic"
)

// GenerateZigFilesWithOptions generates a Zig package for the module.
func GenerateZigFilesWithOptions(mod *ast.Module, opts Options) (map[string]string, error) {
	files, _, err := GenerateZigFilesWithOptionsAndCapabilities(mod, opts)
	return files, err
}

func GenerateZigFilesWithOptionsAndCapabilities(mod *ast.Module, opts Options) (map[string]string, map[string][]string, error) {
	if mod == nil {
		return nil, nil, fmt.Errorf("nil module")
	}
	if err := semantic.ValidateModule(mod); err != nil {
		return nil, nil, err
	}
	encoding := normalizeEncoding(opts.Encoding)
	if encoding == "" {
		return nil, nil, fmt.Errorf("unsupported encoding %q: expected uper or aper", opts.Encoding)
	}
	g := newZigGen(mod, opts, encoding)
	g.build()
	if !opts.AllowUnsupported && len(g.unsupported) > 0 {
		return nil, nil, fmt.Errorf("unsupported ASN.1 construct: %s", g.unsupported[0])
	}
	if g.err != nil {
		return nil, nil, g.err
	}
	caps := make(map[string][]string)
	seen := make(map[string]bool)
	for _, u := range g.unsupported {
		parts := strings.SplitN(u, ": ", 2)
		file := parts[0]
		if !strings.HasSuffix(file, ".zig") {
			file += ".zig"
		}
		msg := u
		if len(parts) == 2 {
			msg = parts[1]
		}
		key := file + "\x00" + msg
		if seen[key] {
			continue
		}
		seen[key] = true
		caps[file] = append(caps[file], msg)
	}
	return g.files, caps, nil
}

type zigEntryKind int

const (
	zigEntryAssignment zigEntryKind = iota
	zigEntrySynthetic
	zigEntryValueChoice
	zigEntryIESet
	zigEntryIESetChoice
	zigEntryAlias
	zigEntryObjectClass
)

type zigValueChoiceField struct {
	typeKey     string
	variantName string
	goName      string
	zigType     string
	goType      string
	usesContain bool
	isBytes     bool
	fieldType   *ast.Type
}

type zigEntry struct {
	name       string
	kind       zigEntryKind
	assignment *ast.Assignment
	// value choice
	choiceName   string
	choiceFields []zigValueChoiceField
	// IE set
	ieSetName  string
	ieSetClass string
	ieSetInfo  *zigIESetInfo
	// container alias
	aliasBase string
	// object class placeholder
	objectClass *ast.ObjectClass
}

type zigConstDef struct {
	name        string
	value       string
	enumType    string
	enumVariant string
}

type zigInlineEnum struct {
	name   string
	local  string
	nested bool
	typ    ast.Type
}

type zigGen struct {
	mod           *ast.Module
	sem           *semantic.Resolver
	pkgName       string
	encoding      string
	files         map[string]string
	entries       map[string]*zigEntry
	order         []string
	valueChoice   map[string]*zigEntry
	consts        []zigConstDef
	constSet      map[string]bool
	unsupported   []string
	capabilities  map[string][]string
	err           error
	choiceFields  map[string][]zigValueChoiceField // by class field choice type name
	allFieldNames map[string]map[string]bool       // for diagnostics? not needed
	fileNames     map[string]string
	inlineEnums   map[string][]zigInlineEnum
	methodsCache  map[string]bool
	tmpSeq        int
}

func newZigGen(mod *ast.Module, opts Options, encoding string) *zigGen {
	pkg := opts.PackageName
	if pkg == "" {
		pkg = semantic.SanitizePkgName(mod.Name)
	}
	sem := semantic.New(mod)
	return &zigGen{
		mod:           mod,
		sem:           sem,
		pkgName:       pkg,
		encoding:      encoding,
		files:         make(map[string]string),
		entries:       make(map[string]*zigEntry),
		valueChoice:   make(map[string]*zigEntry),
		choiceFields:  make(map[string][]zigValueChoiceField),
		constSet:      make(map[string]bool),
		allFieldNames: make(map[string]map[string]bool),
		fileNames:     make(map[string]string),
		inlineEnums:   make(map[string][]zigInlineEnum),
		methodsCache:  make(map[string]bool),
	}
}

func (z *zigGen) nextTmp(prefix string) string {
	z.tmpSeq++
	return fmt.Sprintf("%s_%d", prefix, z.tmpSeq)
}

func (z *zigGen) addUnsupported(where, msg string) {
	z.unsupported = append(z.unsupported, where+": "+msg)
}

func (z *zigGen) registerEntry(e *zigEntry) {
	if e.name == "" {
		return
	}
	if old, ok := z.entries[e.name]; ok {
		// Ignore identical synthetic duplicates; real collisions are errors.
		if old.kind == e.kind && old.assignment != nil && e.assignment != nil &&
			old.assignment.Name == e.assignment.Name {
			return
		}
		if old.kind == zigEntryAlias || e.kind == zigEntryAlias {
			return
		}
		if old.kind == zigEntryAssignment || e.kind == zigEntryAssignment {
			if old.assignment != nil && e.assignment != nil && old.assignment.Name != e.assignment.Name {
				z.err = fmt.Errorf("zig type name collision: %s (%s vs %s)", e.name, old.assignment.Name, e.assignment.Name)
				return
			}
		}
	}
	z.entries[e.name] = e
	z.order = append(z.order, e.name)
}

func (z *zigGen) registerValueConstants() {
	for i := range z.mod.Assignments {
		a := &z.mod.Assignments[i]
		if a.Type == nil || !semantic.IsValueAssignment(*a) {
			continue
		}
		if _, prefix, ok := z.sem.TypedValueConstSpec(*a); ok {
			if val, err := semantic.Atoi(strings.TrimSpace(a.Value)); err == nil {
				z.addZigConst(prefix+semantic.SanitizeGoIdent(a.Name), int64(val))
			}
			continue
		}
		if val, ok := semantic.ParseSignedIntLiteral(a.Value); ok {
			z.addZigConst(semantic.SanitizeGoIdent(a.Name), int64(val))
		}
	}
}

func (z *zigGen) build() {
	z.registerValueConstants()
	// 1. Real type assignments.
	for i := range z.mod.Assignments {
		a := &z.mod.Assignments[i]
		if a.Type == nil || semantic.IsValueAssignment(*a) {
			continue
		}
		name := semantic.SanitizeGoIdent(a.Name)
		if name == "" {
			continue
		}
		cp := *a
		cp.Name = name
		typ := *a.Type
		if typ.Name != "" {
			typ.Name = semantic.SanitizeGoIdent(typ.Name)
		}
		cp.Type = &typ
		z.registerEntry(&zigEntry{name: name, kind: zigEntryAssignment, assignment: &cp})
	}
	// 2. Inline IE object sets.
	for i := range z.mod.Assignments {
		a := &z.mod.Assignments[i]
		if a.ObjectSet == nil {
			continue
		}
		if z.sem.IsInlineIESet(*a) {
			name := semantic.SanitizeGoIdent(a.Name)
			if z.entries[name] != nil {
				continue
			}
			z.registerEntry(&zigEntry{name: name, kind: zigEntryIESet, assignment: a, ieSetName: name, ieSetClass: semantic.SanitizeGoIdent(a.ObjectSet.Class)})
		}
	}
	// 2b. Inline IE set value choices and metadata.
	z.registerIESetChoices()
	// 3. Value choice types from class field alternatives.
	z.registerValueChoices()
	// 4. Inline synthetic types for sequences/choices/sequence-of.
	// Iterate over the live order: registering a synthetic type appends more
	// entries that themselves may contain inline types.
	for idx := 0; idx < len(z.order); idx++ {
		e := z.entries[z.order[idx]]
		if e.assignment == nil || e.assignment.Type == nil {
			continue
		}
		switch e.assignment.Type.Kind {
		case ast.KindSequence, ast.KindChoice:
			z.registerInlineForType(e.name, e.assignment.Type)
		case ast.KindSequenceOf:
			if e.assignment.Type.ElementType != nil {
				z.registerInlineForSequenceOf(e.name, e.assignment.Type.ElementType)
			}
		}
	}
	// 5. Container aliases.
	containerTypes := z.sem.CollectContainerTypes()
	containerNames := make([]string, 0, len(containerTypes))
	for n := range containerTypes {
		containerNames = append(containerNames, n)
	}
	sort.Strings(containerNames)
	for _, specific := range containerNames {
		if z.entries[specific] != nil {
			continue
		}
		z.registerEntry(&zigEntry{name: specific, kind: zigEntryAlias, aliasBase: semantic.SanitizeGoIdent(containerTypes[specific])})
	}

	z.assignFileNames()
	// Generate files.
	for _, name := range z.order {
		e := z.entries[name]
		z.emitEntry(e)
	}
	for name, content := range z.files {
		switch name {
		case "root.zig", "_internal.zig", "codec.zig", "zzz_constants.zig":
			continue
		}
		z.files[name] = stripUnusedHeaderImports(content)
	}
	z.emitConstantsFile()
	z.emitRootFile()
	z.emitInternalFile()
	z.emitCodecFile()
}

func (z *zigGen) assignFileNames() {
	used := map[string]bool{
		strings.ToLower("root"):          true,
		strings.ToLower("zzz_constants"): true,
		strings.ToLower("_internal"):     true,
		strings.ToLower("codec"):         true,
	}
	for _, name := range z.order {
		base := semantic.SanitizeGoIdent(name)
		actual := base
		for suffix := 2; used[strings.ToLower(actual)]; suffix++ {
			actual = fmt.Sprintf("%s_%d", base, suffix)
		}
		used[strings.ToLower(actual)] = true
		z.fileNames[name] = actual
	}
}

func (z *zigGen) registerValueChoices() {
	// field name -> sorted class list
	var classNames []string
	for cn := range z.sem.ClassValueTypes {
		classNames = append(classNames, cn)
	}
	sort.Strings(classNames)
	for _, cn := range classNames {
		fieldsMap := z.sem.ClassValueTypes[cn]
		var fieldNames []string
		for fn := range fieldsMap {
			fieldNames = append(fieldNames, fn)
		}
		sort.Strings(fieldNames)
		for _, fn := range fieldNames {
			types := z.sem.FilterValueChoiceTypes(fieldsMap[fn])
			if len(types) == 0 {
				continue
			}
			choiceName := semantic.SanitizeGoIdent(fn) + "Value"
			if existing, ok := z.valueChoice[choiceName]; ok {
				_ = existing
				continue
			}
			if z.entries[choiceName] != nil {
				continue
			}
			var fields []zigValueChoiceField
			seen := map[string]bool{}
			for _, t := range types {
				goName := semantic.IEFieldName(t)
				variant := toZigFieldName(goName)
				if seen[variant] {
					continue
				}
				seen[variant] = true
				goTypeName := semantic.ResolveTypeName(t)
				zigType := z.goTypeStringToZig(goTypeName)
				isBytes := goTypeName == "[]byte" || t == "OCTET STRING"
				var fieldType *ast.Type
				if typ, ok := z.sem.InlineValueTypes[t]; ok {
					cp := typ
					fieldType = &cp
				}
				fields = append(fields, zigValueChoiceField{
					typeKey:     t,
					variantName: variant,
					goName:      goName,
					zigType:     zigType,
					goType:      goTypeName,
					isBytes:     isBytes,
					fieldType:   fieldType,
				})
			}
			if len(fields) == 0 {
				continue
			}
			e := &zigEntry{name: choiceName, kind: zigEntryValueChoice, choiceName: choiceName, choiceFields: fields}
			z.valueChoice[choiceName] = e
			z.registerEntry(e)
		}
	}
}

// resolveGoTypeString converts a Go type string emitted by the legacy
// semantic helpers into the corresponding Zig type expression.
func (z *zigGen) goTypeStringToZig(goType string) string {
	switch goType {
	case "", "any":
		return "runtime.UnsupportedValue"
	case "int64":
		return "i64"
	case "bool":
		return "bool"
	case "struct{}":
		return "void"
	case "[]byte":
		return "[]u8"
	case "[]string":
		return "[][]const u8"
	case "runtime.BitString":
		return "runtime.BitString"
	}
	if strings.HasPrefix(goType, "[]*") {
		return "[]*" + zigTypeRefQ(strings.TrimPrefix(goType, "[]*"))
	}
	if strings.HasPrefix(goType, "[]") {
		return "[]" + z.goTypeStringToZig(strings.TrimPrefix(goType, "[]"))
	}
	if strings.HasPrefix(goType, "*") {
		return "*" + zigTypeRefQ(strings.TrimPrefix(goType, "*"))
	}
	return zigTypeRefQ(goType)
}

func zigTypeRef(name string) string {
	if name == "" {
		return "runtime.UnsupportedValue"
	}
	return zigIdent(semantic.SanitizeGoIdent(name))
}

func zigTypeRefQ(name string) string {
	if name == "" {
		return "runtime.UnsupportedValue"
	}
	return "root." + zigTypeRef(name)
}

func zigCodecPublicName(prefix, name string) string {
	return zigIdent(prefix + semantic.SanitizeGoIdent(name))
}

// entryHasTypeMethods reports whether the generated Zig type already exposes
// the standard encode/decode/validate + high-level methods.
func (z *zigGen) refTargetKind(name string) ast.Kind {
	seen := map[string]bool{}
	for {
		safe := semantic.SanitizeGoIdent(name)
		if seen[safe] {
			return ""
		}
		seen[safe] = true
		a := z.sem.FindAssignment(safe)
		if a == nil || a.Type == nil {
			return ""
		}
		switch a.Type.Kind {
		case ast.KindRef:
			if z.sem.ParamNames[safe] || semantic.BuiltinGoType(a.Type.Name) != "" {
				return ast.KindRef
			}
			name = a.Type.Name
		default:
			return a.Type.Kind
		}
	}
}

func (z *zigGen) refUsesValueStorage(name string) bool {
	switch z.refTargetKind(name) {
	case ast.KindInteger, ast.KindBoolean, ast.KindNull, ast.KindOctetString,
		ast.KindBitString, ast.KindEnumerated, ast.KindPrintableString,
		ast.KindVisibleString, ast.KindUTF8String, ast.KindIA5String,
		ast.KindNumericString, ast.KindSequenceOf, ast.KindObjectIdentifier:
		return true
	}
	return false
}

func (z *zigGen) entryHasTypeMethods(name string) bool {
	if v, ok := z.methodsCache[name]; ok {
		return v
	}
	// Guard against direct alias cycles.
	z.methodsCache[name] = false
	e := z.entries[name]
	if e == nil {
		return false
	}
	result := false
	switch e.kind {
	case zigEntryIESet, zigEntryIESetChoice, zigEntryValueChoice:
		result = true
	case zigEntryAlias:
		result = z.entryHasTypeMethods(e.aliasBase)
	case zigEntryAssignment, zigEntrySynthetic:
		if e.assignment != nil && e.assignment.Type != nil {
			a := e.assignment
			if _, _, ok := z.sem.ProcedureOpenTypeInfo(*a); ok {
				result = true
			} else {
				switch a.Type.Kind {
				case ast.KindSequence, ast.KindChoice:
					result = true
				case ast.KindRef:
					if z.sem.ResolveParameterizedContainerList(*a.Type, nil, 0) == nil {
						safeName := semantic.SanitizeGoIdent(a.Type.Name)
						if !z.sem.ParamNames[safeName] && z.sem.ResolveGoType(a.Type.Name) == a.Type.Name {
							if z.entries[safeName] != nil {
								result = z.entryHasTypeMethods(safeName)
							}
						}
					}
				}
			}
		}
	}
	z.methodsCache[name] = result
	return result
}

func zigEnumVariantName(value string) string {
	return toZigFieldName(semantic.ToGoExportedName(value))
}

func (z *zigGen) enumVariantNames(t *ast.Type) []string {
	if t == nil {
		return nil
	}
	used := map[string]bool{}
	out := make([]string, len(t.EnumValues))
	for i, value := range t.EnumValues {
		base := zigEnumVariantName(value)
		name := base
		for used[name] {
			name = name + "_2"
		}
		used[name] = true
		out[i] = name
	}
	return out
}

func (z *zigGen) zigInlineEnumTypeExpr(t *ast.Type) string {
	variants := z.enumVariantNames(t)
	var b strings.Builder
	b.WriteString("enum(i64) { ")
	for i, variant := range variants {
		fmt.Fprintf(&b, "%s = %d, ", variant, i)
	}
	if t != nil && t.Extensible {
		b.WriteString("_, ")
	}
	b.WriteString("}")
	return b.String()
}

func (z *zigGen) inlineEnumOwnerNested(ownerName string) bool {
	e := z.entries[ownerName]
	if e == nil || e.assignment == nil || e.assignment.Type == nil {
		return false
	}
	switch e.assignment.Type.Kind {
	case ast.KindSequence, ast.KindChoice:
		return true
	}
	return false
}

func (z *zigGen) inlineEnumTypeName(ownerName, fieldGoName string) (string, string, bool) {
	local := zigIdent(fieldGoName + "Enum")
	if local == zigIdent(ownerName) {
		local = zigIdent(fieldGoName + "EnumType")
	}
	if z.inlineEnumOwnerNested(ownerName) {
		return zigIdent(ownerName) + "." + local, local, true
	}
	name := zigIdent(ownerName + "_" + fieldGoName)
	return name, name, false
}

func (z *zigGen) registerInlineEnum(ownerName, typeName, local string, nested bool, t *ast.Type) {
	if t == nil {
		return
	}
	for _, existing := range z.inlineEnums[ownerName] {
		if existing.name == typeName {
			return
		}
	}
	z.inlineEnums[ownerName] = append(z.inlineEnums[ownerName], zigInlineEnum{
		name:   typeName,
		local:  local,
		nested: nested,
		typ:    *t,
	})
}

func (z *zigGen) emitInlineEnumDecls(b *zbuf, ownerName, indent string) {
	decls := z.inlineEnums[ownerName]
	if len(decls) == 0 {
		return
	}
	for _, decl := range decls {
		if decl.nested {
			b.add("%spub const %s = %s;", indent, decl.local, z.zigInlineEnumTypeExpr(&decl.typ))
		} else {
			b.add("%spub const %s = %s;", indent, decl.name, z.zigInlineEnumTypeExpr(&decl.typ))
		}
	}
	if indent == "" {
		b.add("")
	}
}

func (z *zigGen) zigEnumDefaultExpr(typeExpr string, t *ast.Type) string {
	variants := z.enumVariantNames(t)
	if len(variants) > 0 {
		return fmt.Sprintf("@as(%s, .%s)", typeExpr, variants[0])
	}
	return fmt.Sprintf("@as(%s, @enumFromInt(0))", typeExpr)
}

func stripUnusedHeaderImports(content string) string {
	lines := strings.Split(content, "\n")
	importLines := map[int]bool{}
	var bodyLines []string
	for i, line := range lines {
		if strings.HasPrefix(line, "const ") && strings.Contains(line, "@import(") {
			if strings.Contains(line, "@import(\"std\")") ||
				strings.Contains(line, "@import(\"zigruntime\")") ||
				strings.Contains(line, "@import(\"root.zig\")") ||
				strings.Contains(line, "@import(\"_internal.zig\")") {
				importLines[i] = true
				continue
			}
		}
		bodyLines = append(bodyLines, line)
	}
	body := strings.Join(bodyLines, "\n")
	out := make([]string, 0, len(lines))
	for i, line := range lines {
		if importLines[i] {
			keep := true
			switch {
			case strings.Contains(line, "@import(\"std\")"):
				keep = strings.Contains(body, "std.")
			case strings.Contains(line, "@import(\"zigruntime\")"):
				keep = strings.Contains(body, "runtime.")
			case strings.Contains(line, "@import(\"root.zig\")"):
				keep = strings.Contains(body, "root.")
			case strings.Contains(line, "@import(\"_internal.zig\")"):
				keep = strings.Contains(body, "internal.")
			}
			if !keep {
				continue
			}
		}
		out = append(out, line)
	}
	return strings.Join(out, "\n")
}

func normalizeRootTypeExpr(typeName string) string {
	if strings.HasPrefix(typeName, "root.") || strings.HasPrefix(typeName, "runtime.") {
		return typeName
	}
	return "root." + zigTypeRef(typeName)
}

var zigKeywords = map[string]bool{
	"addrspace": true, "align": true, "allowzero": true, "and": true, "anyframe": true,
	"anytype": true, "asm": true, "async": true, "await": true, "break": true,
	"callconv": true, "catch": true, "comptime": true, "const": true, "continue": true,
	"defer": true, "else": true, "enum": true, "errdefer": true, "error": true,
	"export": true, "extern": true, "fn": true, "for": true, "if": true, "inline": true,
	"linksection": true, "noalias": true, "noinline": true, "nosuspend": true, "opaque": true,
	"or": true, "orelse": true, "packed": true, "pub": true, "resume": true, "return": true,
	"struct": true, "suspend": true, "switch": true, "test": true, "threadlocal": true,
	"try": true, "union": true, "unreachable": true, "usingnamespace": true, "var": true,
	"volatile": true, "while": true,
}

func zigIdent(name string) string {
	if name == "" {
		return "@\"empty\""
	}
	valid := true
	for i, r := range name {
		if i == 0 {
			if !((r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || r == '_') {
				valid = false
				break
			}
		} else if !((r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '_') {
			valid = false
			break
		}
	}
	if valid && !zigKeywords[name] {
		return name
	}
	return "@\"" + strings.ReplaceAll(name, "\"", "\\\"") + "\""
}

func toZigFieldName(goExported string) string {
	s := semantic.SanitizeGoIdent(goExported)
	runes := []rune(s)
	var b strings.Builder
	for i, r := range runes {
		if r == '_' || r == '-' || r == '.' || r == ' ' || r == '/' {
			if b.Len() > 0 && !strings.HasSuffix(b.String(), "_") {
				b.WriteByte('_')
			}
			continue
		}
		if r >= 'A' && r <= 'Z' {
			if i > 0 {
				prev := runes[i-1]
				nextLower := i+1 < len(runes) && runes[i+1] >= 'a' && runes[i+1] <= 'z'
				prevUpper := prev >= 'A' && prev <= 'Z'
				prevLowerOrDigit := (prev >= 'a' && prev <= 'z') || (prev >= '0' && prev <= '9')
				if (prevLowerOrDigit || (prevUpper && nextLower)) && b.Len() > 0 && !strings.HasSuffix(b.String(), "_") {
					b.WriteByte('_')
				}
			}
			b.WriteRune(r + ('a' - 'A'))
			continue
		}
		b.WriteRune(r)
	}
	out := strings.Trim(b.String(), "_")
	if out == "" {
		out = "field"
	}
	if out[0] >= '0' && out[0] <= '9' {
		out = "_" + out
	}
	return zigIdent(out)
}

// zigFieldNames computes unique Zig field names for a struct/union list.
type zigFieldInfo struct {
	f                ast.Field
	idx              int
	goName           string
	zigName          string
	rawName          string
	rawDecodeErrName string
	trailingRawName  string

	optional      bool
	hasDefault    bool
	presenceBit   bool
	trailingRaw   bool
	isContaining  bool
	containingTyp string
	tableIESet    string
	tableMini     int
	inlineSynth   string
	elemSynth     string
	isSeqOf       bool
	isSlice       bool
	elemType      *ast.Type
	baseType      string // storage value type without ? optional
	storageType   string // with ? for optional non-containing
	elemZigType   string
	defaultZig    string
	defaultOK     bool
}

func (z *zigGen) buildFieldInfos(ownerName string, t *ast.Type) []zigFieldInfo {
	if t == nil {
		return nil
	}
	// A synthetic inline type has no separate assignment; pass a fake one for
	// legacy semantic helpers that inspect the containing sequence.
	ownerAssign := ast.Assignment{Name: ownerName, Type: t}
	used := map[string]bool{}
	infos := make([]zigFieldInfo, 0, len(t.Fields))
	for i, f := range t.Fields {
		zi := zigFieldInfo{
			f:             f,
			idx:           i,
			goName:        semantic.ToGoExportedName(f.Name),
			optional:      f.Optional,
			hasDefault:    f.Default,
			presenceBit:   f.Optional || f.Default,
			isContaining:  f.Type.Kind == ast.KindOctetString && f.Type.ContainingType != "",
			containingTyp: semantic.SanitizeGoIdent(f.Type.ContainingType),
		}
		base := toZigFieldName(zi.goName)
		for used[base] {
			base = base + "_2"
		}
		used[base] = true
		zi.zigName = base
		zi.rawName = base + "_raw"
		zi.rawDecodeErrName = base + "_raw_decode_error"
		zi.trailingRawName = base + "_trailing_raw"
		if t.Kind == ast.KindSequence {
			zi.trailingRaw = z.sem.SequenceHasTrailingRawField(ownerAssign, f)
		}
		if z.sem.IsTableConstrainedContainer(f.Type) {
			zi.tableIESet = semantic.SanitizeGoIdent(semantic.ExtractIESetName(f.Type.TableConstraint))
			zi.tableMini = len(zi.tableIESet)
			zi.isSlice = true
			zi.isSeqOf = true
			zi.elemType = nil
			zi.baseType = "[]" + zigTypeRefQ(zi.tableIESet)
			zi.elemZigType = zigTypeRefQ(zi.tableIESet)
		} else {
			switch {
			case f.Type.Kind == ast.KindChoice:
				zi.inlineSynth = ownerName + "_" + zi.goName
				zi.baseType = zigTypeRefQ(zi.inlineSynth)
			case z.sem.NeedsInlineSequenceType(f.Type):
				zi.inlineSynth = ownerName + "_" + zi.goName
				zi.baseType = zigTypeRefQ(zi.inlineSynth)
			case f.Type.Kind == ast.KindSequenceOf && f.Type.ElementType != nil:
				zi.isSeqOf = true
				zi.isSlice = true
				zi.elemType = f.Type.ElementType
				elemZig, elemSynth, _ := z.seqOfElem(f.Type, ownerName, zi.goName)
				zi.elemZigType = elemZig
				zi.elemSynth = elemSynth
				zi.baseType = "[]" + zi.elemZigType
			case f.Type.Kind == ast.KindOctetString && f.Type.ContainingType != "":
				zi.baseType = "*" + zigTypeRefQ(zi.containingTyp)
			default:
				zi.baseType = z.zigTypeOfAst(f.Type, ownerName, zi.goName)
			}
		}
		if zi.isContaining {
			zi.storageType = "?*" + zigTypeRefQ(zi.containingTyp)
			zi.baseType = zi.storageType
		} else if zi.optional {
			zi.storageType = "?" + zi.baseType
		} else {
			zi.storageType = zi.baseType
		}
		if f.Default {
			zi.defaultZig, zi.defaultOK = z.zigDefaultValueExpr(f, ownerName, zi)
		}
		infos = append(infos, zi)
	}
	return infos
}

func (z *zigGen) seqOfElem(t ast.Type, ownerName, fieldGoName string) (elemZig, elemSynth string, isIESet bool) {
	if t.ElementType == nil {
		return "runtime.UnsupportedValue", "", false
	}
	elem := *t.ElementType
	if z.sem.IsTableConstrainedContainer(elem) {
		ies := semantic.SanitizeGoIdent(semantic.ExtractIESetName(elem.TableConstraint))
		if ies != "" && !z.sem.ParamNames[ies] {
			return zigTypeRefQ(ies), ies, true
		}
	}
	if elem.Kind == ast.KindChoice || z.sem.NeedsInlineSequenceType(elem) {
		synth := ownerName + "_" + fieldGoName
		return zigTypeRefQ(synth), synth, false
	}
	return z.zigTypeOfAst(elem, ownerName, fieldGoName), "", false
}

// zigTypeOfAst returns the Zig type for an ASN.1 type expression, with a
// conservative placeholder for constructs that only have a semantic name.
func (z *zigGen) zigTypeOfAst(t ast.Type, ownerName, fieldGoName string) string {
	switch t.Kind {
	case ast.KindInteger:
		return "i64"
	case ast.KindBoolean:
		return "bool"
	case ast.KindNull:
		return "void"
	case ast.KindOctetString:
		if t.ContainingType != "" {
			return "*" + zigTypeRefQ(semantic.SanitizeGoIdent(t.ContainingType))
		}
		return "[]u8"
	case ast.KindBitString:
		return "runtime.BitString"
	case ast.KindEnumerated:
		typeName, local, nested := z.inlineEnumTypeName(ownerName, fieldGoName)
		z.registerInlineEnum(ownerName, typeName, local, nested, &t)
		return typeName
	case ast.KindObjectIdentifier:
		return "[]u8"
	case ast.KindPrintableString, ast.KindVisibleString, ast.KindUTF8String, ast.KindIA5String, ast.KindNumericString:
		return "[]u8"
	case ast.KindRef:
		safe := semantic.SanitizeGoIdent(t.Name)
		if z.sem.ParamNames[safe] {
			return "runtime.UnsupportedValue"
		}
		if bt := semantic.BuiltinGoType(t.Name); bt != "" {
			return z.goTypeStringToZig(bt)
		}
		return zigTypeRefQ(safe)
	case ast.KindClassRef:
		if rt := z.sem.ResolveClassRefType(t.Name); rt != "" {
			return z.goTypeStringToZig(rt)
		}
		return "runtime.UnsupportedValue"
	case ast.KindSequenceOf:
		if t.ElementType != nil {
			elemZig, _, _ := z.seqOfElem(t, ownerName, fieldGoName)
			return "[]" + elemZig
		}
		return "[]runtime.UnsupportedValue"
	case ast.KindSequence:
		if len(t.Fields) == 0 {
			return "void"
		}
		return zigTypeRefQ(ownerName + "_" + fieldGoName)
	case ast.KindChoice:
		return zigTypeRefQ(ownerName + "_" + fieldGoName)
	default:
		return "runtime.UnsupportedValue"
	}
}

func (z *zigGen) zigDefaultValueForTypeName(typeName string, t *ast.Type) string {
	if strings.HasPrefix(typeName, "?") {
		return "null"
	}
	if strings.HasPrefix(typeName, "[]") {
		return "&.{}"
	}
	if strings.HasPrefix(typeName, "*") {
		return "null"
	}
	if typeName == "runtime.UnsupportedValue" {
		return "runtime.UnsupportedValue{}"
	}
	if typeName == "i64" {
		return "0"
	}
	if typeName == "bool" {
		return "false"
	}
	if typeName == "void" {
		return "{}"
	}
	if typeName == "runtime.BitString" {
		return ".{}"
	}
	name := typeName
	if strings.HasPrefix(name, "root.") {
		name = strings.TrimPrefix(name, "root.")
	}
	if e := z.entries[name]; e != nil {
		switch e.kind {
		case zigEntryValueChoice, zigEntryIESet:
			// IE set struct uses .{}; value choice union uses .none
			if e.kind == zigEntryValueChoice {
				return ".{ .none = {} }"
			}
			return ".{}"
		case zigEntryAlias:
			return z.defaultForZigEntryBase(e.aliasBase)
		case zigEntryAssignment, zigEntrySynthetic:
			if e.assignment != nil && e.assignment.Type != nil {
				switch e.assignment.Type.Kind {
				case ast.KindSequence:
					return ".{}"
				case ast.KindChoice:
					return ".{ .none = {} }"
				case ast.KindSequenceOf:
					return "&.{}"
				case ast.KindEnumerated:
					return z.zigEnumDefaultExpr(normalizeRootTypeExpr(typeName), e.assignment.Type)
				case ast.KindInteger, ast.KindClassRef:
					return "0"
				case ast.KindBoolean:
					return "false"
				case ast.KindNull:
					return "{}"
				case ast.KindBitString:
					return ".{}"
				case ast.KindOctetString, ast.KindObjectIdentifier:
					return "&.{}"
				case ast.KindRef:
					if bt := semantic.BuiltinGoType(e.assignment.Type.Name); bt != "" {
						return z.defaultForZigEntryBase(z.goTypeStringToZig(bt))
					}
					return z.defaultForNamedType(semantic.SanitizeGoIdent(e.assignment.Type.Name))
				}
			}
		}
	}
	if z.sem.ParamNames[name] {
		return "runtime.UnsupportedValue{}"
	}
	return "undefined"
}

func (z *zigGen) defaultForZigEntryBase(base string) string {
	base = strings.TrimPrefix(base, "root.")
	if e := z.entries[base]; e != nil {
		return z.zigDefaultValueForTypeName(base, nil)
	}
	return z.defaultForNamedType(base)
}

func (z *zigGen) defaultForNamedType(name string) string {
	name = semantic.SanitizeGoIdent(name)
	if e := z.entries[name]; e != nil {
		return z.zigDefaultValueForTypeName(name, nil)
	}
	semA := z.sem.FindAssignment(name)
	if semA != nil && semA.Type != nil {
		switch semA.Type.Kind {
		case ast.KindSequence:
			return ".{}"
		case ast.KindChoice:
			return ".{ .none = {} }"
		case ast.KindSequenceOf, ast.KindOctetString, ast.KindObjectIdentifier:
			return "&.{}"
		case ast.KindEnumerated:
			return z.zigEnumDefaultExpr("root."+zigTypeRef(name), semA.Type)
		case ast.KindInteger, ast.KindClassRef:
			return "0"
		case ast.KindBoolean:
			return "false"
		case ast.KindNull:
			return "{}"
		case ast.KindBitString:
			return ".{}"
		}
	}
	if z.valueChoice[name] != nil {
		return ".{ .none = {} }"
	}
	return "undefined"
}

func (z *zigGen) zigDefaultValueExpr(f ast.Field, ownerName string, zi zigFieldInfo) (string, bool) {
	val := strings.TrimSpace(f.DefaultValue)
	fieldType := zi.baseType
	if zi.optional {
		fieldType = zi.baseType
	}
	switch f.Type.Kind {
	case ast.KindInteger:
		if n, ok := semantic.ParseSignedIntLiteral(val); ok {
			return fmt.Sprintf("@as(%s, %d)", fieldType, n), true
		}
		if n, ok := z.sem.LookupConst(val); ok {
			return fmt.Sprintf("@as(%s, %d)", fieldType, n), true
		}
	case ast.KindBoolean:
		switch strings.ToUpper(val) {
		case "TRUE":
			return "true", true
		case "FALSE":
			return "false", true
		}
	case ast.KindEnumerated:
		variants := z.enumVariantNames(&f.Type)
		for i, name := range f.Type.EnumValues {
			if name == val && i < len(variants) {
				return fmt.Sprintf("@as(%s, .%s)", fieldType, variants[i]), true
			}
		}
	case ast.KindBitString:
		if data, bitLen, ok := semantic.ParseBitStringLiteral(val); ok {
			if len(data) == 0 {
				return fmt.Sprintf("runtime.BitString{ .data = &.{}, .bit_len = %d }", bitLen), true
			}
			parts := make([]string, len(data))
			for i, b := range data {
				parts[i] = fmt.Sprintf("0x%02x", b)
			}
			return fmt.Sprintf("runtime.BitString{ .data = &.{ %s }, .bit_len = %d }", strings.Join(parts, ", "), bitLen), true
		}
	case ast.KindNull:
		return "{}", true
	case ast.KindRef:
		ref := z.sem.FindAssignment(f.Type.Name)
		if ref == nil || ref.Type == nil {
			return "", false
		}
		switch ref.Type.Kind {
		case ast.KindEnumerated:
			variants := z.enumVariantNames(ref.Type)
			for i, name := range ref.Type.EnumValues {
				if name == val && i < len(variants) {
					return fmt.Sprintf("@as(%s, .%s)", fieldType, variants[i]), true
				}
			}
		case ast.KindInteger:
			if n, ok := semantic.ParseSignedIntLiteral(val); ok {
				return fmt.Sprintf("@as(%s, %d)", fieldType, n), true
			}
			if n, ok := z.sem.LookupConst(val); ok {
				return fmt.Sprintf("@as(%s, %d)", fieldType, n), true
			}
		case ast.KindBoolean:
			switch strings.ToUpper(val) {
			case "TRUE":
				return "true", true
			case "FALSE":
				return "false", true
			}
		}
	case ast.KindClassRef:
		if z.sem.ResolveClassRefType(f.Type.Name) == "int64" {
			if n, ok := semantic.ParseSignedIntLiteral(val); ok {
				return fmt.Sprintf("@as(%s, %d)", fieldType, n), true
			}
			if n, ok := z.sem.LookupConst(val); ok {
				return fmt.Sprintf("@as(%s, %d)", fieldType, n), true
			}
		}
	}
	return "", false
}

func (z *zigGen) fieldDefaultExpr(zi zigFieldInfo, t ast.Type, baseType string) string {
	if zi.optional {
		return "null"
	}
	if zi.hasDefault && zi.defaultOK {
		return zi.defaultZig
	}
	if strings.HasPrefix(baseType, "?") || strings.HasPrefix(baseType, "*") {
		return "null"
	}
	if strings.HasPrefix(baseType, "[]") {
		return "&.{}"
	}
	switch t.Kind {
	case ast.KindEnumerated:
		variants := z.enumVariantNames(&t)
		if len(variants) > 0 {
			return fmt.Sprintf(".%s", variants[0])
		}
		return "@enumFromInt(0)"
	case ast.KindInteger:
		return "0"
	case ast.KindBoolean:
		return "false"
	case ast.KindNull:
		return "{}"
	case ast.KindOctetString, ast.KindObjectIdentifier, ast.KindPrintableString, ast.KindVisibleString, ast.KindUTF8String, ast.KindIA5String, ast.KindNumericString:
		return "&.{}"
	case ast.KindBitString:
		return ".{}"
	case ast.KindRef:
		if z.sem.ParamNames[semantic.SanitizeGoIdent(t.Name)] {
			return "runtime.UnsupportedValue{}"
		}
		if bt := semantic.BuiltinGoType(t.Name); bt != "" {
			return z.defaultForZigEntryBase(z.goTypeStringToZig(bt))
		}
		return z.defaultForNamedType(semantic.SanitizeGoIdent(t.Name))
	case ast.KindClassRef:
		if rt := z.sem.ResolveClassRefType(t.Name); rt != "" {
			return z.defaultForZigEntryBase(z.goTypeStringToZig(rt))
		}
		return "runtime.UnsupportedValue{}"
	case ast.KindSequence:
		return ".{}"
	case ast.KindChoice:
		return ".{ .none = {} }"
	case ast.KindSequenceOf:
		return "&.{}"
	}
	if strings.HasPrefix(baseType, "root.") || zigKeywords[baseType] {
		return ".{}"
	}
	return ".{}"
}
