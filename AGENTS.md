# Asn1Codec

ASN.1 codec generator: parse 3GPP ASN.1 specs (38.331 RRC / 38.413 NGAP / 36.413 S1AP / 38.473 F1AP / 38.423 XnAP / 37.483 E1AP / 37.355 LPP / 38.455 NRPPa), generate Go UPER/APER/BER codec libraries.

## Workflows

- **Generate codec**: `./generate.sh` (or `python3 tools/regenerate.py`) — builds `asn1c`, processes all ASN.1 files in `asn1files/` (36331-j50 → rrc_4g, 38331-h20 → rrc_5g, 38413-h30 → ngap, 36413-j20 → s1ap, 38473-j50 → f1ap, 38423-j50 → xnap, 37483-j50 → e1ap, 37355-j40 → lpp, 38455-j30 → nrppa), generating both `gen/go/` and `gen/zig/`
- **Run tests**: `go test ./...`
- **Run Zig codec tests**: `zig build test` (generated packages in `gen/zig/`, runtime in `runtime/zigruntime/`)
- **Run decode/encode conformance tests**: `go test ./test/go/{rrc,ngap,s1ap,f1ap,xnap,e1ap,lpp,nrppa}`
- **Fix parser**: edit `parser/asn1.peg`, then `pigeon parser/asn1.peg > parser/asn1.go`
- **Add encoding**: implement `Codec` interface in `runtime/goruntime/`, update `generator/gogen` and `generator/ziggen` backends as needed

## Architecture

```
asn1files/*.asn1  →  parser/ (PEG)  →  AST  →  generator/  →  gen/go/{rrc_4g,rrc_5g,ngap,s1ap,f1ap,xnap,e1ap,lpp,nrppa}/*.go
                                              ↓                      ↓
                                         runtime/goruntime/ (UPER/APER/BER)   test/go/{rrc,ngap,s1ap,f1ap,xnap,e1ap,lpp,nrppa}/  (decode/encode conformance)
```

## 3GPP File Conventions (asn1files)

- Each file concatenates several modules delimited by `-- ASN1START` / `-- ASN1STOP`. `parser.ParseStringMulti` splits on those markers, reassembles each module (header + type-assignment fragments + `END`) and merges them; `validateImports` then requires every imported symbol to be defined inside the file.
- Identifier case differs per spec and is preserved in generated names (e.g. NGAP `id-InitialUEMessage` → `ProcedureCode_id_InitialUEMessage`, S1AP `id-initialUEMessage` → `ProcedureCode_id_initialUEMessage`). When copying tests between protocol dirs, check the generated constant spelling.
- S1AP (36413) exercises parser features RRC/NGAP don't, each with regression tests in `parser/parser_test.go`:
  - object sets with extension elements after the extension marker: `{ a | b, ..., c | d }`
  - parameterized type instances with mixed value/object-set arguments: `Alias {...} ::= Container { 1, maxN, {P} }`; a lone `{ {X} }` stays a table constraint (TableConstraint is tried before ActualParams in TypeReference)
  - INTEGER named number lists: `INTEGER { spare (0), highest (1), ... } (0..15)` → `Type.NamedNumbers`

## Generator packages

- `generator/`: public API facade (`Options`, `GenerateGo*`, `GenerateZig*`).
- `generator/semantic/`: language-neutral ASN.1 resolution (constraints, object classes, IE sets, sequence/extension semantics).
- `generator/gogen/`: Go code generator and templates.
- `generator/ziggen/`: Zig code generator.
- `utils/zig/ngap_utils/`: Zig NGAP conversion helpers (module `ngap_utils`).

## Key Rules

1. **TDD**: Write tests first, then implement
2. **Generic over specific**: Handle ASN.1 constructs generically (e.g., WITH SYNTAX), don't hardcode for specific protocols
3. **Go fmt**: All generated code is automatically formatted via `go/format`
4. **File-per-type**: Each ASN.1 type generates one `.go` file
5. **Shared constants in zzz_constants.go**: Value constants (`max*` etc.) and container type aliases are emitted into `zzz_constants.go` via `buildFiles()`. The `startShared()` guard checks `g.curFile` to route correctly after inline IE set files interrupt.
6. **Generator flow**: `GenerateGo()` (single file) vs `GenerateGoFilesWithPkg()` (per-type files). `build()` emits to one file; `buildFiles()` dispatches types, classes, object sets, and constants into per-type files under `gen/go/{pkg}/`.
7. **Protocol test naming**: decode/encode tests under `test/go/{rrc,ngap,s1ap,f1ap,xnap,e1ap,lpp,nrppa}` are named `TestRrc*` / `TestNgap*` / `TestS1ap*` / `TestF1ap*` / `TestXnap*` / `TestE1ap*` / `TestLpp*` / `TestNrppa*`, and assert the full decoded JSON against an `expectedJson` raw-string literal (capture it from `json.MarshalIndent` of a fresh decode).
8. **Generated JSON tags**: every exported struct field gets a tag via `addOmitEmptyTags()` in `generator/generator.go` (post-format pass over struct bodies). Plain fields get `json:",omitempty"`; value-type `goruntime.BitString` fields get `json:",omitzero"` (omitempty can't drop struct values). `goruntime.BitString.MarshalJSON` renders a zero BitString as `null` and keeps the `{Data, BitLen}` shape otherwise. When regenerating code, `expectedJson` literals in `test/go/{ngap,s1ap,f1ap}` must be re-captured (parse the `actual : "..."` line from `go test -v` output).
